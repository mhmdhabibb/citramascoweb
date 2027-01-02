package purchase_request

type ItemInput struct {
	ProductId string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required"`
	Unit      string `json:"unit"`
	Notes     string `json:"notes"`
}

type CreateRequest struct {
	WarehouseId *string     `json:"warehouse_id"`
	RequestDate string      `json:"request_date"` // YYYY-MM-DD (defaults to today WIB)
	NeededDate  string      `json:"needed_date"`  // YYYY-MM-DD (optional)
	Notes       string      `json:"notes"`
	AutoSubmit  bool        `json:"auto_submit"` // when true, submits straight into purchasing/pr approval workflow
	Items       []ItemInput `json:"items" binding:"required"`
}

type UpdateRequest struct {
	WarehouseId *string     `json:"warehouse_id"`
	RequestDate *string     `json:"request_date"`
	NeededDate  *string     `json:"needed_date"`
	Notes       *string     `json:"notes"`
	Items       []ItemInput `json:"items"` // when non-nil, replaces all line items
}

type Filter struct {
	WarehouseId string
	Status      string
	Search      string
}
