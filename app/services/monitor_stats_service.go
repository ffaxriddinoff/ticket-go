package services

import (
	"context"
	"errors"
	"fmt"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"

	"github.com/goravel/framework/contracts/database/orm"
)

var errMonitorStatsMissing = errors.New("monitoring statistics are missing; run artisan migrate")

type MonitorStatsService struct{}

func NewMonitorStatsService() *MonitorStatsService { return &MonitorStatsService{} }

func (s *MonitorStatsService) Summary(ctx context.Context) (*models.MonitoringStat, error) {
	var stat models.MonitoringStat
	if err := facades.Orm().WithContext(ctx).Query().Where("id", 1).First(&stat); err != nil {
		return nil, err
	}
	if stat.ID == 0 {
		return nil, errMonitorStatsMissing
	}
	return &stat, nil
}

func (s *MonitorStatsService) Watch(ctx context.Context, id uint) (*models.Watch, error) {
	var watch models.Watch
	if err := facades.Orm().WithContext(ctx).Query().Where("id", id).First(&watch); err != nil {
		return nil, err
	}
	if watch.ID == 0 {
		return nil, ErrWatchNotFound
	}
	return &watch, nil
}

// Both increments must run in the same transaction while holding the watch row
// lock. SQL increments also serialize updates from different workers/processes.
func incrementWatchCheckStats(tx orm.Query, watchID uint, success bool) error {
	column := "fail_count"
	if success {
		column = "success_count"
	}
	result, err := tx.Exec("UPDATE watches SET "+column+" = "+column+" + 1 WHERE id = ?", watchID)
	if err != nil {
		return fmt.Errorf("update watch statistics: %w", err)
	}
	if result.RowsAffected != 1 {
		return ErrWatchNotFound
	}
	result, err = tx.Exec("UPDATE monitoring_stats SET "+column+" = "+column+" + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ?", 1)
	if err != nil {
		return fmt.Errorf("update monitoring statistics: %w", err)
	}
	if result.RowsAffected != 1 {
		return errMonitorStatsMissing
	}
	return nil
}
