package category

import (
	"citramascoweb-backend/internal/dto"

	"github.com/gin-gonic/gin"
)

type categoryHandler struct {
	categoryService *categoryService
}

// NewCategoryHandler creates a categoryHandler backed by categoryService.
func NewCategoryHandler(categoryService *categoryService) *categoryHandler {
	return &categoryHandler{categoryService: categoryService}
}

// GetById handles GET requests to retrieve a category by its ":id" path parameter.
// Returns HTTP 400 if id is empty, HTTP 404 if not found, or HTTP 200 with the category.
func (h *categoryHandler) GetById(c *gin.Context) {

	id := c.Param("id")

	if id == "" {
		c.JSON(400, gin.H{
			"error": "ID is required",
		})
		return
	}

	category, err := h.categoryService.FindById(id)
	if err != nil {
		c.JSON(404, gin.H{
			"success": false,
			"message": "Category Not Found!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Detail of Category By Id", "data": category})

}

// GetBySlug handles GET requests to retrieve a category by its ":slug" path parameter.
// Returns HTTP 400 if slug is empty, HTTP 404 if not found, or HTTP 200 with the category.
func (h *categoryHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	if slug == "" {
		c.JSON(400, gin.H{
			"success": false,
			"message": "slug is required!",
		})
		return
	}

	category, err := h.categoryService.FindBySlug(slug)
	if err != nil {
		c.JSON(404, gin.H{
			"success": false,
			"message": "Category Not Found!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Detail of Category By Slug", "data": category})
}

// GetAll handles GET requests to list all room categories.
// Returns HTTP 200 with the category slice or HTTP 400 on error.
func (h *categoryHandler) GetAll(c *gin.Context) {
	categories, err := h.categoryService.FindAll()

	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Error when getting category data!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "List all category!",
		"data":    categories,
	})
}

// GetPopular handles GET /api/categories/popular returning categories sorted
// by reservation_count descending.
func (h *categoryHandler) GetPopular(c *gin.Context) {
	categories, err := h.categoryService.FindPopular()
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Error when getting popular category data!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Popular categories retrieved successfully!",
		"data":    categories,
	})
}

// Create handles POST requests to create a category from dto.CreateCategoryRequest.
// Returns HTTP 201 on success or HTTP 400 on validation/service error.
func (h *categoryHandler) Create(c *gin.Context) {

	var req dto.CreateCategoryRequest

	err := c.ShouldBind(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Validation failed!",
			"error":   err.Error(),
		})
		return
	}

	err = h.categoryService.Create(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Error when creating category!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{"success": true, "message": "Category created successfully!"})

}

// Update handles PUT/PATCH requests to update the category identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on missing ID, validation, or service error.
func (h *categoryHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{
			"success": false,
			"message": "ID is required!",
		})
		return
	}

	var req dto.UpdateCategoryRequest

	err := c.ShouldBind(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Validation failed!",
			"error":   err.Error(),
		})
		return
	}

	err = h.categoryService.Update(id, &req)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Error when updating category!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Category updated successfully!"})
}

// Delete handles DELETE requests to remove the category identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on missing ID or service error.
func (h *categoryHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{
			"success": false,
			"message": "ID is required!",
		})
		return
	}

	err := h.categoryService.Delete(id)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Error when deleting category!",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Category deleted successfully!"})

}
