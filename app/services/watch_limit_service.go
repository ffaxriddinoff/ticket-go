package services

import (
	"context"
	"errors"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/support/carbon"
)

var ErrWatchLimitReached = errors.New("active watch limit reached")

// Serialize requests that can consume or release a user's watch allowance.
func lockWatchOwner(tx orm.Query, userID uint) (models.User, error) {
	var user models.User
	err := tx.With("Plan").Where("id", userID).LockForUpdate().First(&user)
	if err != nil {
		return user, err
	}
	if user.ID == 0 {
		return user, ErrAdminUserNotFound
	}
	return user, nil
}

func activeWatchQuery(query orm.Query, userID uint) orm.Query {
	return query.Model(&models.Watch{}).Where("user_id", userID).
		Where("is_active", true).Where("trip_date >= ?", carbon.Now().ToDateString())
}

func ensureWatchSlot(tx orm.Query, user models.User) error {
	plan, err := effectivePlan(tx, user)
	if err != nil {
		return err
	}
	count, err := activeWatchQuery(tx, user.ID).Count()
	if err != nil {
		return err
	}
	if count >= int64(max(0, plan.MaxWatches)) {
		return ErrWatchLimitReached
	}
	return nil
}

func consumesWatchSlot(watch models.Watch) bool {
	return watch.IsActive && watch.TripDate != nil && watch.TripDate.ToDateString() >= carbon.Now().ToDateString()
}

// Caller holds the user row lock. Keep the oldest active watches; invalidate
// in-flight checks for the excess without deleting settings or statistics.
func pauseOverflowWatches(tx orm.Query, user models.User) error {
	plan, err := effectivePlan(tx, user)
	if err != nil {
		return err
	}
	result, err := tx.Exec(`UPDATE watches SET is_active = false, revision = revision + 1,
		check_token = NULL, check_expires_at = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE id IN (
			SELECT id FROM watches WHERE user_id = ? AND is_active = true AND trip_date >= ?
			ORDER BY id OFFSET ?
		)`, user.ID, carbon.Now().ToDateString(), max(0, plan.MaxWatches))
	if err == nil && result.RowsAffected > 0 {
		facades.Log().Infof("watch limit reconciled: user_id=%d paused=%d limit=%d", user.ID, result.RowsAffected, plan.MaxWatches)
	}
	return err
}

// Run with the existing minute batch, even if a user has not opened the app.
// Only users above their allowance need a transaction and row locks.
func reconcileWatchLimits(ctx context.Context) error {
	query := facades.Orm().WithContext(ctx).Query()
	free, err := freePlan(query)
	if err != nil {
		return err
	}
	var excess []struct{ UserID uint }
	err = query.Raw(`SELECT w.user_id
		FROM watches w JOIN users u ON u.id = w.user_id
		LEFT JOIN plans p ON p.id = u.plan_id
		WHERE w.is_active = true AND w.trip_date >= ?
		GROUP BY w.user_id, p.is_active, p.code, p.max_watches, u.subscription_expires_at
		HAVING COUNT(*) > CASE
			WHEN p.is_active = true AND LOWER(p.code) <> 'free' AND u.subscription_expires_at > ?
			THEN GREATEST(p.max_watches, 0) ELSE ? END`,
		carbon.Now().ToDateString(), time.Now(), max(0, free.MaxWatches)).Scan(&excess)
	if err != nil {
		return err
	}
	var failures []error
	for _, item := range excess {
		err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
			user, err := lockWatchOwner(tx, item.UserID)
			if err != nil {
				return err
			}
			return pauseOverflowWatches(tx, user)
		})
		if err != nil {
			failures = append(failures, err)
		}
		if ctx.Err() != nil {
			return errors.Join(append(failures, ctx.Err())...)
		}
	}
	return errors.Join(failures...)
}
