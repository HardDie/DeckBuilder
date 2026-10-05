package network

import (
	"io"

	"github.com/HardDie/DeckBuilder/pkg/progress"
)

// DownloadState is one reading of the current image download.
// Total is 0 when the server sent no Content-Length.
type DownloadState struct {
	Active bool
	Done   int64
	Total  int64
}

// The GUI saves one entity at a time, so at most one download runs.
// The window polls this state while a save is pending.
var downloadState progress.Tracker[DownloadState]

// DownloadProgress returns the current reading.
func DownloadProgress() DownloadState {
	return downloadState.Get()
}

func beginDownload(total int64) {
	downloadState.Set(DownloadState{Active: true, Total: max(total, 0)})
}

func addDownloaded(n int) {
	downloadState.Update(func(s *DownloadState) { s.Done += int64(n) })
}

func endDownload() {
	downloadState.Set(DownloadState{})
}

// progressReader counts the bytes read into the download state.
type progressReader struct {
	r io.Reader
}

func (p progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	addDownloaded(n)
	return n, err
}
