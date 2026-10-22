package models

import (
	"database/sql/driver"

	"github.com/goravel/framework/support/carbon"
)

// Date stores a calendar date, without converting it to a timestamp. The pgx
// simple protocol formats time.Time in UTC, which can move local midnight to
// the previous day when it is inserted into a PostgreSQL DATE column.
type Date struct {
	carbon.Date
}

func NewDate(value *carbon.Carbon) *Date {
	return &Date{Date: *carbon.NewDate(value)}
}

func (d Date) Value() (driver.Value, error) {
	if d.Carbon == nil {
		return nil, nil
	}
	if !d.IsValid() {
		return nil, d.Error
	}
	return d.ToDateString(), nil
}

func (d *Date) Scan(value any) error {
	return d.Date.Scan(value)
}
