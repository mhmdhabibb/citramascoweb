package dto

type CreateCategoryRequest struct {
	Name string `json:"name" form:"name" binding:"required"`
	Size int    `json:"size" form:"size"`
}

type UpdateCategoryRequest struct {
	Name string `json:"name" form:"name"`
	Size int    `json:"size" form:"size"`
}
