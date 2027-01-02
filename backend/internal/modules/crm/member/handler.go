package member

import (
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"citramascoweb-backend/internal/modules/system/upload"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MemberHandler struct {
	service MemberService
}

func NewMemberHandler(service MemberService) *MemberHandler {
	return &MemberHandler{service: service}
}

func formatStayMediaURLs(c *gin.Context, list []reservation.Reservation) []reservation.Reservation {
	if list == nil {
		return nil
	}
	out := make([]reservation.Reservation, len(list))
	for i, res := range list {
		res.Room.Image = upload.ResolvePublicURL(c, "rooms", res.Room.Image)
		if len(res.Rooms) > 0 {
			roomsCopy := make([]reservation.ReservationRoom, len(res.Rooms))
			for j, rr := range res.Rooms {
				if rr.Room != nil {
					rc := *rr.Room
					rc.Image = upload.ResolvePublicURL(c, "rooms", rc.Image)
					rr.Room = &rc
				}
				roomsCopy[j] = rr
			}
			res.Rooms = roomsCopy
		}
		out[i] = res
	}
	return out
}

// Register handles POST /api/members/register to become a member and log in immediately.
func (h *MemberHandler) Register(c *gin.Context) {
	var req RegisterMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	resp, err := h.service.Register(&req)
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, ErrEmailExists) {
			code = http.StatusConflict
		}
		c.JSON(code, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Member account created successfully!",
		"data":    resp,
	})
}

// Login handles POST /api/members/login for member portal sign-in.
func (h *MemberHandler) Login(c *gin.Context) {
	var req LoginMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	resp, err := h.service.Login(&req)
	if err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, ErrAccountInactive) {
			code = http.StatusForbidden
		}
		c.JSON(code, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Login successful!",
		"data":    resp,
	})
}

// Me handles GET /api/members/me for the authenticated member's profile.
func (h *MemberHandler) Me(c *gin.Context) {
	memberId := c.GetString("member_id")
	m, err := h.service.GetProfile(memberId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": m})
}

// UpdateMe handles PATCH /api/members/me to update full_name or phone.
func (h *MemberHandler) UpdateMe(c *gin.Context) {
	memberId := c.GetString("member_id")
	var req UpdateMemberProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	updated, err := h.service.UpdateProfile(memberId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Profile updated successfully!",
		"data":    updated,
	})
}

// MyStays handles GET /api/members/me/stays returning reservations linked to
// the authenticated member's guest_id or email.
func (h *MemberHandler) MyStays(c *gin.Context) {
	memberId := c.GetString("member_id")
	stays, err := h.service.GetStays(memberId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatStayMediaURLs(c, stays)})
}

// ListAll handles GET /api/members for admin/manager overview.
func (h *MemberHandler) ListAll(c *gin.Context) {
	list, err := h.service.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}
