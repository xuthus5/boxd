package controlplane

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/xuthus5/boxd/control"
	"github.com/xuthus5/boxd/kernel"
)

// SettingsService implements preference reads and writes.
type SettingsService struct {
	repository control.SettingsRepository
	audit      control.AuditRecorder
	logChanged func(context.Context, string) error
	now        func() time.Time
}

func (s *SettingsService) SetAuditor(recorder control.AuditRecorder) { s.audit = recorder }

func (s *SettingsService) SetRuntimeLogLevelChanged(fn func(context.Context, string) error) {
	if s == nil {
		return
	}
	s.logChanged = fn
}

var _ control.SettingsAPI = (*SettingsService)(nil)

// NewSettingsService constructs a settings use-case service.
func NewSettingsService(repository control.SettingsRepository) *SettingsService {
	return &SettingsService{repository: repository, now: time.Now}
}

func (s *SettingsService) List(ctx context.Context) ([]control.Setting, error) {
	return s.repository.List(ctx)
}

func (s *SettingsService) Get(ctx context.Context, key string) (control.Setting, bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return control.Setting{}, false, kernel.NewError(kernel.ErrCodeInvalidConfig, "settings.get", "setting key is required")
	}
	return s.repository.Get(ctx, key)
}

func (s *SettingsService) Set(ctx context.Context, key, value string) (control.Setting, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return control.Setting{}, kernel.NewError(kernel.ErrCodeInvalidConfig, "settings.set", "setting key is required")
	}
	if key == control.SettingRuntimeLogLevel {
		if !control.ValidRuntimeLogLevel(value) {
			return control.Setting{}, kernel.NewError(
				kernel.ErrCodeInvalidConfig,
				"settings.set",
				"runtime log level must be trace, debug, info, warn, or error",
			)
		}
		value = control.NormalizeRuntimeLogLevel(value)
	}
	var previous control.Setting
	var hadPrevious bool
	if key == control.SettingRuntimeLogLevel {
		var err error
		previous, hadPrevious, err = s.repository.Get(ctx, key)
		if err != nil {
			return control.Setting{}, err
		}
	}
	setting := control.Setting{Key: key, Value: value, UpdatedAt: s.now().UTC()}
	if err := s.repository.Upsert(ctx, setting); err != nil {
		return control.Setting{}, err
	}
	if key == control.SettingRuntimeLogLevel && s.logChanged != nil {
		if err := s.logChanged(ctx, value); err != nil {
			rollback := previous
			if !hadPrevious {
				rollback = control.Setting{Key: key, Value: control.DefaultRuntimeLogLevel}
			}
			rollback.UpdatedAt = s.now().UTC()
			if rollbackErr := s.repository.Upsert(ctx, rollback); rollbackErr != nil {
				return control.Setting{}, errors.Join(err, rollbackErr)
			}
			return control.Setting{}, err
		}
	}
	recordAudit(ctx, s.audit, "settings.set", map[string]any{"key": setting.Key})
	return setting, nil
}
