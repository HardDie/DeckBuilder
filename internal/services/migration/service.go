package migration

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/HardDie/DeckBuilder/internal/apperr"
	"github.com/HardDie/DeckBuilder/internal/config"
	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
	"github.com/HardDie/DeckBuilder/internal/fs"
	"github.com/HardDie/DeckBuilder/internal/images"
	"github.com/HardDie/DeckBuilder/internal/images/webp"
	repositoriesGame "github.com/HardDie/DeckBuilder/internal/repositories/game"
	"github.com/HardDie/DeckBuilder/internal/repositories/gameimages"
	"github.com/HardDie/DeckBuilder/pkg/progress"
)

const (
	// spaceFactor and spaceMargin size the free space a game needs before it starts:
	// a backup of every image (1×), new files up to 1.5× larger, and a margin.
	spaceFactor = 2.5
	spaceMargin = 64 << 20
)

type migration struct {
	cfg       *config.Config
	games     repositoriesGame.Game
	images    gameimages.GameImages
	freeSpace func(path string) (uint64, error)

	status *progress.Tracker[Status]
	// stop is set by Stop and read before every game and image.
	stop atomic.Bool
}

func New(cfg *config.Config, games repositoriesGame.Game, gameImages gameimages.GameImages) Migration {
	return &migration{
		cfg:       cfg,
		games:     games,
		images:    gameImages,
		freeSpace: fs.FreeSpace,
		status:    progress.New(Status{State: StateIdle}),
	}
}

func (m *migration) Pending() ([]PendingGame, error) {
	all, err := m.games.GetAll()
	if err != nil {
		return nil, err
	}
	var pending []PendingGame
	for _, g := range all {
		if g.ImageFormat == entitiesGame.ImageFormatWebP {
			continue
		}
		refs, size, err := m.listImages(g.ID)
		if err != nil {
			return nil, err
		}
		pending = append(pending, PendingGame{ID: g.ID, Name: g.Name, Images: len(refs), Bytes: size})
	}
	return pending, nil
}

func (m *migration) Start() error {
	running := false
	m.status.Update(func(s *Status) {
		if s.State == StateRunning {
			running = true
			return
		}
		*s = Status{State: StateRunning, BackupDir: filepath.Join(m.cfg.Backups(), "webp")}
		m.stop.Store(false)
	})
	if running {
		return apperr.ErrMigrationInProgress
	}

	pending, err := m.Pending()
	if err != nil {
		m.update(func(s *Status) { s.State = StateIdle })
		return err
	}
	m.update(func(s *Status) { s.GamesTotal = len(pending) })
	go m.run(pending)
	return nil
}

func (m *migration) Stop() {
	m.status.Update(func(s *Status) {
		if s.State == StateRunning {
			m.stop.Store(true)
		}
	})
}

func (m *migration) Status() Status {
	s := m.status.Get()
	s.Failed = append([]Failure(nil), s.Failed...)
	s.Skipped = append([]Skipped(nil), s.Skipped...)
	return s
}

func (m *migration) update(change func(*Status)) {
	m.status.Update(change)
}

// run converts the games one after another. A game that fails is reported
// and the next one starts; closing the app at any point is safe (ADR 027).
func (m *migration) run(pending []PendingGame) {
	start := time.Now()
	for _, g := range pending {
		if m.stop.Load() {
			break
		}
		m.convertGame(g)
		m.update(func(s *Status) { s.GamesDone++ })
	}
	m.update(func(s *Status) {
		s.State = StateDone
		s.Stopped = m.stop.Load()
		s.Game, s.ImagesDone, s.ImagesTotal = "", 0, 0
	})
	st := m.Status()
	slog.Info("image migration finished", "games", len(pending), "converted", st.Converted,
		"failed", len(st.Failed), "skipped", len(st.Skipped), "backup_bytes", st.BackupBytes,
		"duration_ms", time.Since(start).Milliseconds())
}

func (m *migration) convertGame(g PendingGame) {
	start := time.Now()
	refs, size, err := m.listImages(g.ID)
	if err != nil {
		m.fail(g, "", err)
		return
	}
	need := uint64(float64(size)*spaceFactor) + spaceMargin
	free, err := m.freeSpace(m.cfg.Data)
	if err != nil {
		m.fail(g, "", err)
		return
	}
	if free < need {
		slog.Warn("image migration: not enough disk space", "game", g.ID, "need", need, "free", free)
		m.update(func(s *Status) {
			s.Skipped = append(s.Skipped, Skipped{GameID: g.ID, GameName: g.Name, Need: need, Free: free})
		})
		return
	}
	m.update(func(s *Status) { s.Game, s.ImagesDone, s.ImagesTotal = g.Name, 0, len(refs) })
	slog.Info("image migration: game started", "game", g.ID, "images", len(refs), "bytes", size)

	failed, left := 0, 0
	var mu sync.Mutex
	jobs := make(chan gameimages.Ref)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), max(len(refs), 1)) {
		wg.Go(func() {
			for ref := range jobs {
				if m.stop.Load() {
					mu.Lock()
					left++
					mu.Unlock()
					continue
				}
				if err := m.convertImage(ref); err != nil {
					mu.Lock()
					failed++
					mu.Unlock()
					m.fail(g, ref.String(), err)
				}
				m.update(func(s *Status) { s.ImagesDone++ })
			}
		})
	}
	for _, ref := range refs {
		jobs <- ref
	}
	close(jobs)
	wg.Wait()

	if failed > 0 || left > 0 {
		slog.Warn("image migration: game not finished", "game", g.ID, "failed", failed, "stopped_before", left)
		return
	}
	if _, err := m.games.SetImageFormat(g.ID, entitiesGame.ImageFormatWebP); err != nil {
		m.fail(g, "", err)
		return
	}
	slog.Info("image migration: game done", "game", g.ID, "duration_ms", time.Since(start).Milliseconds())
}

// convertImage turns one image into WebP: skip one that already is, convert and
// verify, back the original up, then replace it atomically. On any error the
// file is unchanged. A panic becomes this image's error.
func (m *migration) convertImage(ref gameimages.Ref) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v\n%s", r, debug.Stack())
		}
	}()
	data, err := m.images.Read(ref)
	if err != nil {
		return err
	}
	if webp.IsWebP(data) {
		return nil
	}
	converted, err := images.ToWebP(data)
	if err != nil {
		return err
	}
	ext, err := images.ImageType(data)
	if err != nil {
		return err
	}
	if _, err := m.images.Backup(ref, data, ext); err != nil {
		return err
	}
	if err := m.images.Replace(ref, converted); err != nil {
		return err
	}
	m.update(func(s *Status) {
		s.Converted++
		s.BackupBytes += int64(len(data))
	})
	return nil
}

func (m *migration) listImages(gameID string) ([]gameimages.Ref, int64, error) {
	refs, err := m.images.List(gameID)
	if err != nil {
		return nil, 0, err
	}
	var size int64
	for _, ref := range refs {
		n, err := m.images.Size(ref)
		if err != nil {
			return nil, 0, err
		}
		size += n
	}
	return refs, size, nil
}

// fail records why an image (or, with image "", the whole game) was not converted.
// The message is the user's; an unexpected cause goes to the log in full.
func (m *migration) fail(g PendingGame, image string, err error) {
	msg := apperr.Message(err)
	if msg == apperr.Unexpected {
		slog.Error("image migration failed", "game", g.ID, "image", image, "err", err)
	} else {
		slog.Warn("image migration: image not converted", "game", g.ID, "image", image, "err", err)
	}
	m.update(func(s *Status) {
		s.Failed = append(s.Failed, Failure{GameID: g.ID, GameName: g.Name, Image: image, Message: msg})
	})
}

func (m *migration) EnsureConverted(gameID string) ([]NotConverted, error) {
	g, err := m.games.GetByID(gameID)
	if err != nil {
		return nil, err
	}
	refs, err := m.images.List(gameID)
	if err != nil {
		return nil, err
	}
	var missing []NotConverted
	for _, ref := range refs {
		ok, err := m.images.IsWebP(ref)
		if err != nil {
			return nil, err
		}
		if !ok {
			missing = append(missing, notConverted(ref))
		}
	}
	marked := g.ImageFormat == entitiesGame.ImageFormatWebP
	if len(missing) > 0 {
		if marked {
			// The marker was wrong (a hand-made archive, a file replaced by hand):
			// the game needs converting again, like a game from an older version.
			if _, err := m.games.SetImageFormat(gameID, ""); err != nil {
				return nil, err
			}
			slog.Warn("game marked webp holds other formats; it needs converting", "game", gameID, "images", len(missing))
		}
		return missing, nil
	}
	if !marked {
		// Every image is WebP (the user replaced the broken ones): mark the game now.
		if _, err := m.games.SetImageFormat(gameID, entitiesGame.ImageFormatWebP); err != nil {
			return nil, err
		}
		slog.Info("game marked webp at render", "game", gameID)
	}
	return nil, nil
}

// notConverted names an image by its catalog level, from its folder path.
func notConverted(ref gameimages.Ref) NotConverted {
	n := NotConverted{Place: ref.String()}
	if len(ref.Path) >= 1 {
		n.Collection = ref.Path[0]
	}
	if len(ref.Path) >= 2 {
		n.Deck = ref.Path[1]
	}
	if len(ref.Path) == 3 && ref.Path[2] == "cards" {
		if id, err := strconv.ParseInt(ref.Name, 10, 64); err == nil {
			n.CardID = id
		}
	}
	return n
}
