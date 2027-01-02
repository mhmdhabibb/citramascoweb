package currency

import (
	"time"

	"gorm.io/gorm"
)

const (
	DefaultBaseCurrency = "IDR"
	RateSourceManual    = "manual"
	RateSourceBase      = "base"
)

// Currency stores master currency definitions and their exchange rate relative to the base currency
// (e.g., for base IDR: IDR = 1, USD ≈ 16200, SGD ≈ 12000).
type Currency struct {
	Id            string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code          string         `gorm:"type:varchar(10);uniqueIndex;not null" json:"code"`
	Name          string         `gorm:"type:varchar(100);not null" json:"name"`
	Symbol        string         `gorm:"type:varchar(15)" json:"symbol"`
	ExchangeRate  float64        `gorm:"type:numeric(18,6);not null;default:1" json:"exchange_rate"`
	IsBase        bool           `gorm:"default:false;index" json:"is_base"`
	IsActive      bool           `gorm:"default:true;index" json:"is_active"`
	RateSource    string         `gorm:"type:varchar(60);default:'manual'" json:"rate_source"`
	RateUpdatedAt *time.Time     `json:"rate_updated_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Currency) TableName() string {
	return "currencies"
}
