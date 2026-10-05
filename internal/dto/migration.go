package dto

// MigrationGame is a game whose images still need converting to WebP (ADR 027).
type MigrationGame struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Images int    `json:"images"`
	Bytes  int64  `json:"bytes"`
}

// MigrationStatus is the conversion run the window shows.
// State is "idle", "running", or "done".
// Percent is ImagesDone of ImagesTotal, the images of the game being converted.
type MigrationStatus struct {
	State       string             `json:"state"`
	GamesDone   int                `json:"gamesDone"`
	GamesTotal  int                `json:"gamesTotal"`
	Game        string             `json:"game"`
	ImagesDone  int                `json:"imagesDone"`
	ImagesTotal int                `json:"imagesTotal"`
	Percent     float32            `json:"percent"`
	Converted   int                `json:"converted"`
	Failed      []MigrationFailure `json:"failed"`
	Skipped     []MigrationSkipped `json:"skipped"`
	BackupDir   string             `json:"backupDir"`
	BackupBytes int64              `json:"backupBytes"`
	Stopped     bool               `json:"stopped"`
}

// MigrationFailure is an image that kept its old file. Image "" means the whole game.
type MigrationFailure struct {
	Game    string `json:"game"`
	Image   string `json:"image"`
	Message string `json:"message"`
}

// MigrationSkipped is a game not started for lack of disk space, in bytes.
type MigrationSkipped struct {
	Game string `json:"game"`
	Need uint64 `json:"need"`
	Free uint64 `json:"free"`
}

// MigrationCheck says whether a game can be rendered: every image is WebP.
// NotConverted is how many images still need converting.
type MigrationCheck struct {
	Converted    bool `json:"converted"`
	NotConverted int  `json:"notConverted"`
}
