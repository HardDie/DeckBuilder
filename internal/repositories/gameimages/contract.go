package gameimages

import "strings"

// GameImages reads and replaces every image file of one game (ADR 027 migration):
// the game, collection, and deck images, and every card face.
type GameImages interface {
	// List returns every image of the game, in a stable order.
	List(gameID string) ([]Ref, error)
	// Size is the image file's size in bytes, without reading it.
	Size(ref Ref) (int64, error)
	// IsWebP reads only the file's header.
	IsWebP(ref Ref) (bool, error)
	Read(ref Ref) ([]byte, error)
	// Replace writes data over the image atomically: the old bytes or the new
	// bytes, never part of them (fsentry UpdateBinary).
	Replace(ref Ref, data []byte) error
	// Backup keeps a copy of data under BackupDir, at the image's path, with ext
	// as the extension ("jpeg", "png", …), and returns the file's path.
	// The file is written through a temporary name.
	Backup(ref Ref, data []byte, ext string) (string, error)
	// BackupDir is the folder that holds the game's backups.
	BackupDir(gameID string) string
}

// Ref names one image file in a game's tree.
type Ref struct {
	GameID string
	// Path is the folders below the game: {} for the game image,
	// {collection} or {collection, deck} for those, {collection, deck, "cards"} for a card.
	Path []string
	// Name is the binary's id: "image", or the card id.
	Name string
}

// String is the image's place inside its game, e.g. "base/monsters/cards/12".
func (r Ref) String() string {
	return strings.Join(append(append([]string{}, r.Path...), r.Name), "/")
}
