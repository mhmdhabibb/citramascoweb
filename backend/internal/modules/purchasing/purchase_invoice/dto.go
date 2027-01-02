package purchase_invoice

type ItemInput struct {
	ProductId string  `json:"product_id" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required"`
	Unit      string  `json:"unit"`
	UnitPrice float64 `json:"unit_price"`
	Notes     string  `json:"notes"`
}

type CreateRequest struct {
	PurchaseOrderId   *string     `json:"purchase_order_id"` // optional; if set, PO must be approved by last approver
	WarehouseId       *string     `json:"warehouse_id"`
	SupplierName      string      `json:"supplier_name" binding:"required"`
	SupplierContact   string      `json:"supplier_contact"`
	SupplierInvoiceNo string      `json:"supplier_invoice_no"`
	Currency          string      `json:"currency"`     // default "IDR"
	InvoiceDate       string      `json:"invoice_date"` // YYYY-MM-DD (defaults to today WIB)
	DueDate           string      `json:"due_date"`
	Notes             string      `json:"notes"`
	AutoSubmit        bool        `json:"auto_submit"` // when true, submits straight into purchasing/pi approval workflow
	Items             []ItemInput `json:"items" binding:"required"`
}

type UpdateRequest struct {
	PurchaseOrderId   *string     `json:"purchase_order_id"`
	WarehouseId       *string     `json:"warehouse_id"`
	SupplierName      *string     `json:"supplier_name"`
	SupplierContact   *string     `json:"supplier_contact"`
	SupplierInvoiceNo *string     `json:"supplier_invoice_no"`
	Currency          *string     `json:"currency"`
	InvoiceDate       *string     `json:"invoice_date"`
	DueDate           *string     `json:"due_date"`
	Notes             *string     `json:"notes"`
	Items             []ItemInput `json:"items"` // when non-nil, replaces all line items
}

type Filter struct {
	PurchaseOrderId string
	WarehouseId     string
	Status          string
	Currency        string
	Search          string
}
