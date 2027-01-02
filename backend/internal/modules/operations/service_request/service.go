package service_request

import (
	"citramascoweb-backend/internal/modules/system/notification"
	"citramascoweb-backend/internal/modules/rooms/room"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type CreateServiceRequestDto struct {
	RoomId        string                 `json:"room_id" binding:"required"`
	ReservationId *string                `json:"reservation_id,omitempty"`
	GuestName     string                 `json:"guest_name" binding:"required"`
	GuestPhone    string                 `json:"guest_phone,omitempty"`
	Category      ServiceRequestCategory `json:"category" binding:"required"`
	Title         string                 `json:"title" binding:"required"`
	Description   string                 `json:"description" binding:"required"`
	Priority      ServiceRequestPriority `json:"priority,omitempty"`
}

type AssignTaskDto struct {
	AssignedToUserId string `json:"assigned_to_user_id,omitempty"`
	Notes            string `json:"notes,omitempty"`
	Priority         string `json:"priority,omitempty"`
}

type CompleteTaskDto struct {
	DamageCharge int `json:"damage_charge"`
}

type ServiceRequestServiceInterface interface {
	CreateRequest(dto *CreateServiceRequestDto, userId string) (*ServiceRequest, error)
	GetAll(status string) ([]ServiceRequest, error)
	GetById(id string) (*ServiceRequest, error)
	AssignToHousekeeping(id string, dto *AssignTaskDto) error
	CompleteRequest(id string, dto *CompleteTaskDto, userId string) error
	CancelRequest(id string) error
}

type serviceRequestService struct {
	repo         ServiceRequestRepositoryInterface
	roomRepo     rooms.RoomRepositoryInterface
	notifService *notification.NotificationService
}

// NewServiceRequestService creates a new ServiceRequestServiceInterface with the given repositories and optional notifier.
func NewServiceRequestService(
	repo ServiceRequestRepositoryInterface,
	roomRepo rooms.RoomRepositoryInterface,
	notifService *notification.NotificationService,
) ServiceRequestServiceInterface {
	return &serviceRequestService{
		repo:         repo,
		roomRepo:     roomRepo,
		notifService: notifService,
	}
}

// CreateRequest verifies the room exists, sets default priority (urgent for broken items, medium otherwise), creates the request, and notifies frontdesk.
func (s *serviceRequestService) CreateRequest(dto *CreateServiceRequestDto, userId string) (*ServiceRequest, error) {
	room, err := s.roomRepo.GetById(dto.RoomId)
	if err != nil {
		return nil, errors.New("room not found")
	}

	priority := dto.Priority
	if priority == "" {
		if dto.Category == CategoryBrokenItem {
			priority = PriorityUrgent
		} else {
			priority = PriorityMedium
		}
	}

	var reportedBy *string
	if userId != "" {
		reportedBy = &userId
	}

	req := &ServiceRequest{
		Id:               uuid.New().String(),
		RoomId:           dto.RoomId,
		ReservationId:    dto.ReservationId,
		GuestName:        dto.GuestName,
		GuestPhone:       dto.GuestPhone,
		Category:         dto.Category,
		Title:            dto.Title,
		Description:      dto.Description,
		Priority:         priority,
		ReportedByUserId: reportedBy,
		Status:           StatusPendingReception,
		DamageCharge:     0,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.repo.Create(req); err != nil {
		return nil, err
	}

	// Otomatis kirim notifikasi ke Frontdesk & Admin via Notification & FCM
	if s.notifService != nil {
		title := fmt.Sprintf("ðŸš¨ Guest Report (%s): %s", room.Name, req.Title)
		msg := fmt.Sprintf("Guest %s in room %s reported: %s. Please review and assign immediately.", req.GuestName, room.Name, req.Description)
		_ = s.notifService.NotifyRoomCleaned(room.Name, room.Code, req.Id)
		go func() {
			_ = notification.SendFCMPush(nil, title, msg, map[string]interface{}{
				"type":       "guest_service_request",
				"request_id": req.Id,
				"room_id":    room.Id,
			})
		}()
	}

	return req, nil
}

// GetAll returns all service requests matching the optional status filter.
func (s *serviceRequestService) GetAll(status string) ([]ServiceRequest, error) {
	return s.repo.GetAll(status)
}

// GetById retrieves a single service request by its ID.
func (s *serviceRequestService) GetById(id string) (*ServiceRequest, error) {
	return s.repo.GetById(id)
}

// AssignToHousekeeping forwards an existing service request to housekeeping and sends a dirty-room notification when a notifier is configured.
func (s *serviceRequestService) AssignToHousekeeping(id string, dto *AssignTaskDto) error {
	item, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("report not found")
	}

	if err := s.repo.AssignTask(id, dto.AssignedToUserId, dto.Notes, dto.Priority); err != nil {
		return err
	}

	// Otomatis kirim notifikasi ke seluruh staf HOUSEKEEPING (HP Android + Web)
	if s.notifService != nil {
		roomName := "Room"
		if item.Room.Name != "" {
			roomName = item.Room.Name
		}
		_ = s.notifService.NotifyDirtyRoom(roomName, item.Room.Code, item.RoomId)
	}

	return nil
}

