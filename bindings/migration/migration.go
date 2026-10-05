// Package migration is the window's side of the WebP image conversion (ADR 027).
package migration

import (
	"github.com/HardDie/DeckBuilder/internal/dto"
	servicesMigration "github.com/HardDie/DeckBuilder/internal/services/migration"
	"github.com/HardDie/DeckBuilder/pkg/progress"
)

type PendingResult struct {
	Data []dto.MigrationGame `json:"data"`
}

type StatusResult struct {
	Data dto.MigrationStatus `json:"data"`
}

type CheckResult struct {
	Data dto.MigrationCheck `json:"data"`
}

type Migration struct {
	svc servicesMigration.Migration
}

func New(svc servicesMigration.Migration) *Migration {
	return &Migration{svc: svc}
}

// Pending lists the games still to convert. The window shows the conversion
// dialog at startup when it is not empty.
func (m *Migration) Pending() (*PendingResult, error) {
	games, err := m.svc.Pending()
	if err != nil {
		return nil, err
	}
	out := make([]dto.MigrationGame, 0, len(games))
	for _, g := range games {
		out = append(out, dto.MigrationGame{ID: g.ID, Name: g.Name, Images: g.Images, Bytes: g.Bytes})
	}
	return &PendingResult{Data: out}, nil
}

// Check runs before a render: a game not converted yet opens the conversion
// dialog instead of rendering. A game whose images are all WebP is marked here.
func (m *Migration) Check(gameID string) (*CheckResult, error) {
	notConverted, err := m.svc.EnsureConverted(gameID)
	if err != nil {
		return nil, err
	}
	return &CheckResult{Data: dto.MigrationCheck{
		Converted:    len(notConverted) == 0,
		NotConverted: len(notConverted),
	}}, nil
}

// Start begins the conversion; the window then polls Status.
func (m *Migration) Start() error {
	return m.svc.Start()
}

// Stop ends the conversion early: images in progress finish, the rest wait for
// the next start. The window lets the user out this way if something goes wrong.
func (m *Migration) Stop() {
	m.svc.Stop()
}

// Status is the current or last conversion run.
func (m *Migration) Status() *StatusResult {
	return &StatusResult{Data: statusDTO(m.svc.Status())}
}

func statusDTO(s servicesMigration.Status) dto.MigrationStatus {
	out := dto.MigrationStatus{
		State:       s.State,
		GamesDone:   s.GamesDone,
		GamesTotal:  s.GamesTotal,
		Game:        s.Game,
		ImagesDone:  s.ImagesDone,
		ImagesTotal: s.ImagesTotal,
		Percent:     progress.Percent(s.ImagesDone, s.ImagesTotal),
		Converted:   s.Converted,
		Failed:      make([]dto.MigrationFailure, 0, len(s.Failed)),
		Skipped:     make([]dto.MigrationSkipped, 0, len(s.Skipped)),
		BackupDir:   s.BackupDir,
		BackupBytes: s.BackupBytes,
		Stopped:     s.Stopped,
	}
	for _, f := range s.Failed {
		out.Failed = append(out.Failed, dto.MigrationFailure{Game: f.GameName, Image: f.Image, Message: f.Message})
	}
	for _, sk := range s.Skipped {
		out.Skipped = append(out.Skipped, dto.MigrationSkipped{Game: sk.GameName, Need: sk.Need, Free: sk.Free})
	}
	return out
}
