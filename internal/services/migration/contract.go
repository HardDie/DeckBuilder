package migration

// Migration converts the images of games made by older versions to WebP (ADR 027).
// A game is pending until it carries image_format "webp".
type Migration interface {
	// Pending lists the games still to convert, with their image counts.
	// It reads folder listings only, no image.
	Pending() ([]PendingGame, error)
	// Start converts every pending game in the background, one game at a time.
	// A second call while a run is going returns apperr.ErrMigrationInProgress.
	Start() error
	// Stop ends a run early: images being converted finish, the rest are left
	// as they are, and a game left part-way gets no marker. No-op when idle.
	Stop()
	// Status is the current or last run, for the window to poll.
	Status() Status
	// EnsureConverted is the render check (ADR 027). It reads the header of every
	// image of the game. All WebP: the game is marked if it was not, and passes.
	// Otherwise it returns the images that are not WebP, and a marked game loses
	// its marker: it needs converting like a game from an older version.
	EnsureConverted(gameID string) ([]NotConverted, error)
}

// NotConverted is an image of a game that is not WebP yet.
// Collection, Deck, and CardID are "" or 0 above the image's own level:
// the game image has none, a card has all three. Place is the raw path.
type NotConverted struct {
	Collection string
	Deck       string
	CardID     int64
	Place      string
}

// PendingGame is one game still to convert.
type PendingGame struct {
	ID     string
	Name   string
	Images int
	// Bytes is the size of its image files now.
	Bytes int64
}

// Run states.
const (
	StateIdle    = "idle"
	StateRunning = "running"
	StateDone    = "done"
)

// Status is one reading of a run.
type Status struct {
	State string
	// GamesDone of GamesTotal games are finished, converted or not.
	GamesDone  int
	GamesTotal int
	// Game is the name of the game being converted, and ImagesDone of ImagesTotal its images.
	Game        string
	ImagesDone  int
	ImagesTotal int
	// Converted is how many images this run converted; already-WebP images are not counted.
	Converted int
	// Failed are images left as they were; their game is not marked.
	Failed []Failure
	// Skipped are games not started for lack of disk space.
	Skipped []Skipped
	// BackupDir holds every original this run replaced; BackupBytes is their size.
	BackupDir   string
	BackupBytes int64
	// Stopped is a run ended by Stop: the games it did not finish keep their old images.
	Stopped bool
}

// Failure is one image that was not converted. Its file is unchanged.
type Failure struct {
	GameID   string
	GameName string
	// Image is its place in the game, e.g. "base/monsters/cards/12".
	Image   string
	Message string
}

// Skipped is a game that needs more free disk space than there is.
type Skipped struct {
	GameID   string
	GameName string
	Need     uint64
	Free     uint64
}
