package product

import (
	"time"

	"gorm.io/gorm"
)

// ProductCategory stores master product categories with a short Initial code
// (e.g. "LN" for Linen, "GS" for Guest Supplies, "MB" for Mini Bar) so category
// selection stays compact in the product modal.
type ProductCategory struct {
	Id           string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Name         string         `gorm:"type:varchar(150);not null" json:"name"`
	Initial      string         `gorm:"type:varchar(20);uniqueIndex;not null" json:"initial"`
	Slug         string         `gorm:"type:varchar(191);uniqueIndex;not null" json:"slug"`
	Description  string         `gorm:"type:text" json:"description"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	ProductCount int64          `gorm:"-" json:"product_count"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ProductCategory) TableName() string {
	return "product_categories"
}

// ProductUnit stores master units of measure (satuan produk), e.g. PCS, SET, BOX, BTL, KG, LTR.
type ProductUnit struct {
	Id           string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Name         string         `gorm:"type:varchar(100);not null" json:"name"`
	Code         string         `gorm:"type:varchar(20);uniqueIndex;not null" json:"code"`
	Description  string         `gorm:"type:text" json:"description"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	ProductCount int64          `gorm:"-" json:"product_count"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ProductUnit) TableName() string {
	return "product_units"
}

// Product stores master product records linked to a ProductCategory and optional ProductUnit.
type Product struct {
	Id          string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code        string           `gorm:"type:varchar(60);uniqueIndex;not null" json:"code"`
	Name        string           `gorm:"type:varchar(191);not null" json:"name"`
	CategoryId  string           `gorm:"type:varchar(191);index;not null" json:"category_id"`
	Category    *ProductCategory `gorm:"foreignKey:CategoryId;references:Id" json:"category,omitempty"`
	UnitId      *string          `gorm:"type:varchar(191);index" json:"unit_id,omitempty"`
	UnitRef     *ProductUnit     `gorm:"foreignKey:UnitId;references:Id" json:"unit_ref,omitempty"`
	Unit        string           `gorm:"type:varchar(40);default:'pcs'" json:"unit"`
	Description string           `gorm:"type:text" json:"description"`
	Image       string           `gorm:"type:text" json:"image"`
	IsActive    bool             `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	DeletedAt   gorm.DeletedAt   `gorm:"index" json:"-"`
}

func (Product) TableName() string {
	return "products"
}
