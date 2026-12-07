package payment_method

import (
	"time"

	"gorm.io/gorm"
)

type PaymentMethod struct {
	Id             string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code           string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name           string         `gorm:"type:varchar(100);not null" json:"name"`
	Category       string         `gorm:"type:varchar(50);default:'cash'" json:"category"` // cash, bank_transfer, card, ewallet, ota
	SurchargeType  string         `gorm:"type:varchar(20);default:'none'" json:"surcharge_type"` // none, percentage, fixed
	SurchargeValue float64        `gorm:"type:decimal(12,2);default:0" json:"surcharge_value"`
	AccountCode    string         `gorm:"type:varchar(50);default:'1-100'" json:"account_code"`
	Description    string         `gorm:"type:text" json:"description"`
	Icon           string         `gorm:"type:varchar(100)" json:"icon"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	RequiresRef    bool           `gorm:"default:false" json:"requires_ref"`
	SortOrder      int            `gorm:"default:0" json:"sort_order"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (PaymentMethod) TableName() string {
	return "payment_methods"
}
