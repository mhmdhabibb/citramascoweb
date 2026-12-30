package dto

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"
)

type CustomDate time.Time

var customDateLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"02-01-2006T15:04:05",
	"02-01-2006T15:04",
	"02-01-2006 15:04:05",
	"02-01-2006 15:04",
	"01/02/2006 15:04:05",
	"01/02/2006 15:04",
	"2006/01/02 15:04:05",
	"2006/01/02 15:04",
	"02-01-2006",
	"2006-01-02",
	"01/02/2006",
	"2006/01/02",
	"2-1-2006",
	"02/01/2006",
	"2006-1-2",
}

// UnmarshalJSON parses JSON strings to CustomDate
func (cd *CustomDate) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(strings.Trim(string(b), "\""))
	parsed, err := ParseCustomDate(s)
	if err != nil {
		return err
	}
	if parsed != nil {
		*cd = *parsed
	}
	return nil
}

// MarshalJSON marshals CustomDate to JSON string
func (cd CustomDate) MarshalJSON() ([]byte, error) {
	t := time.Time(cd)
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte(fmt.Sprintf("\"%s\"", t.Format("02-01-2006"))), nil
}

// UnmarshalText implements encoding.TextUnmarshaler for form binding
func (cd *CustomDate) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	parsed, err := ParseCustomDate(s)
	if err != nil {
		return err
	}
	if parsed != nil {
		*cd = *parsed
	}
	return nil
}

// Scan implements sql.Scanner to read from database
func (cd *CustomDate) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	t, ok := value.(time.Time)
	if !ok {
		return errors.New("failed to scan CustomDate")
	}
	*cd = CustomDate(t)
	return nil
}

// Value implements driver.Valuer to write to database
func (cd CustomDate) Value() (driver.Value, error) {
	t := time.Time(cd)
	if t.IsZero() {
		return nil, nil
	}
	return t, nil
}

// ParseCustomDate parses a string representation (date or datetime, including HTML datetime-local)
// into a CustomDate pointer.
func ParseCustomDate(s string) (*CustomDate, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || strings.EqualFold(trimmed, "null") {
		return nil, nil
	}
	var lastErr error
	for _, layout := range customDateLayouts {
		t, err := time.Parse(layout, trimmed)
		if err == nil {
			cd := CustomDate(t)
			return &cd, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

type CreateOfferRequest struct {
	Title       string  `json:"title" form:"title" binding:"required"`
	SubTitle    *string `json:"sub_title" form:"sub_title"`
	Image       *string `json:"image" form:"-"`
	Price       *int    `json:"price" form:"price"`
	Discount    *int    `json:"discount" form:"discount"`
	Code        string  `json:"code" form:"code"`
	ValidStart  string  `json:"valid_start" form:"valid_start"`
	ValidEnd    string  `json:"valid_end" form:"valid_end"`
	StartTime   string  `json:"start_time" form:"start_time"`
	EndTime     string  `json:"end_time" form:"end_time"`
	MaxQuota    *int    `json:"max_quota" form:"max_quota"`
	Description *string `json:"description" form:"description"`
	Status      *string `json:"status" form:"status"`
}

type UpdateOfferRequest struct {
	Title    string  `json:"title" form:"title"`
	SubTitle *string `json:"sub_title" form:"sub_title"`
	Image    *string `json:"image" form:"-"`
	Code     string  `json:"code" form:"code"`

	Price       *int    `json:"price" form:"price"`
	Discount    *int    `json:"discount" form:"discount"`
	ValidStart  string  `json:"valid_start" form:"valid_start"`
	ValidEnd    string  `json:"valid_end" form:"valid_end"`
	StartTime   string  `json:"start_time" form:"start_time"`
	EndTime     string  `json:"end_time" form:"end_time"`
	MaxQuota    *int    `json:"max_quota" form:"max_quota"`
	Description *string `json:"description" form:"description"`
	Status      *string `json:"status" form:"status"`
}

type CreateOfferUsageRequest struct {
	ReservationId   string  `json:"reservation_id" binding:"required"`
	GuestId         *string `json:"guest_id"`
	OfferId         string  `json:"offer_id" binding:"required"`
	DiscountApplied float64 `json:"discount_applied" binding:"required"`
}
