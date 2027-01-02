package purchase_invoice

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/inventories/product"
	"citramascoweb-backend/internal/modules/inventories/warehouse"
	"citramascoweb-backend/internal/modules/purchasing/purchase_order"
	"time"

	"gorm.io/gorm"
)

// PurchaseInvoice (PI) represents a supplier invoice linked optionally to an approved PO.
// It can only be printed after the final approver in its approval workflow approves it.
type PurchaseInvoice struct {
	Id                string                        `gorm:"type:varchar(191);primaryKey" json:"id"`
	PiNo              string                        `gorm:"type:varchar(60);uniqueIndex;not null" json:"pi_no"`
	PurchaseOrderId   *string                       `gorm:"type:varchar(191);index" json:"purchase_order_id,omitempty"`
	PurchaseOrder     *purchase_order.PurchaseOrder `gorm:"foreignKey:PurchaseOrderId;references:Id" json:"purchase_order,omitempty"`
	WarehouseId       *string                       `gorm:"type:varchar(191);index" json:"warehouse_id,omitempty"`
	Warehouse         *warehouse.Warehouse          `gorm:"foreignKey:WarehouseId;references:Id" json:"warehouse,omitempty"`
	SupplierName      string                        `gorm:"type:varchar(191);not null" json:"supplier_name"`
	SupplierContact   string                        `gorm:"type:varchar(191)" json:"supplier_contact"`
	SupplierInvoiceNo string                        `gorm:"type:varchar(100)" json:"supplier_invoice_no"`
	Currency          string                        `gorm:"type:varchar(10);default:'IDR';index;not null" json:"currency"`
	TotalAmount       float64                       `gorm:"type:numeric(15,2);default:0;not null" json:"total_amount"`
	InvoiceDate       string                        `gorm:"type:varchar(10);index;not null" json:"invoice_date"` // YYYY-MM-DD
	DueDate           string                        `gorm:"type:varchar(10)" json:"due_date,omitempty"`          // YYYY-MM-DD
	Status            string                        `gorm:"type:varchar(30);index;not null;default:'draft'" json:"status"`
	Notes             string                        `gorm:"type:text" json:"notes"`
	ApprovalRequestId *string                       `gorm:"type:varchar(191);index" json:"approval_request_id,omitempty"`
	ApprovalRequest   *approval.ApprovalRequest     `gorm:"foreignKey:ApprovalRequestId;references:Id" json:"approval_request,omitempty"`
	CreatedById       *string                       `gorm:"type:varchar(191);index" json:"created_by_id,omitempty"`
	CreatedByName     string                        `gorm:"type:varchar(150)" json:"created_by_name"`
	CreatedByRole     string                        `gorm:"type:varchar(80)" json:"created_by_role,omitempty"`
	SubmittedAt       *time.Time                    `json:"submitted_at,omitempty"`
	ApprovedAt        *time.Time                    `json:"approved_at,omitempty"`
	RejectedAt        *time.Time                    `json:"rejected_at,omitempty"`
	PrintedAt         *time.Time                    `json:"printed_at,omitempty"`
	PrintCount        int                           `gorm:"default:0;not null" json:"print_count"`
	Items             []PurchaseInvoiceItem         `gorm:"foreignKey:PurchaseInvoiceId;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt         time.Time                     `json:"created_at"`
	UpdatedAt         time.Time                     `json:"updated_at"`
	DeletedAt         gorm.DeletedAt                `gorm:"index" json:"-"`
}

func (PurchaseInvoice) TableName() string {
	return "purchase_invoices"
}

// PurchaseInvoiceItem stores one invoiced product line inside a PurchaseInvoice.
type PurchaseInvoiceItem struct {
	Id                string           `gorm:"type:varchar(191);primaryKey" json:"id"`
	PurchaseInvoiceId string           `gorm:"type:varchar(191);index;not null" json:"purchase_invoice_id"`
	ProductId         string           `gorm:"type:varchar(191);index;not null" json:"product_id"`
	Product           *product.Product `gorm:"foreignKey:ProductId;references:Id" json:"product,omitempty"`
	Quantity          int              `gorm:"not null" json:"quantity"`
	Unit              string           `gorm:"type:varchar(40)" json:"unit"`
	UnitPrice         float64          `gorm:"type:numeric(15,2);default:0;not null" json:"unit_price"`
	Subtotal          float64          `gorm:"type:numeric(15,2);default:0;not null" json:"subtotal"`
	Notes             string           `gorm:"type:text" json:"notes"`
	CreatedAt         time.Time        `json:"created_at"`
}

func (PurchaseInvoiceItem) TableName() string {
	return "purchase_invoice_items"
}
