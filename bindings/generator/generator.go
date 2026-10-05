package generator

import (
	"github.com/HardDie/DeckBuilder/internal/render/compose"
)

// ClearResultsResult is the number of bytes the clear freed.
type ClearResultsResult struct {
	Data int64 `json:"data"`
}

type Generator struct {
	svc compose.Generator
}

func New(svc compose.Generator) *Generator {
	return &Generator{svc: svc}
}

// Game starts generate and returns. Drawing continues in a goroutine.
// Scale below 1 becomes 1, matching the old HTTP handler.
func (g *Generator) Game(gameID, sortOrder string, scale int) error {
	if scale < 1 {
		scale = 1
	}
	return g.svc.GenerateGame(gameID, compose.GenerateGameRequest{
		SortOrder: sortOrder,
		Scale:     scale,
	})
}

// Stop ends the render early: the sheet being drawn finishes, the rest wait for
// the next render, which reuses the sheets already drawn. The window polls
// System.Status until it reads "stopped".
func (g *Generator) Stop() {
	g.svc.Stop()
}

// ClearResults removes every game's render from result/, so the next render
// draws every sheet from scratch. A running render refuses it.
func (g *Generator) ClearResults() (*ClearResultsResult, error) {
	size, err := g.svc.ClearResults()
	if err != nil {
		return nil, err
	}
	return &ClearResultsResult{Data: size}, nil
}
