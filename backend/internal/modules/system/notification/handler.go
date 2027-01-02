package notification

import (
	"github.com/gin-gonic/gin"
)

type notificationHandler struct {
	service *NotificationService
}

// NewNotificationHandler constructs a notification handler backed by the given NotificationService.
func NewNotificationHandler(service *NotificationService) *notificationHandler {
	return &notificationHandler{service: service}
}

// List handles GET /notifications/, returning all notifications for the authenticated user_id.
func (h *notificationHandler) List(c *gin.Context) {
	userId := c.GetString("user_id")
	items, err := h.service.GetMine(userId)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "data": items})
}

// UnreadCount handles GET /notifications/unread-count, returning the unread notification
// count for the authenticated user_id.
func (h *notificationHandler) UnreadCount(c *gin.Context) {
	userId := c.GetString("user_id")
	count, err := h.service.GetUnreadCount(userId)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "data": count})
}

// MarkRead handles PATCH /notifications/:id/read, marking the specified notification
// as read for the authenticated user_id.
func (h *notificationHandler) MarkRead(c *gin.Context) {
	userId := c.GetString("user_id")
	id := c.Param("id")
	if err := h.service.MarkRead(id, userId); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Notification marked as read"})
}

type SaveDeviceTokenRequest struct {
	Token      string `json:"token" binding:"required"`
	DeviceType string `json:"device_type"` // 'android', 'web', 'ios'
}

// SaveDeviceToken handles POST /notifications/device-token, validating the required
// FCM token (defaulting device_type to "web") and saving it for the authenticated user_id.
func (h *notificationHandler) SaveDeviceToken(c *gin.Context) {
	userId := c.GetString("user_id")
	var req SaveDeviceTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Token is required"})
		return
	}

	if req.DeviceType == "" {
		req.DeviceType = "web"
	}

	if err := h.service.SaveDeviceToken(userId, req.Token, req.DeviceType); err != nil {
		c.JSON(500, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "FCM Device Token registered successfully"})
}