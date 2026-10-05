package migration

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/dto"
	servicesMigration "github.com/HardDie/DeckBuilder/internal/services/migration"
)

type stub struct {
	pending  []servicesMigration.PendingGame
	err      error
	startErr error
	status   servicesMigration.Status
	stopped  *bool
	missing  []servicesMigration.NotConverted
}

func (s stub) Pending() ([]servicesMigration.PendingGame, error) { return s.pending, s.err }
func (s stub) Start() error                                      { return s.startErr }
func (s stub) Status() servicesMigration.Status                  { return s.status }
func (s stub) EnsureConverted(string) ([]servicesMigration.NotConverted, error) {
	return s.missing, s.err
}
func (s stub) Stop() {
	if s.stopped != nil {
		*s.stopped = true
	}
}

func TestPending(t *testing.T) {
	m := New(stub{pending: []servicesMigration.PendingGame{{ID: "g", Name: "Game", Images: 3, Bytes: 42}}})
	res, err := m.Pending()
	require.NoError(t, err)
	assert.Equal(t, []dto.MigrationGame{{ID: "g", Name: "Game", Images: 3, Bytes: 42}}, res.Data)

	res, err = New(stub{}).Pending()
	require.NoError(t, err)
	assert.NotNil(t, res.Data, "an empty list, not null, so the window can read its length")

	_, err = New(stub{err: errors.New("disk")}).Pending()
	assert.Error(t, err)
}

func TestStartAndStatus(t *testing.T) {
	m := New(stub{startErr: apperr.ErrMigrationInProgress, status: servicesMigration.Status{
		State: servicesMigration.StateDone, GamesDone: 2, GamesTotal: 2, Converted: 7,
		Failed:      []servicesMigration.Failure{{GameID: "g", GameName: "Game", Image: "a/cards/1", Message: "bad"}},
		Skipped:     []servicesMigration.Skipped{{GameID: "h", GameName: "Huge", Need: 10, Free: 1}},
		BackupDir:   "/data/backup/webp",
		BackupBytes: 99,
		Stopped:     true,
	}})
	assert.ErrorIs(t, m.Start(), apperr.ErrMigrationInProgress)
	assert.Equal(t, dto.MigrationStatus{
		State: "done", GamesDone: 2, GamesTotal: 2, Converted: 7,
		Failed:      []dto.MigrationFailure{{Game: "Game", Image: "a/cards/1", Message: "bad"}},
		Skipped:     []dto.MigrationSkipped{{Game: "Huge", Need: 10, Free: 1}},
		BackupDir:   "/data/backup/webp",
		BackupBytes: 99,
		Stopped:     true,
	}, m.Status().Data)

	stopped := false
	New(stub{stopped: &stopped}).Stop()
	assert.True(t, stopped, "Stop reaches the service")

	empty := New(stub{status: servicesMigration.Status{State: servicesMigration.StateIdle}}).Status().Data
	assert.NotNil(t, empty.Failed)
	assert.NotNil(t, empty.Skipped)
}

func TestCheck(t *testing.T) {
	res, err := New(stub{}).Check("g")
	require.NoError(t, err)
	assert.Equal(t, dto.MigrationCheck{Converted: true}, res.Data)

	res, err = New(stub{missing: make([]servicesMigration.NotConverted, 3)}).Check("g")
	require.NoError(t, err)
	assert.Equal(t, dto.MigrationCheck{NotConverted: 3}, res.Data)

	_, err = New(stub{err: apperr.ErrGameNotFound}).Check("missing")
	assert.ErrorIs(t, err, apperr.ErrGameNotFound)
}
