// Sheet progress for one generation. The window polls this value.
package progress

import pkgprogress "github.com/HardDie/DeckBuilder/pkg/progress"

const (
	Empty      = "empty"
	InProgress = "in_progress"
	Done       = "done"
	Error      = "error"
	// Stopped is a run the user stopped: the sheets drawn so far are kept.
	Stopped = "stopped"
)

// State is one reading of the current run.
// Err is why the run failed; it is set only with the status Error.
type State struct {
	Done    int
	Total   int
	Percent float32
	Status  string
	Err     error
}

var state = pkgprogress.New(State{Status: Empty})

// Reset clears the run.
func Reset() {
	state.Set(State{Status: Empty})
}

// Begin marks the run in progress and zeroes the bar.
func Begin() {
	state.Set(State{Status: InProgress})
}

// Sheets records finished sheets and the sheet count.
// The percent is done/total*100. A total of 0 keeps the percent at 0.
func Sheets(done, total int) {
	state.Update(func(s *State) {
		s.Done = done
		s.Total = total
		s.Percent = pkgprogress.Percent(done, total)
	})
}

// Finish marks the run done. The last percent stays.
func Finish() {
	state.Update(func(s *State) { s.Status = Done })
}

// Fail marks the run failed and keeps err for the window. The last percent stays.
func Fail(err error) {
	state.Update(func(s *State) {
		s.Status = Error
		s.Err = err
	})
}

// MarkStopped marks the run stopped by the user. The last percent stays.
func MarkStopped() {
	state.Update(func(s *State) { s.Status = Stopped })
}

// Get returns the current reading.
func Get() State {
	return state.Get()
}
