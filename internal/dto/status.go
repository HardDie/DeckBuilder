package dto

// Status is the render the window shows: Done of Total sheets are drawn.
type Status struct {
	Type     string  `json:"type"`
	Message  string  `json:"message"`
	Progress float32 `json:"progress"`
	Status   string  `json:"status"`
	Done     int     `json:"done"`
	Total    int     `json:"total"`
}

// DownloadStatus is the current image download for the save overlay.
// Total and Percent are 0 when the size is unknown.
type DownloadStatus struct {
	Active  bool    `json:"active"`
	Done    int64   `json:"done"`
	Total   int64   `json:"total"`
	Percent float32 `json:"percent"`
}

// ImportStatus is the game import the window shows while it runs.
// FilesTotal is 0 until the archive is checked; Percent is 0 then.
type ImportStatus struct {
	Active     bool    `json:"active"`
	Files      int     `json:"files"`
	FilesTotal int     `json:"filesTotal"`
	Bytes      int64   `json:"bytes"`
	BytesTotal int64   `json:"bytesTotal"`
	Percent    float32 `json:"percent"`
}
