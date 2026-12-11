package style

import (
	"math"
	"testing"
)

func TestApply(t *testing.T) {
	game := Style{CardScale: 2, BackShadow: true}
	tests := []struct {
		name string
		o    Override
		want Style
	}{
		{"follow_all", Override{}, game},
		{"scale_only", Override{CardScale: new(0.5)}, Style{CardScale: 0.5, BackShadow: true}},
		{"shadow_only", Override{BackShadow: new(false)}, Style{CardScale: 2, BackShadow: false}},
		{"both", Override{CardScale: new(3.0), BackShadow: new(false)}, Style{CardScale: 3, BackShadow: false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := game.Apply(tt.o); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDefaultApplyFull(t *testing.T) {
	s := Style{CardScale: 1.5, BackShadow: true}
	if got := Default().Apply(s.Full()); got != s {
		t.Fatalf("got %+v, want %+v", got, s)
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   *float64
		want *float64
	}{
		{"missing", nil, nil},
		{"valid_kept", new(1.25), new(1.25)},
		{"zero_follows", new(0.0), nil},
		{"negative_follows", new(-2.0), nil},
		{"nan_follows", new(math.NaN()), nil},
		{"inf_clamped", new(math.Inf(1)), new(float64(MaxCardScale))},
		{"too_small", new(0.01), new(MinCardScale)},
		{"too_big", new(25.0), new(float64(MaxCardScale))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Override{CardScale: tt.in, BackShadow: new(true)}.Normalize()
			if !equalPtr(got.CardScale, tt.want) {
				t.Fatalf("got %v, want %v", got.CardScale, tt.want)
			}
			if got.BackShadow == nil || !*got.BackShadow {
				t.Fatal("back shadow lost")
			}
		})
	}
}

func TestValid(t *testing.T) {
	for v, want := range map[float64]bool{
		0.1: true, 1: true, 10: true,
		0: false, 0.09: false, 10.01: false, -1: false, math.NaN(): false, math.Inf(1): false,
	} {
		if got := (Override{CardScale: new(v)}).Valid(); got != want {
			t.Errorf("Valid(%v) = %v, want %v", v, got, want)
		}
	}
	if !(Override{}).Valid() {
		t.Error("an empty override is valid")
	}
}

func TestEqual(t *testing.T) {
	a := Override{CardScale: new(2.0)}
	if !a.Equal(Override{CardScale: new(2.0)}) {
		t.Error("same values")
	}
	if a.Equal(Override{CardScale: new(2.0), BackShadow: new(false)}) {
		t.Error("a set field differs from a nil one")
	}
	if a.Equal(Override{CardScale: new(3.0)}) {
		t.Error("different values")
	}
}
