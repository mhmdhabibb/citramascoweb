package purchase_request

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/inventories/product"
	"citramascoweb-backend/internal/modules/inventories/warehouse"
	"time"

	"gorm.io/gorm"
)

// PurchaseRequest (PR) represents an internal request to purchase goods for rooms/warehouses.
type PurchaseRequest struct {
	Id                string                    `gorm:"type:varchar(191);primaryKey" json:"id"`
	PrNo              string                    `gorm:"type:varchar(60);uniqueIndex;not null" json:"pr_no"`
	WarehouseId       *string                   `gorm:"type:varchar(191);index" json:"warehouse_id,omitempty"`
	Warehouse         *warehouse.Warehouse      `gorm:"foreignKey:WarehouseId;references:Id" json:"warehouse,omitempty"`
	RequestDate       string                    `gorm:"type:varchar(10);index;not null" json:"request_date"` // YYYY-MM-DD
	NeededDate        string                    `gorm:"type:varchar(10)" json:"needed_date,omitempty"`       // YYYY-MM-DD
	Status            string                    `gorm:"type:varchar(30);index;not null;default:'draft'" json:"status"`
	Notes             string                    `gorm:"type:text" json:"notes"`
	ApprovalRequestId *string                   `gorm:"type:varchar(191);index" json:"approval_request_id,omitempty"`
	ApprovalRequest   *approval.ApprovalRequest `gorm:"foreignKey:ApprovalRequestId;references:Id" json:"approval_request,omitempty"`
	RequestedById     *string                   `gorm:"type:varchar(191);index" json:"requested_by_id,omitempty"`
	RequestedByName   string                    `gorm:"type:varchar(150)" json:"requested_by_name"`
	RequestedByRole   string                    `gorm:"type:varchar(80)" json:"requested_by_role,omitempty"`
	SubmittedAt       *time.Time                `json:"submitted_at,omitempty"`
	ApprovedAt        *time.Time                `json:"approved_at,omitempty"`
	RejectedAt        *time.Time                `json:"rejected_at,omitempty"`
	Items             []PurchaseRequestItem     `gorm:"foreignKey:PurchaseRequestId;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
	DeletedAt         gorm.DeletedAt            `gorm:"index" json:"-"`
}

func (PurchaseRequest) TableName() string {
	return "purchase_requests"
}

// PurchaseRequestItem stores one requested product line inside a PurchaseRequest.
type PurchaseRequestItem struct {
	Id                string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	PurchaseRequestId string           `gorm:"type:varchar(191);index;not null" json:"purchase_request_id"`
	ProductId         string           `gorm:"type:varchar(191);index;not null" json:"product_id"`
	Product           *product.Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
	Quantity          int              `gorm:"not null" json:"quantity"`
	Unit              string           `gorm:"type:varchar(40)" json:"unit"`
	Notes             string           `gorm:"type:text" json:"notes"`
	CreatedAt         time.Time        `json:"created_at"`
}

func (PurchaseRequestItem) TableName() string {
	return "purchase_request_items"
}
