package repositories

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/images"
)

func TestLinkCache(t *testing.T) {
	now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	c := newLinkCache(func() time.Time { return now })

	c.put("a", []byte("A"))
	got, ok := c.take("a")
	assert.True(t, ok)
	assert.Equal(t, []byte("A"), got)
	_, ok = c.take("a")
	assert.False(t, ok, "a preview is used by one save only")

	c.put("old", []byte("O"))
	now = now.Add(linkCacheTTL + time.Second)
	_, ok = c.take("old")
	assert.False(t, ok, "expired")

	for i := range linkCacheSize + 1 {
		c.put(strconv.Itoa(i), []byte{byte(i)})
	}
	_, ok = c.take("0")
	assert.False(t, ok, "the oldest is dropped when full")
	got, ok = c.take(strconv.Itoa(linkCacheSize))
	assert.True(t, ok)
	assert.Equal(t, []byte{byte(linkCacheSize)}, got)

	c.put("x", []byte("1"))
	c.put("x", []byte("2"))
	got, _ = c.take("x")
	assert.Equal(t, []byte("2"), got, "a new preview replaces the old one")
	assert.NotContains(t, c.order, "x", "a taken link leaves no trace")
	assert.Len(t, c.order, len(c.entries), "the order and the entries stay in step")
}

func solidPNG(t *testing.T, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

// A preview downloads; its save reuses the result; a later save downloads again.
func TestPreviewThenSaveDownloadsOnce(t *testing.T) {
	red, blue := solidPNG(t, color.NRGBA{R: 255, A: 255}), solidPNG(t, color.NRGBA{B: 255, A: 255})
	var hits atomic.Int32
	var body atomic.Value
	body.Store(red)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/card.png" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		hits.Add(1)
		_, _ = w.Write(body.Load().([]byte))
	}))
	defer srv.Close()
	link := srv.URL + "/card.png"
	redWebP, err := images.ToWebP(red)
	require.NoError(t, err)
	blueWebP, err := images.ToWebP(blue)
	require.NoError(t, err)

	preview, err := PreviewImageBytes(link, nil)
	require.NoError(t, err)
	assert.Equal(t, redWebP, preview)
	assert.EqualValues(t, 1, hits.Load())

	// The remote image changes after the preview: the save stores what was shown.
	body.Store(blue)
	saved, err := ImageBytes(link, nil)
	require.NoError(t, err)
	assert.Equal(t, redWebP, saved, "the save stores the previewed image")
	assert.EqualValues(t, 1, hits.Load(), "the save did not download again")

	again, err := ImageBytes(link, nil)
	require.NoError(t, err)
	assert.Equal(t, blueWebP, again, "a later save downloads the current image")
	assert.EqualValues(t, 2, hits.Load())

	// A failed preview is not kept: the save tries the link itself.
	missing := srv.URL + "/missing.png"
	_, err = PreviewImageBytes(missing, nil)
	require.Error(t, err)
	_, err = ImageBytes(missing, nil)
	require.Error(t, err)
}
