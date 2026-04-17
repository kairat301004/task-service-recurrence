package task

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type RecurrenceType string

const (
	RecurrenceDaily    RecurrenceType = "daily"
	RecurrenceMonthly  RecurrenceType = "monthly"
	RecurrenceSpecific RecurrenceType = "specific"
	RecurrenceEvenOdd  RecurrenceType = "evenodd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	Interval      int            `json:"interval,omitempty"`
	DayOfMonth    int            `json:"day_of_month,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
	EvenOddType   string         `json:"even_odd_type,omitempty"`
	EndDate       *time.Time     `json:"end_date,omitempty"`
}

// Value implements driver.Valuer для сохранения в БД как JSONB
func (r Recurrence) Value() (driver.Value, error) {
	if r.Type == "" {
		return nil, nil
	}
	return json.Marshal(r)
}

// Scan implements sql.Scanner для чтения из БД
func (r *Recurrence) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	var b []byte
	switch v := value.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return fmt.Errorf("unsupported type for Recurrence: %T", value)
	}

	if len(b) == 0 {
		return nil
	}

	return json.Unmarshal(b, r)
}

func (r *Recurrence) Validate() error {
	switch r.Type {
	case RecurrenceDaily:
		if r.Interval < 1 {
			return errors.New("daily interval must be >= 1")
		}
	case RecurrenceMonthly:
		if r.DayOfMonth < 1 || r.DayOfMonth > 30 {
			return errors.New("monthly day_of_month must be between 1 and 30")
		}
	case RecurrenceSpecific:
		if len(r.SpecificDates) == 0 {
			return errors.New("specific_dates cannot be empty")
		}
	case RecurrenceEvenOdd:
		if r.EvenOddType != "even" && r.EvenOddType != "odd" {
			return errors.New("even_odd_type must be 'even' or 'odd'")
		}
	default:
		return errors.New("invalid recurrence type")
	}
	return nil
}
