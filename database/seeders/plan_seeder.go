package seeders

import "ticket-backend/app/facades"

type PlanSeeder struct{}

func (s *PlanSeeder) Signature() string {
	return "PlanSeeder"
}

func (s *PlanSeeder) Run() error {
	// Existing tariffs may have been customized in the admin panel.
	// Insert only missing codes, even if the seeder runs more than once.
	_, err := facades.Orm().Query().Exec(`
		INSERT INTO plans (
			code, name, duration_days, max_watches, auto_booking,
			price_uzs, price_stars, is_active, created_at, updated_at
		) VALUES
			('free', 'Free', 0, 1, false, 0, 0, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('start', 'Start', 2, 2, false, 5000, 25, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('plus', 'Plus', 7, 3, false, 12000, 60, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('premium', 'Premium', 30, 5, false, 30000, 150, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (code) DO NOTHING
	`)
	return err
}
