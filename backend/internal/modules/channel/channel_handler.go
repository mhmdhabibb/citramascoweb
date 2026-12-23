package channel

import (
	"citramascoweb-backend/internal/dto"
	"strconv"

	"github.com/gin-gonic/gin"
)

type channelHandler struct {
	channelService *channelService
}

// NewChannelHandler creates a new channelHandler backed by the provided channelService.
func NewChannelHandler(channelService *channelService) *channelHandler {
	return &channelHandler{channelService: channelService}
}

// GetAll handles GET requests to retrieve all channels, returning 200 or 400 on error.
func (h *channelHandler) GetAll(c *gin.Context) {
	channels, err := h.channelService.FindAll()
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "List of Channel",
		"data":    channels,
	})
}

// Get handles paginated GET requests using query parameter "page" (minimum 1, limit 10),
// returning 200 with pagination metadata or 400 on error.
func (h *channelHandler) Get(c *gin.Context) {
	pageStr := c.Query("page")
	page, err := strconv.Atoi(pageStr)

	if page < 1 {
		page = 1
	}

	channels, total, err := h.channelService.Find(page)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "List of Channel",
		"data":    channels,
		"meta": gin.H{
			"page":  page,
			"total": total,
			"limit": 10,
		},
	})
}

// Store handles POST requests to create a new channel from a JSON CreateChannelRequest,
// rejecting duplicate names and returning 200 on success or 400 on error.
func (h *channelHandler) Store(c *gin.Context) {
	var req *dto.CreateChannelRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	channel, err := h.channelService.FindByName(req.Name)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if channel != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": "Channel name already exists",
		})
		return
	}

	if err := h.channelService.Create(req); err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Channel created successfully!",
	})
}

// Update handles PUT/PATCH requests to update the channel identified by path parameter "id"
// using a JSON UpdateChannelRequest, returning 200 on success or 400 on error.
func (h *channelHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req *dto.UpdateChannelRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err := h.channelService.Update(id, req); err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Channel updated successfully!",
	})
}

// Delete handles DELETE requests to delete the channel identified by path parameter "id",
// returning 200 on success or 400 on error.
func (h *channelHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.channelService.Delete(id); err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Channel deleted successfully!",
	})
}

// GetLastChannel handles GET requests to retrieve the most recently created channel,
// returning 200 with the channel or 400 on error.
func (h *channelHandler) GetLastChannel(c *gin.Context) {
	channel, err := h.channelService.GetLastChannel()
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Last Channel",
		"data":    channel,
	})
}
// GetById handles GET requests for a single channel by path parameter "id",
// returning 200 with the channel or 400 on error.
func (h *channelHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	channel, err := h.channelService.FindById(id)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Detail Channel",
		"data":    channel,
	})
}
// GetByName handles GET requests for a channel matching the "name" query parameter,
// returning 200 with the channel or 400 on error.
func (h *channelHandler) GetByName(c *gin.Context) {
	id := c.Query("name")
	channel, err := h.channelService.FindByName(id)
	if err != nil {
		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Channel by Name",
		"data":    channel,
	})
}
