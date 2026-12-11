package network

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/HardDie/DeckBuilder/internal/apperr"
)

const (
	// downloadTimeout covers connect, headers, and body.
	downloadTimeout = 120 * time.Second
	// maxImageBytes caps one downloaded image.
	maxImageBytes = 100 << 20
	// userAgent is the latest Firefox (157, released 2026-09-29), not Go's
	// "Go-http-client/1.1": some sites refuse that one outright.
	// It does not get past bot checks such as Cloudflare's challenge.
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:157.0) Gecko/20100101 Firefox/157.0"
	// saveInBrowser is what to do when a site lets only web browsers download.
	saveInBrowser = "Save the image in your browser and add it as a file"
)

var downloadClient = &http.Client{Timeout: downloadTimeout}

// DownloadBytes fetches source with a timeout and a size cap.
func DownloadBytes(source string) ([]byte, error) {
	return download(downloadClient, source, maxImageBytes)
}

func download(client *http.Client, source string, limit int64) ([]byte, error) {
	// Parse URL
	imageURL, err := (&url.URL{}).Parse(source)
	if err != nil {
		slog.Warn("image link is not a URL", "url", source, "err", err)
		return nil, apperr.ErrDownloadBadURL
	}

	// GET request for image
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, imageURL.String(), http.NoBody)
	if err != nil {
		slog.Warn("image link is not a URL", "url", source, "err", err)
		return nil, apperr.ErrDownloadBadURL
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		slog.Warn("image download failed", "url", source, "err", err)
		if isTimeout(err) {
			return nil, timeoutError(client)
		}
		return nil, apperr.ErrDownloadFailed
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Warn("close image download", "url", source, "err", err)
		}
	}()

	// Bad response
	if resp.StatusCode != http.StatusOK {
		slog.Warn("image download refused", "url", source, "status", resp.StatusCode)
		return nil, statusError(resp)
	}

	tooLarge := apperr.Withf(apperr.ErrImageTooLarge, "image is larger than %d MB", limit>>20)
	if resp.ContentLength > limit {
		return nil, tooLarge
	}

	beginDownload(resp.ContentLength)
	defer endDownload()

	// Read one byte past the limit to catch bodies without a length.
	data, err := io.ReadAll(io.LimitReader(progressReader{r: resp.Body}, limit+1))
	if err != nil {
		if isTimeout(err) {
			return nil, timeoutError(client)
		}
		slog.Warn("image download failed while reading", "url", source, "err", err)
		return nil, apperr.ErrDownloadFailed
	}
	if int64(len(data)) > limit {
		return nil, tooLarge
	}
	return data, nil
}

// statusError explains an answer other than 200 OK.
// A site that refuses apps but not browsers gets a hint to save the image by hand.
func statusError(resp *http.Response) error {
	switch {
	case resp.Header.Get("Cf-Mitigated") == "challenge":
		// Cloudflare wants a browser to run its check first.
		return apperr.With(apperr.ErrDownloadFailed,
			"the image could not be downloaded: this site lets only web browsers download it. "+saveInBrowser)
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return apperr.Withf(apperr.ErrDownloadFailed,
			"the image could not be downloaded: the site refused it (server answered %d). "+saveInBrowser, resp.StatusCode)
	default:
		return apperr.Withf(apperr.ErrDownloadFailed, "the image could not be downloaded: the server answered %d", resp.StatusCode)
	}
}

func isTimeout(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func timeoutError(client *http.Client) error {
	return apperr.Withf(apperr.ErrDownloadTimeout, "the image download timed out after %d s", int(client.Timeout.Seconds()))
}
