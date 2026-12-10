// Package results owns the render output on disk: result/<gameID>/ (ADR 023).
//
// One job: a render reuses files that are already there, writes new ones
// atomically, and removes what it did not use only after it succeeded.
package results

// Folder is one game's result folder during one render.
// It remembers every file the render reused or wrote.
// Paths are inside Dir; only the file name counts.
// It is safe for use by several goroutines.
type Folder interface {
	// Dir is the folder, result/<gameID>.
	Dir() string
	// Has keeps path and reports whether it already exists.
	// File names carry a hash of their content, so an existing one is current.
	// A path that does not exist must be written with Write before RemoveStale.
	Has(path string) bool
	// Reuse keeps path if it exists; otherwise write fills it atomically.
	// reused is true when the file was already there and write did not run.
	// File names carry a hash of their content, so an existing one is current.
	Reuse(path string, write func(tmp string) error) (reused bool, err error)
	// Write always writes path atomically, replacing any old file.
	Write(path string, write func(tmp string) error) error
	// RemoveStale deletes the files in Dir that this render did not reuse or write.
	// Call it only after a successful render. It is best effort: failures are logged.
	RemoveStale()
}
