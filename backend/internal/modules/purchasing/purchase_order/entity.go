package purchase_order

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/inventories/product"
	"citramascoweb-backend/internal/modules/inventories/warehouse"
	"citramascoweb-backend/internal/modules/purchasing/purchase_request"
	"time"

	"gorm.io/gorm"
)

// PurchaseOrder (PO) represents an order to a supplier with pricing/currency.
type PurchaseOrder struct {
	Id                string                            `gorm:"type:varchar(191);primaryKey" json:"id"`
	PoNo              string                            `gorm:"type:varchar(60);uniqueIndex;not null" json:"po_no"`
	PurchaseRequestId *string                           `gorm:"type:varchar(191);index" json:"purchase_request_id,omitempty"`
	PurchaseRequest   *purchase_request.PurchaseRequest `gorm:"foreignKey:PurchaseRequestId;references:Id" json:"purchase_request,omitempty"`
	WarehouseId       *string                           `gorm:"type:varchar(191);index" json:"warehouse_id,omitempty"`
	Warehouse         *warehouse.Warehouse              `gorm:"foreignKey:WarehouseId;references:Id" json:"warehouse,omitempty"`
	SupplierName      string                            `gorm:"type:varchar(191);not null" json:"supplier_name"`
	SupplierContact   string                            `gorm:"type:varchar(191)" json:"supplier_contact"`
	Currency          string                            `gorm:"type:varchar(10);default:'IDR';index;not null" json:"currency"`
	TotalAmount       float64                           `gorm:"type:numeric(15,2);default:0;not null" json:"total_amount"`
	OrderDate         string                            `gorm:"type:varchar(10);index;not null" json:"order_date"` // YYYY-MM-DD
	ExpectedDate      string                            `gorm:"type:varchar(10)" json:"expected_date,omitempty"`   // YYYY-MM-DD
	Status            string                            `gorm:"type:varchar(30);index;not null;default:'draft'" json:"status"`
	Notes             string                            `gorm:"type:text" json:"notes"`
	ApprovalRequestId *string                           `gorm:"type:varchar(191);index" json:"approval_request_id,omitempty"`
	ApprovalRequest   *approval.ApprovalRequest         `gorm:"foreignKey:ApprovalRequestId;references:Id" json:"approval_request,omitempty"`
	CreatedById       *string                           `gorm:"type:varchar(191);index" json:"created_by_id,omitempty"`
	CreatedByName     string                            `gorm:"type:varchar(150)" json:"created_by_name"`
	CreatedByRole     string                            `gorm:"type:varchar(80)" json:"created_by_role,omitempty"`
	SubmittedAt       *time.Time                        `json:"submitted_at,omitempty"`
	ApprovedAt        *time.Time                        `json:"approved_at,omitempty"`
	RejectedAt        *time.Time                        `json:"rejected_at,omitempty"`
	Items             []PurchaseOrderItem               `gorm:"foreignKey:PurchaseOrderId;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt         time.Time                         `json:"created_at"`
	UpdatedAt         time.Time                         `json:"updated_at"`
	DeletedAt         gorm.DeletedAt                    `gorm:"index" json:"-"`
}

func (PurchaseOrder) TableName() string {
	return "purchase_orders"
}

// PurchaseOrderItem stores one ordered product line inside a PurchaseOrder.
type PurchaseOrderItem struct {
	Id              string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	PurchaseOrderId string           `gorm:"type:varchar(191);index;not null" json:"purchase_order_id"`
	ProductId       string           `gorm:"type:varchar(191);index;not null" json:"product_id"`
	Product         *product.Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
	Quantity        int              `gorm:"not null" json:"quantity"`
	Unit            string           `gorm:"type:varchar(40)" json:"unit"`
	UnitPrice       float64          `gorm:"type:numeric(15,2);default:0;not null" json:"unit_price"`
	Subtotal        float64          `gorm:"type:numeric(15,2);default:0;not null" json:"subtotal"`
	Notes           string           `gorm:"type:text" json:"notes"`
	CreatedAt       time.Time        `json:"created_at"`
}

func (PurchaseOrderItem) TableName() string {
	return "purchase_order_items"
}
