package services

import (
	"context"
	"errors"
	"sync"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"

	"github.com/goravel/framework/contracts/database/orm"
)

var (
	ErrMonitoringPaused          = errors.New("scheduled monitoring is paused")
	ErrMonitoringSettingsMissing = errors.New("monitoring settings are missing; run migrations")
	ErrMonitoringSchedulerOff    = errors.New("watch scheduler is disabled in server configuration")
)

// Only scheduled batches register here. Interactive searches, account login,
// and manually invoked console checks never use this cancellation context.
var scheduledMonitoring = &monitoringRuns{runs: make(map[uint64]context.CancelCauseFunc)}

type monitoringRuns struct {
	mu       sync.Mutex
	known    bool
	enabled  bool
	revision uint64
	nextID   uint64
	runs     map[uint64]context.CancelCauseFunc
}

type MonitoringControlService struct{}

func NewMonitoringControlService() *MonitoringControlService { return &MonitoringControlService{} }

func (*MonitoringControlService) Status(ctx context.Context) (*dto.MonitoringStatusDto, error) {
	var setting models.MonitoringSetting
	if err := facades.Orm().WithContext(ctx).Query().Where("id", 1).First(&setting); err != nil {
		return nil, err
	}
	if setting.ID == 0 {
		return nil, ErrMonitoringSettingsMissing
	}
	scheduledMonitoring.mu.Lock()
	scheduledMonitoring.applyLocked(setting)
	scheduledMonitoring.mu.Unlock()
	return monitoringStatus(setting), nil
}

func (*MonitoringControlService) SetEnabled(ctx context.Context, enabled bool, adminID uint) (*dto.MonitoringStatusDto, error) {
	if enabled && !facades.Config().GetBool("watch_monitor.enabled", false) {
		return nil, ErrMonitoringSchedulerOff
	}
	// Serialize local updates with batch registration. Revisions also prevent a
	// delayed status read from undoing a newer pause or reviving a canceled batch.
	scheduledMonitoring.mu.Lock()
	defer scheduledMonitoring.mu.Unlock()
	var setting models.MonitoringSetting
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := tx.Where("id", 1).LockForUpdate().First(&setting); err != nil {
			return err
		}
		if setting.ID == 0 {
			return ErrMonitoringSettingsMissing
		}
		if setting.Enabled == enabled {
			return nil
		}
		setting.Enabled = enabled
		setting.Revision++
		setting.UpdatedBy = &adminID
		return tx.Save(&setting)
	})
	if err != nil {
		return nil, err
	}
	scheduledMonitoring.applyLocked(setting)
	return monitoringStatus(setting), nil
}

// Run wraps only the five-second/minutely schedules. A DB read failure prevents
// a new batch from starting; pausing does not touch individual watch settings.
func (s *MonitoringControlService) Run(ctx context.Context, callback func(context.Context) error) error {
	status, err := s.Status(ctx)
	if err != nil {
		return err
	}
	if !status.Enabled || !status.SchedulerEnabled || ctx.Err() != nil {
		return ctx.Err()
	}
	runs := scheduledMonitoring
	runs.mu.Lock()
	if !runs.enabled || runs.revision != status.Revision {
		runs.mu.Unlock()
		return nil
	}
	runCtx, cancel := context.WithCancelCause(ctx)
	runs.nextID++
	id := runs.nextID
	runs.runs[id] = cancel
	runs.mu.Unlock()
	defer func() {
		cancel(nil)
		runs.mu.Lock()
		delete(runs.runs, id)
		runs.mu.Unlock()
	}()
	err = callback(runCtx)
	if errors.Is(context.Cause(runCtx), ErrMonitoringPaused) {
		return nil
	}
	return err
}

// Caller holds mu. A stop/start cycle must create new contexts, even when an
// older batch is still cleaning up its leases.
func (r *monitoringRuns) applyLocked(setting models.MonitoringSetting) {
	if r.known && setting.Revision < r.revision {
		return
	}
	if !setting.Enabled || (r.known && setting.Revision != r.revision) {
		for _, cancel := range r.runs {
			cancel(ErrMonitoringPaused)
		}
	}
	r.known, r.enabled, r.revision = true, setting.Enabled, setting.Revision
}

func monitoringStatus(setting models.MonitoringSetting) *dto.MonitoringStatusDto {
	result := &dto.MonitoringStatusDto{
		Enabled: setting.Enabled, Revision: setting.Revision,
		SchedulerEnabled: facades.Config().GetBool("watch_monitor.enabled", false),
	}
	if setting.UpdatedAt != nil {
		value := setting.UpdatedAt.StdTime().UTC()
		result.UpdatedAt = &value
	}
	return result
}
