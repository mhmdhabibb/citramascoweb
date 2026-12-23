package types

import (
	"citramascoweb-backend/internal/dto"

	"github.com/gin-gonic/gin"
)

type typeHandler struct {
	typeService *typeService
}

// NewTypeHandler creates a typeHandler backed by typeService.
func NewTypeHandler(typeService *typeService) *typeHandler {
	return &typeHandler{
		typeService: typeService,
	}
}

// GetAll handles GET requests to retrieve all room types.
// Returns HTTP 200 with the list or HTTP 400 on service error.
func (h *typeHandler) GetAll(c *gin.Context) {

	types, err := h.typeService.GetAll()

	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Error getting types data!"})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Types data retrieved successfully!", "data": types})

}

// GetById handles GET requests to fetch a room type by its ":id" path parameter.
// Returns HTTP 200 with the room type or HTTP 404 if not found.
func (h *typeHandler) GetById(c *gin.Context) {

	id := c.Param("id")

	types, err := h.typeService.GetById(id)
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": "Types not found!"})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Detail of Types by Id ", "data": types})
}

// Store handles POST requests to create a room type from JSON dto.CreateTypesRequest.
// Returns HTTP 200 on success or HTTP 400 on binding or service error.
func (h *typeHandler) Store(c *gin.Context) {

	var req dto.CreateTypesRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Bad Request"})
		return
	}

	err = h.typeService.Create(&req)

	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Error when creating types data!"})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Types data created successfully!"})

}

// Update handles PUT/PATCH requests to update the room type identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on binding or service error.
func (h *typeHandler) Update(c *gin.Context) {

	id := c.Param("id")

	var req dto.UpdateTypesRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Bad Request"})
		return
	}

	err = h.typeService.Update(id, &req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Error when updating types data!"})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Types data updated successfully!"})

}

// Delete handles DELETE requests to remove the room type identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on service error.
func (h *typeHandler) Delete(c *gin.Context) {

	id := c.Param("id")

	err := h.typeService.Delete(id)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Error when deleting types data!"})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Types data deleted successfully!"})

}

// Search handles GET requests to search room types using the "query" parameter.
// Returns HTTP 200 with matching types or HTTP 400 on service error.
func (h *typeHandler) Search(c *gin.Context) {

	query := c.Query("query")

	types, err := h.typeService.Search(query)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Error when searching types data!"})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Types data searched successfully!", "data": types})

}

// ---------------------------------------------------------------------------
// BedType Handlers
// ---------------------------------------------------------------------------

// GetAllBedTypes handles GET requests to retrieve all bed types.
// Returns HTTP 200 with the list or HTTP 400 on service error.
func (h *typeHandler) GetAllBedTypes(c *gin.Context) {
	bedTypes, err := h.typeService.GetAllBedTypes()
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Gagal mengambil data tipe tempat tidur"})
		return
	}
	c.JSON(200, gin.H{"success": true, "data": bedTypes})
}

// GetBedTypeById handles GET requests to fetch a bed type by its ":id" path parameter.
// Returns HTTP 200 with the bed type or HTTP 404 if not found.
func (h *typeHandler) GetBedTypeById(c *gin.Context) {
	id := c.Param("id")
	bt, err := h.typeService.GetBedTypeById(id)
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": "Bed type not found"})
		return
	}
	c.JSON(200, gin.H{"success": true, "data": bt})
}

// CreateBedType handles POST requests to create a bed type from JSON dto.CreateBedTypeRequest.
// Returns HTTP 201 on success or HTTP 400 on binding or service error.
func (h *typeHandler) CreateBedType(c *gin.Context) {
	var req dto.CreateBedTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.typeService.CreateBedType(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(201, gin.H{"success": true, "message": "Bed type created successfully"})
}

// UpdateBedType handles PUT/PATCH requests to update the bed type identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on binding or service error.
func (h *typeHandler) UpdateBedType(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateBedTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.typeService.UpdateBedType(id, &req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Bed type updated successfully"})
}

// DeleteBedType handles DELETE requests to remove the bed type identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on service error.
func (h *typeHandler) DeleteBedType(c *gin.Context) {
	id := c.Param("id")
	if err := h.typeService.DeleteBedType(id); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Bed type deleted successfully"})
}
