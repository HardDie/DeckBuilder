package system

import (
	"github.com/HardDie/DeckBuilder/bindings/errfmt"
	"github.com/HardDie/DeckBuilder/internal/config"
	"github.com/HardDie/DeckBuilder/internal/dto"
	entitiesSettings "github.com/HardDie/DeckBuilder/internal/entities/settings"
	"github.com/HardDie/DeckBuilder/internal/network"
	renderprogress "github.com/HardDie/DeckBuilder/internal/render/progress"
	servicesSystem "github.com/HardDie/DeckBuilder/internal/services/system"
	"github.com/HardDie/DeckBuilder/pkg/progress"
)

type SettingsResult struct {
	Data dto.Settings `json:"data"`
}

type StatusResult struct {
	Data dto.Status `json:"data"`
}

type DownloadStatusResult struct {
	Data dto.DownloadStatus `json:"data"`
}

type VersionResult struct {
	Data string `json:"data"`
}

// PreviewImageRequest is the image the dialog will save: a link, or a file sent
// from JS as a base64 string. A link is downloaded; a save keeps the link.
type PreviewImageRequest struct {
	Image     string `json:"image"`
	ImageFile []byte `json:"imageFile"`
}

// PreviewImageResult is the WebP a save would store, base64 in JSON.
type PreviewImageResult struct {
	Data []byte `json:"data"`
}

type UpdateSettingsRequest struct {
	Lang             string  `json:"lang"`
	EnableBackShadow bool    `json:"enable_back_shadow"`
	CardScale        float64 `json:"card_scale"`
	LogLevel         string  `json:"log_level"`
}

type System struct {
	cfg config.Config
	svc servicesSystem.System
}

func New(cfg config.Config, svc servicesSystem.System) *System {
	return &System{cfg: cfg, svc: svc}
}

func (s *System) GetSettings() (*SettingsResult, error) {
	setting, err := s.svc.GetSettings()
	if err != nil {
		return nil, err
	}
	return &SettingsResult{Data: settingsDTO(*setting)}, nil
}

func (s *System) UpdateSettings(req UpdateSettingsRequest) (*SettingsResult, error) {
	setting, err := s.svc.UpdateSettings(servicesSystem.UpdateSettingsRequest{
		Lang:             req.Lang,
		EnableBackShadow: req.EnableBackShadow,
		CardScale:        req.CardScale,
		LogLevel:         req.LogLevel,
	})
	if err != nil {
		return nil, err
	}
	return &SettingsResult{Data: settingsDTO(*setting)}, nil
}

// PreviewImage returns the WebP a save would store (ADR 027).
// The dialog shows it; an error means the image cannot be saved.
func (s *System) PreviewImage(req PreviewImageRequest) (*PreviewImageResult, error) {
	data, err := s.svc.PreviewImage(req.Image, req.ImageFile)
	if err != nil {
		return nil, err
	}
	return &PreviewImageResult{Data: data}, nil
}

func (s *System) Status() *StatusResult {
	status := renderprogress.Get()
	switch status.Status {
	case renderprogress.Error, renderprogress.Done, renderprogress.Stopped:
		renderprogress.Reset()
	}
	kind := "No process"
	if status.Status != renderprogress.Empty {
		kind = "Image generation"
	}

	result := dto.Status{
		Type:     kind,
		Progress: status.Percent,
		Status:   status.Status,
		Done:     status.Done,
		Total:    status.Total,
	}
	if status.Status == renderprogress.Error {
		// The window shows this as an error toast; compose already logged the details.
		result.Message = errfmt.Text(status.Err)
	}
	return &StatusResult{Data: result}
}

// DownloadStatus reports the image download of a pending save.
// The window polls it while a create or update runs.
func (s *System) DownloadStatus() *DownloadStatusResult {
	return &DownloadStatusResult{Data: downloadStatusDTO(network.DownloadProgress())}
}

func downloadStatusDTO(state network.DownloadState) dto.DownloadStatus {
	status := dto.DownloadStatus{
		Active: state.Active,
		Done:   state.Done,
		Total:  state.Total,
	}
	status.Percent = progress.Percent(state.Done, state.Total)
	return status
}

func (s *System) GetVersion() *VersionResult {
	return &VersionResult{Data: s.cfg.Version}
}

func settingsDTO(setting entitiesSettings.Settings) dto.Settings {
	return dto.Settings{
		Lang:             setting.Lang,
		EnableBackShadow: setting.EnableBackShadow,
		CardScale:        setting.CardScale,
		LogLevel:         setting.LogLevel,
	}
}
