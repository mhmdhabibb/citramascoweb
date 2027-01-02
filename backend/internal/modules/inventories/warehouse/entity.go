package warehouse

import (
	"citramascoweb-backend/internal/modules/inventories/product"
	"time"

	"gorm.io/gorm"
)

const (
	TransferStatusDraft     = "draft"
	TransferStatusPending   = "pending"
	TransferStatusCompleted = "completed"
	TransferStatusCancelled = "cancelled"

	StockAdjustIn  = "in"
	StockAdjustOut = "out"
	StockAdjustSet = "set"

	MovementTransferOut = "transfer_out"
	MovementTransferIn  = "transfer_in"
	MovementStockIn     = "stock_in"
	MovementStockOut    = "stock_out"
	MovementStockSet    = "stock_set"
)

// Warehouse stores master gudang (storage locations).
type Warehouse struct {
	Id          string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code        string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name        string         `gorm:"type:varchar(150);not null" json:"name"`
	Location    string         `gorm:"type:varchar(255)" json:"location"`
	Description string         `gorm:"type:text" json:"description"`
	PicUserId   *string        `gorm:"type:varchar(191);index" json:"pic_user_id,omitempty"`
	PicName     string         `gorm:"type:varchar(150)" json:"pic_name"`
	IsDefault   bool           `gorm:"default:false" json:"is_default"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	ItemCount   int64          `gorm:"-" json:"item_count"`
	TotalQty    int64          `gorm:"-" json:"total_qty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Warehouse) TableName() string {
	return "warehouses"
}

// WarehouseStock stores the product quantity held inside a specific warehouse.
type WarehouseStock struct {
	Id          string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	WarehouseId string           `gorm:"type:varchar(191);uniqueIndex:idx_wh_stock_product;index;not null" json:"warehouse_id"`
	Warehouse   *Warehouse       `gorm:"foreignKey:WarehouseId;references:Id" json:"warehouse,omitempty"`
	ProductId   string           `gorm:"type:varchar(191);uniqueIndex:idx_wh_stock_product;index;not null" json:"product_id"`
	Product     *product.Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
	Quantity    int              `gorm:"default:0;not null" json:"quantity"`
	MinStock    int              `gorm:"default:0" json:"min_stock"`
	BackupStock int              `gorm:"default:0" json:"backup_stock"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

func (WarehouseStock) TableName() string {
	return "warehouse_stocks"
}

// WarehouseTransfer stores a stock transfer header between two warehouses.
type WarehouseTransfer struct {
	Id              string                  `gorm:"type:varchar(191);primaryKey" json:"id"`
	TransferNo      string                  `gorm:"type:varchar(60);uniqueIndex;not null" json:"transfer_no"`
	FromWarehouseId string                  `gorm:"type:varchar(191);index;not null" json:"from_warehouse_id"`
	FromWarehouse   *Warehouse              `gorm:"foreignKey:FromWarehouseId;references:Id" json:"from_warehouse,omitempty"`
	ToWarehouseId   string                  `gorm:"type:varchar(191);index;not null" json:"to_warehouse_id"`
	ToWarehouse     *Warehouse              `gorm:"foreignKey:ToWarehouseId;references:Id" json:"to_warehouse,omitempty"`
	TransferDate    string                  `gorm:"type:varchar(10);index;not null" json:"transfer_date"` // YYYY-MM-DD
	Status          string                  `gorm:"type:varchar(30);index;not null;default:'draft'" json:"status"`
	Notes           string                  `gorm:"type:text" json:"notes"`
	RequestedById   *string                 `gorm:"type:varchar(191)" json:"requested_by_id,omitempty"`
	RequestedByName string                  `gorm:"type:varchar(150)" json:"requested_by_name"`
	RequestedByRole string                  `gorm:"type:varchar(80)" json:"requested_by_role,omitempty"`
	CompletedById   *string                 `gorm:"type:varchar(191)" json:"completed_by_id,omitempty"`
	CompletedByName string                  `gorm:"type:varchar(150)" json:"completed_by_name,omitempty"`
	CompletedByRole string                  `gorm:"type:varchar(80)" json:"completed_by_role,omitempty"`
	CompletedAt     *time.Time              `json:"completed_at,omitempty"`
	Items           []WarehouseTransferItem `gorm:"foreignKey:TransferId;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	DeletedAt       gorm.DeletedAt          `gorm:"index" json:"-"`
}

func (WarehouseTransfer) TableName() string {
	return "warehouse_transfers"
}

// WarehouseTransferItem stores one product line inside a WarehouseTransfer.
type WarehouseTransferItem struct {
	Id         string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	TransferId string           `gorm:"type:varchar(191);index;not null" json:"transfer_id"`
	ProductId  string           `gorm:"type:varchar(191);index;not null" json:"product_id"`
	Product    *product.Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
	Quantity   int              `gorm:"not null" json:"quantity"`
	Notes      string           `gorm:"type:text" json:"notes"`
	CreatedAt  time.Time        `json:"created_at"`
}

func (WarehouseTransferItem) TableName() string {
	return "warehouse_transfer_items"
}

// WarehouseStockMovement is an immutable audit log recording every stock change and
// inter-warehouse transfer along with the exact user who performed the move.
type WarehouseStockMovement struct {
	Id                      string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	WarehouseId             string           `gorm:"type:varchar(191);index;not null" json:"warehouse_id"`
	Warehouse               *Warehouse       `gorm:"foreignKey:WarehouseId;references:Id" json:"warehouse,omitempty"`
	CounterpartyWarehouseId *string          `gorm:"type:varchar(191);index" json:"counterparty_warehouse_id,omitempty"`
	CounterpartyWarehouse   *Warehouse       `gorm:"foreignKey:CounterpartyWarehouseId;references:Id" json:"counterparty_warehouse,omitempty"`
	ProductId               string           `gorm:"type:varchar(191);index;not null" json:"product_id"`
	Product                 *product.Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
	TransferId              *string          `gorm:"type:varchar(191);index" json:"transfer_id,omitempty"`
	ReferenceNo             string           `gorm:"type:varchar(60);index" json:"reference_no"`
	MovementType            string           `gorm:"type:varchar(30);index;not null" json:"movement_type"` // transfer_out | transfer_in | stock_in | stock_out | stock_set
	Quantity                int              `gorm:"not null" json:"quantity"`
	QuantityBefore          int              `gorm:"not null" json:"quantity_before"`
	QuantityAfter           int              `gorm:"not null" json:"quantity_after"`
	Notes                   string           `gorm:"type:text" json:"notes"`
	MovedById               *string          `gorm:"type:varchar(191);index" json:"moved_by_id,omitempty"`
	MovedByName             string           `gorm:"type:varchar(150);not null" json:"moved_by_name"`
	MovedByRole             string           `gorm:"type:varchar(80)" json:"moved_by_role,omitempty"`
	CreatedAt               time.Time        `gorm:"index" json:"created_at"`
}

func (WarehouseStockMovement) TableName() string {
	return "warehouse_stock_movements"
}
