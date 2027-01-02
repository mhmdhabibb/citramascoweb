package product

// --- Product Category DTOs ---

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Initial     string `json:"initial"` // optional; auto-generated from name if empty (max 20 chars, uppercased)
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name"`
	Initial     *string `json:"initial"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type CategoryFilter struct {
	Search     string
	ActiveOnly bool
}

// --- Product Unit (Satuan) DTOs ---

type CreateUnitRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code"` // optional; auto-generated from name if empty (e.g. PCS, BTL, BOX)
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateUnitRequest struct {
	Name        *string `json:"name"`
	Code        *string `json:"code"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type UnitFilter struct {
	Search     string
	ActiveOnly bool
}

// --- Product DTOs ---

type CreateProductRequest struct {
	Code        string  `json:"code" form:"code"` // optional; auto-generated as <INITIAL>-001 if empty
	Name        string  `json:"name" form:"name" binding:"required"`
	CategoryId  string  `json:"category_id" form:"category_id" binding:"required"`
	UnitId      *string `json:"unit_id" form:"unit_id"` // optional FK to product_units
	Unit        string  `json:"unit" form:"unit"`       // auto-filled from unit_id if set
	Description string  `json:"description" form:"description"`
	Image       string  `json:"image" form:"-"`
	IsActive    *bool   `json:"is_active" form:"is_active"`
}

type UpdateProductRequest struct {
	Code        *string  `json:"code" form:"code"`
	Name        *string  `json:"name" form:"name"`
	CategoryId  *string  `json:"category_id" form:"category_id"`
	UnitId      *string  `json:"unit_id" form:"unit_id"`
	Unit        *string  `json:"unit" form:"unit"`
	Description *string `json:"description" form:"description"`
	Image       *string  `json:"image" form:"-"`
	IsActive    *bool    `json:"is_active" form:"is_active"`
}

type ProductFilter struct {
	CategoryId      string
	CategoryInitial string
	Search          string
	ActiveOnly      bool
	Page            int
	Limit           int
}

type ProductListResponse struct {
	Items []Product `json:"items"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
}
