package warehouse

// --- Warehouse DTOs ---

type CreateWarehouseRequest struct {
	Code        string `json:"code"` // optional; auto-generated GD-001 if omitted
	Name        string `json:"name" binding:"required"`
	Location    string `json:"location"`
	Description string `json:"description"`
	IsDefault   bool   `json:"is_default"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateWarehouseRequest struct {
	Code        *string `json:"code"`
	Name        *string `json:"name"`
	Location    *string `json:"location"`
	Description *string `json:"description"`
	IsDefault   *bool   `json:"is_default"`
	IsActive    *bool   `json:"is_active"`
}

type WarehouseFilter struct {
	Search     string
	ActiveOnly bool
}

// --- Warehouse Stock DTOs ---

type AdjustStockRequest struct {
	ProductId   string `json:"product_id" binding:"required"`
	Type        string `json:"type" binding:"required"` // in | out | set
	Quantity    int    `json:"quantity"`
	MinStock    *int   `json:"min_stock"`
	BackupStock *int   `json:"backup_stock"`
}

// --- Warehouse Transfer DTOs ---

type TransferItemInput struct {
	ProductId string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required"`
	Notes     string `json:"notes"`
}

type CreateTransferRequest struct {
	FromWarehouseId string              `json:"from_warehouse_id" binding:"required"`
	ToWarehouseId   string              `json:"to_warehouse_id" binding:"required"`
	TransferDate    string              `json:"transfer_date"` // YYYY-MM-DD (defaults to today WIB)
	Notes           string              `json:"notes"`
	Status          string              `json:"status"`        // draft (default) | pending
	AutoComplete    bool                `json:"auto_complete"` // when true, immediately executes stock transfer
	Items           []TransferItemInput `json:"items" binding:"required"`
}

type UpdateTransferRequest struct {
	FromWarehouseId *string             `json:"from_warehouse_id"`
	ToWarehouseId   *string             `json:"to_warehouse_id"`
	TransferDate    *string             `json:"transfer_date"`
	Notes           *string             `json:"notes"`
	Status          *string             `json:"status"` // draft | pending
	Items           []TransferItemInput `json:"items"`  // when non-nil, replaces all line items
}

type TransferFilter struct {
	FromWarehouseId string
	ToWarehouseId   string
	Status          string
	Search          string
}

type MovementFilter struct {
	WarehouseId  string
	ProductId    string
	TransferId   string
	MovementType string
	MovedById    string
	Search       string
	Limit        int
}

type ActorInfo struct {
	UserId string
	Name   string
	Role   string
}
