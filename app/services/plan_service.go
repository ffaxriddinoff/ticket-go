package services

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"ticket-backend/app/dto"
	"ticket-backend/app/facades"
	"ticket-backend/app/models"
	"unicode/utf8"

	"github.com/goravel/framework/contracts/database/orm"
)

var ErrPlanNotFound = errors.New("plan not found")
var ErrPlanCodeExists = errors.New("plan code already exists")
var planCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,49}$`)

type AdminValidationError struct{ Fields map[string][]string }

func (e *AdminValidationError) Error() string { return "invalid admin input" }

type PlanService struct{}

func NewPlanService() *PlanService { return &PlanService{} }

const defaultFreeWatchLimit = 1

// The app remains usable before the administrator creates a Free tariff.
func defaultFreePlan() models.Plan {
	return models.Plan{Code: "free", Name: "Free", MaxWatches: defaultFreeWatchLimit, IsActive: true}
}

func freePlan(query orm.Query) (models.Plan, error) {
	var plan models.Plan
	err := query.Where("LOWER(code) = ?", "free").Where("is_active", true).OrderBy("id").First(&plan)
	if err != nil {
		return plan, err
	}
	if plan.ID == 0 {
		plan = defaultFreePlan()
	}
	return plan, nil
}

func effectivePlan(query orm.Query, user models.User) (models.Plan, error) {
	if user.HasActiveSubscription() {
		return *user.Plan, nil
	}
	return freePlan(query)
}

func (s *PlanService) Effective(ctx context.Context, user models.User) (models.Plan, error) {
	return effectivePlan(facades.Orm().WithContext(ctx).Query(), user)
}

func (s *PlanService) Active(ctx context.Context) ([]models.Plan, error) {
	plans := make([]models.Plan, 0)
	err := facades.Orm().WithContext(ctx).Query().Where("is_active", true).
		OrderByRaw("CASE WHEN LOWER(code) = 'free' THEN 0 ELSE 1 END").
		OrderBy("duration_days").OrderBy("id").Find(&plans)
	if err != nil {
		return nil, err
	}
	for _, plan := range plans {
		if strings.EqualFold(plan.Code, "free") {
			return plans, nil
		}
	}
	return append([]models.Plan{defaultFreePlan()}, plans...), nil
}

func (s *PlanService) List(ctx context.Context) ([]models.Plan, error) {
	plans := make([]models.Plan, 0)
	err := facades.Orm().WithContext(ctx).Query().OrderBy("id").Find(&plans)
	return plans, err
}

func (s *PlanService) Create(ctx context.Context, input dto.AdminPlanDto) (*models.Plan, error) {
	if err := validateAdminPlan(&input); err != nil {
		return nil, err
	}
	plan := models.Plan{}
	fillAdminPlan(&plan, input)
	if err := facades.Orm().WithContext(ctx).Query().Create(&plan); err != nil {
		return nil, planWriteError(err)
	}
	return &plan, nil
}

func (s *PlanService) Update(ctx context.Context, id uint, input dto.AdminPlanDto) (*models.Plan, error) {
	if err := validateAdminPlan(&input); err != nil {
		return nil, err
	}
	var plan models.Plan
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := tx.Where("id", id).LockForUpdate().First(&plan); err != nil {
			return err
		}
		if plan.ID == 0 {
			return ErrPlanNotFound
		}
		if plan.Code != input.Code {
			return &AdminValidationError{Fields: map[string][]string{"code": {"Plan code cannot be changed."}}}
		}
		fillAdminPlan(&plan, input)
		return tx.Save(&plan)
	})
	if err != nil {
		return nil, planWriteError(err)
	}
	return &plan, nil
}

func validateAdminPlan(input *dto.AdminPlanDto) error {
	input.Code = strings.ToLower(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	fields := make(map[string][]string)
	if !planCodePattern.MatchString(input.Code) {
		fields["code"] = []string{"Use 1–50 lowercase letters, digits, underscores or hyphens, starting with a letter."}
	}
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		fields["name"] = []string{"Name must contain 1–100 characters."}
	}
	if (input.Code == "free" && input.DurationDays != 0) || (input.Code != "free" && (input.DurationDays < 1 || input.DurationDays > 3650)) {
		fields["duration_days"] = []string{"Use 0 for free or 1–3650 days for a paid plan."}
	}
	if input.MaxWatches < 1 || input.MaxWatches > 100000 {
		fields["max_watches"] = []string{"Use 1–100000 watches."}
	}
	if input.PriceUZS != nil && (*input.PriceUZS < 0 || *input.PriceUZS > 1000000000000) {
		fields["price_uzs"] = []string{"Price must be between 0 and 1000000000000."}
	}
	if input.PriceStars != nil && (*input.PriceStars < 0 || *input.PriceStars > 1000000000) {
		fields["price_stars"] = []string{"Price must be between 0 and 1000000000."}
	}
	if input.IsActive == nil {
		fields["is_active"] = []string{"Active state is required."}
	}
	if len(fields) > 0 {
		return &AdminValidationError{Fields: fields}
	}
	return nil
}

func fillAdminPlan(plan *models.Plan, input dto.AdminPlanDto) {
	plan.Code, plan.Name, plan.DurationDays, plan.MaxWatches = input.Code, input.Name, input.DurationDays, input.MaxWatches
	plan.PriceUZS, plan.PriceStars, plan.IsActive = input.PriceUZS, input.PriceStars, *input.IsActive
}

func planWriteError(err error) error {
	var state interface{ SQLState() string }
	if errors.As(err, &state) && state.SQLState() == "23505" {
		return ErrPlanCodeExists
	}
	return err
}
