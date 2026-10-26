package services

import (
	"context"
	"errors"
	"strings"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"

	"github.com/goravel/framework/support/carbon"
)

var ErrAdminUserNotFound = errors.New("user not found")

const adminActiveSubscriptionSQL = `EXISTS (SELECT 1 FROM plans p WHERE p.id = users.plan_id
	AND p.is_active = true AND LOWER(p.code) <> 'free' AND users.subscription_expires_at > ?)`

type AdminService struct{}
type AdminUsersResult struct {
	Users  []models.User
	Counts map[uint]dto.AdminWatchCountsDto
	Total  int64
}

func NewAdminService() *AdminService { return &AdminService{} }

func (s *AdminService) Dashboard(ctx context.Context) (*dto.AdminDashboardDto, error) {
	result := &dto.AdminDashboardDto{}
	err := facades.Orm().WithContext(ctx).Query().Raw(`SELECT
		(SELECT COUNT(*) FROM users) AS users_total,
		(SELECT COUNT(*) FROM users WHERE `+adminActiveSubscriptionSQL+`) AS active_subscriptions,
		(SELECT COUNT(*) FROM watches) AS watches_total,
		(SELECT COUNT(*) FROM watches WHERE is_active = true AND trip_date >= ?) AS active_watches,
		(SELECT COUNT(*) FROM plans) AS plans_total`, carbon.NewDateTime(carbon.Now()), carbon.Now().ToDateString()).Scan(result)
	if err != nil {
		return nil, err
	}
	stat, err := NewMonitorStatsService().Summary(ctx)
	if err != nil {
		return nil, err
	}
	result.SuccessCount, result.FailCount, result.TotalChecks = stat.SuccessCount, stat.FailCount, stat.TotalChecks()
	if stat.CreatedAt != nil {
		value := stat.CreatedAt.StdTime().UTC()
		result.StatsSince = &value
	}
	return result, nil
}

func (s *AdminService) Users(ctx context.Context, filter dto.AdminUserFilter) (*AdminUsersResult, error) {
	result := &AdminUsersResult{Users: make([]models.User, 0)}
	query := facades.Orm().WithContext(ctx).Query().Model(&models.User{}).With("Plan")
	if filter.Search != "" {
		needle := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(filter.Search) + "%"
		query = query.Where("(display_name ILIKE ? OR COALESCE(username, '') ILIKE ? OR CAST(telegram_id AS text) ILIKE ?)", needle, needle, needle)
	}
	if filter.SubscriptionsOnly {
		query = query.Where("EXISTS (SELECT 1 FROM plans p WHERE p.id = users.plan_id AND LOWER(p.code) <> 'free')")
	}
	switch filter.Status {
	case "active":
		query = query.Where(adminActiveSubscriptionSQL, carbon.NewDateTime(carbon.Now()))
	case "inactive":
		query = query.Where("NOT "+adminActiveSubscriptionSQL, carbon.NewDateTime(carbon.Now()))
	}
	if err := query.OrderByDesc("id").Paginate(filter.Page, filter.PerPage, &result.Users, &result.Total); err != nil {
		return nil, err
	}
	ids := make([]any, 0, len(result.Users))
	for _, user := range result.Users {
		ids = append(ids, user.ID)
	}
	var err error
	result.Counts, err = s.watchCounts(ctx, ids)
	return result, err
}

func (s *AdminService) User(ctx context.Context, id uint) (*models.User, dto.AdminWatchCountsDto, error) {
	var user models.User
	if err := facades.Orm().WithContext(ctx).Query().With("Plan").Where("id", id).First(&user); err != nil {
		return nil, dto.AdminWatchCountsDto{}, err
	}
	if user.ID == 0 {
		return nil, dto.AdminWatchCountsDto{}, ErrAdminUserNotFound
	}
	counts, err := s.watchCounts(ctx, []any{id})
	return &user, counts[id], err
}

func (s *AdminService) UserWatches(ctx context.Context, id uint, page, perPage int) ([]models.Watch, int64, error) {
	exists, err := facades.Orm().WithContext(ctx).Query().Model(&models.User{}).Where("id", id).Exists()
	if err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, ErrAdminUserNotFound
	}
	watches := make([]models.Watch, 0)
	var total int64
	err = facades.Orm().WithContext(ctx).Query().Where("user_id", id).OrderByDesc("id").Paginate(page, perPage, &watches, &total)
	return watches, total, err
}

func (s *AdminService) watchCounts(ctx context.Context, ids []any) (map[uint]dto.AdminWatchCountsDto, error) {
	result := make(map[uint]dto.AdminWatchCountsDto)
	if len(ids) == 0 {
		return result, nil
	}
	rows := make([]dto.AdminWatchCountsDto, 0)
	err := facades.Orm().WithContext(ctx).Query().Table("watches").
		SelectRaw(`user_id, COUNT(*) AS watch_count,
			COUNT(*) FILTER (WHERE is_active = true AND trip_date >= ?) AS active_watch_count,
			COALESCE(SUM(success_count), 0) AS success_count, COALESCE(SUM(fail_count), 0) AS fail_count`, carbon.Now().ToDateString()).
		WhereIn("user_id", ids).GroupBy("user_id").Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.UserID] = row
	}
	return result, nil
}
