package progress

import (
	"sync"
	"testing"
)

func TestPercent(t *testing.T) {
	tests := []struct {
		name        string
		done, total int64
		want        float32
	}{
		{name: "no total", done: 5, total: 0, want: 0},
		{name: "negative total", done: 5, total: -1, want: 0},
		{name: "start", done: 0, total: 4, want: 0},
		{name: "quarter", done: 1, total: 4, want: 25},
		{name: "done", done: 4, total: 4, want: 100},
		{name: "past total", done: 9, total: 4, want: 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Percent(tt.done, tt.total); got != tt.want {
				t.Fatalf("Percent(%d, %d) = %v, want %v", tt.done, tt.total, got, tt.want)
			}
		})
	}
}

func TestTracker(t *testing.T) {
	type reading struct {
		State string
		Done  int
	}
	tr := New(reading{State: "idle"})
	if got := tr.Get(); got.State != "idle" {
		t.Fatalf("initial %+v", got)
	}
	tr.Set(reading{State: "running"})

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { tr.Update(func(r *reading) { r.Done++ }) })
	}
	wg.Wait()
	if got := tr.Get(); got.State != "running" || got.Done != 50 {
		t.Fatalf("after updates %+v", got)
	}

	var zero Tracker[reading]
	if got := zero.Get(); got != (reading{}) {
		t.Fatalf("zero tracker %+v", got)
	}
}
