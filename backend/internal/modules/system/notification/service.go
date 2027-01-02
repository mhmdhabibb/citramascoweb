package notification

import (
	"fmt"

	"github.com/google/uuid"
)

// NotificationService is the exported service used to notify finance users
// about newly recorded deposits and to serve a user's own notification feed.
type NotificationService struct {
	repo NotificationRepositoryInterface
}

// NewNotificationService constructs a NotificationService backed by the given repository.
func NewNotificationService(repo NotificationRepositoryInterface) *NotificationService {
	return &NotificationService{repo: repo}
}

// NotifyFinanceDeposit creates an unread notification for every user with the
// "finance" role when a deposit is recorded against a reservation.
func (s *NotificationService) NotifyFinanceDeposit(deposit int, guestName, guestCode, resId string) error {
	ids, err := s.repo.GetFinanceUserIds()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}

	items := make([]Notification, 0, len(ids))
	for _, uid := range ids {
		items = append(items, Notification{
			Id:          uuid.New().String(),
			UserId:      uid,
			Type:        "deposit",
			Title:       "New Deposit Received",
			Message:     fmt.Sprintf("Deposit of Rp%d received for guest %s (booking %s).", deposit, guestName, guestCode),
			ReferenceId: resId,
			IsRead:      false,
		})
	}
	return s.repo.CreateMany(items)
}

// NotifyDirtyRoom creates unread cleaning_task notifications for housekeeping users
// (or fallback staff roles) and asynchronously dispatches FCM push notifications.
func (s *NotificationService) NotifyDirtyRoom(roomName, roomCode, roomId string) error {
	ids, err := s.repo.GetHousekeepingUserIds()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}

	title := "🧹 Permintaan Pembersihan Kamar"
	msg := fmt.Sprintf("Kamar %s (%s) diset Dirty dan memerlukan pembersihan segera dari tim Housekeeping.", roomName, roomCode)

	items := make([]Notification, 0, len(ids))
	for _, uid := range ids {
		items = append(items, Notification{
			Id:          uuid.New().String(),
			UserId:      uid,
			Type:        "cleaning_task",
			Title:       title,
			Message:     msg,
			ReferenceId: roomId,
			IsRead:      false,
		})
	}
	_ = s.repo.CreateMany(items)

	// Kirim Push Notification ke HP Android & Browser Housekeeping
	go func() {
		tokens, err := s.repo.GetDeviceTokensByUserIds(ids)
		if err == nil && len(tokens) > 0 {
			_ = SendFCMPush(tokens, title, msg, map[string]interface{}{
				"type":    "cleaning_task",
				"room_id": roomId,
				"status":  "VD",
			})
		}
	}()

	return nil
}

// NotifyRoomCleaned creates unread room_cleaned notifications for reception, manager,
// and admin users and asynchronously dispatches FCM push notifications.
func (s *NotificationService) NotifyRoomCleaned(roomName, roomCode, roomId string) error {
	ids, err := s.repo.GetReceptionAndAdminUserIds()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}

	title := "✨ Kamar Selesai Dibersihkan"
	msg := fmt.Sprintf("Kamar %s (%s) telah selesai dibersihkan oleh Housekeeping dan status kembali Vacant Clean.", roomName, roomCode)

	items := make([]Notification, 0, len(ids))
	for _, uid := range ids {
		items = append(items, Notification{
			Id:          uuid.New().String(),
			UserId:      uid,
			Type:        "room_cleaned",
			Title:       title,
			Message:     msg,
			ReferenceId: roomId,
			IsRead:      false,
		})
	}
	_ = s.repo.CreateMany(items)

	// Kirim Push Notification ke HP Android & Browser Frontdesk/Admin
	go func() {
		tokens, err := s.repo.GetDeviceTokensByUserIds(ids)
		if err == nil && len(tokens) > 0 {
			_ = SendFCMPush(tokens, title, msg, map[string]interface{}{
				"type":    "room_cleaned",
				"room_id": roomId,
				"status":  "VC",
			})
		}
	}()

	return nil
}

// NotifyHousekeepingAssigned sends targeted notifications to the selected housekeeping staff assigned to clean a dirty room.
func (s *NotificationService) NotifyHousekeepingAssigned(userIds []string, roomNumber, roomUnitId, taskId, shiftName string) error {
	if len(userIds) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	uniqueIds := make([]string, 0, len(userIds))
	for _, uid := range userIds {
		if uid != "" && !seen[uid] {
			seen[uid] = true
			uniqueIds = append(uniqueIds, uid)
		}
	}
	if len(uniqueIds) == 0 {
		return nil
	}

	title := fmt.Sprintf("🧹 Tugas Bersihkan Room %s", roomNumber)
	msg := fmt.Sprintf("Anda ditugaskan membersihkan Room %s", roomNumber)
	if shiftName != "" {
		msg = fmt.Sprintf("Anda (%s) ditugaskan membersihkan Room %s.", shiftName, roomNumber)
	}

	refId := taskId
	if refId == "" {
		refId = roomUnitId
	}

	items := make([]Notification, 0, len(uniqueIds))
	for _, uid := range uniqueIds {
		items = append(items, Notification{
			Id:          uuid.New().String(),
			UserId:      uid,
			Type:        "hk_assignment",
			Title:       title,
			Message:     msg,
			ReferenceId: refId,
			IsRead:      false,
		})
	}
	_ = s.repo.CreateMany(items)

	go func() {
		tokens, err := s.repo.GetDeviceTokensByUserIds(uniqueIds)
		if err == nil && len(tokens) > 0 {
			_ = SendFCMPush(tokens, title, msg, map[string]interface{}{
				"type":         "hk_assignment",
				"task_id":      taskId,
				"room_unit_id": roomUnitId,
				"room_number":  roomNumber,
				"shift_name":   shiftName,
			})
		}
	}()

	return nil
}

// SaveDeviceToken registers or updates an FCM device token for userId and deviceType.
func (s *NotificationService) SaveDeviceToken(userId, token, deviceType string) error {
	return s.repo.SaveDeviceToken(userId, token, deviceType)
}

// GetMine returns all notifications belonging to userId ordered newest first.
func (s *NotificationService) GetMine(userId string) ([]Notification, error) {
	return s.repo.GetByUser(userId)
}

// GetUnreadCount returns the number of unread notifications for userId.
func (s *NotificationService) GetUnreadCount(userId string) (int64, error) {
	return s.repo.GetUnreadCount(userId)
}

// MarkRead marks the notification identified by id and owned by userId as read.
func (s *NotificationService) MarkRead(id, userId string) error {
	return s.repo.MarkRead(id, userId)
}
