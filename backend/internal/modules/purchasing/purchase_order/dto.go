package purchase_order

type ItemInput struct {
	ProductId string  `json:"product_id" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required"`
	Unit      string  `json:"unit"`
	UnitPrice float64 `json:"unit_price"`
	Notes     string  `json:"notes"`
}

type CreateRequest struct {
	PurchaseRequestId *string     `json:"purchase_request_id"` // optional; if set, PR must be approved by last approver
	WarehouseId       *string     `json:"warehouse_id"`
	SupplierName      string      `json:"supplier_name" binding:"required"`
	SupplierContact   string      `json:"supplier_contact"`
	Currency          string      `json:"currency"`   // default "IDR"
	OrderDate         string      `json:"order_date"` // YYYY-MM-DD (defaults to today WIB)
	ExpectedDate      string      `json:"expected_date"`
	Notes             string      `json:"notes"`
	AutoSubmit        bool        `json:"auto_submit"` // when true, submits straight into purchasing/po approval workflow
	Items             []ItemInput `json:"items" binding:"required"`
}

type UpdateRequest struct {
	PurchaseRequestId *string     `json:"purchase_request_id"`
	WarehouseId       *string     `json:"warehouse_id"`
	SupplierName      *string     `json:"supplier_name"`
	SupplierContact   *string     `json:"supplier_contact"`
	Currency          *string     `json:"currency"`
	OrderDate         *string     `json:"order_date"`
	ExpectedDate      *string     `json:"expected_date"`
	Notes             *string     `json:"notes"`
	Items             []ItemInput `json:"items"` // when non-nil, replaces all line items
}

type Filter struct {
	PurchaseRequestId string
	WarehouseId       string
	Status            string
	Currency          string
	Search            string
}
