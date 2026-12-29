package housekeeping

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func generateLostFoundReportNo(foundDate, id string) string {
	compactDate := strings.ReplaceAll(foundDate, "-", "")
	short := strings.ToUpper(strings.ReplaceAll(id, "-", ""))
	if len(short) > 4 {
		short = short[:4]
	}
	return fmt.Sprintf("LF-%s-%s", compactDate, short)
}

func (s *housekeepingService) GetLostAndFoundItems(status, search, roomNumber string) ([]LostAndFoundItem, error) {
	return s.repo.GetLostAndFoundItems(status, search, roomNumber)
}

func (s *housekeepingService) GetLostAndFoundById(id string) (*LostAndFoundItem, error) {
	return s.repo.GetLostAndFoundById(id)
}

func (s *housekeepingService) CreateLostAndFound(callerUserId, callerName string, req *CreateLostAndFoundRequest) (*LostAndFoundItem, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	itemName := strings.TrimSpace(req.ItemName)
	locationFound := strings.TrimSpace(req.LocationFound)
	if itemName == "" {
		return nil, errors.New("item_name is required")
	}
	if locationFound == "" {
		return nil, errors.New("location_found is required")
	}
	foundDate, err := normalizeDateISO(req.FoundDate)
	if err != nil {
		return nil, err
	}
	foundBy := strings.TrimSpace(req.FoundBy)
	if foundBy == "" {
		foundBy = strings.TrimSpace(callerName)
	}
	now := time.Now()
	id := uuid.NewString()
	item := &LostAndFoundItem{
		Id:                   id,
		ReportNo:             generateLostFoundReportNo(foundDate, id),
		ItemName:             itemName,
		FoundDate:            foundDate,
		Description:          strings.TrimSpace(req.Description),
		LocationFound:        locationFound,
		RoomUnitId:           req.RoomUnitId,
		RoomNumber:           strings.TrimSpace(req.RoomNumber),
		FoundByUserId:        strPtrIfNotEmpty(callerUserId),
		FoundBy:              foundBy,
		ReceivedBySupervisor: strings.TrimSpace(req.ReceivedBySupervisor),
		PhotoURL:             strings.TrimSpace(req.PhotoURL),
		Status:               LostFoundStatusStored,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if err := s.repo.CreateLostAndFound(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *housekeepingService) UpdateLostAndFound(id string, req *UpdateLostAndFoundRequest) (*LostAndFoundItem, error) {
	item, err := s.repo.GetLostAndFoundById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.ItemName != nil {
		name := strings.TrimSpace(*req.ItemName)
		if name == "" {
			return nil, errors.New("item_name cannot be empty")
		}
		item.ItemName = name
	}
	if req.FoundDate != nil {
		fd, err := normalizeDateISO(*req.FoundDate)
		if err != nil {
			return nil, err
		}
		item.FoundDate = fd
	}
	if req.Description != nil {
		item.Description = strings.TrimSpace(*req.Description)
	}
	if req.LocationFound != nil {
		loc := strings.TrimSpace(*req.LocationFound)
		if loc == "" {
			return nil, errors.New("location_found cannot be empty")
		}
		item.LocationFound = loc
	}
	if req.RoomUnitId != nil {
		item.RoomUnitId = req.RoomUnitId
	}
	if req.RoomNumber != nil {
		item.RoomNumber = strings.TrimSpace(*req.RoomNumber)
	}
	if req.FoundBy != nil {
		item.FoundBy = strings.TrimSpace(*req.FoundBy)
	}
	if req.ReceivedBySupervisor != nil {
		item.ReceivedBySupervisor = strings.TrimSpace(*req.ReceivedBySupervisor)
	}
	if req.PhotoURL != nil {
		item.PhotoURL = strings.TrimSpace(*req.PhotoURL)
	}
	item.UpdatedAt = time.Now()
	if err := s.repo.UpdateLostAndFound(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *housekeepingService) ReturnLostAndFound(id, callerName string, req *ReturnLostAndFoundRequest) (*LostAndFoundItem, error) {
	item, err := s.repo.GetLostAndFoundById(id)
	if err != nil {
		return nil, err
	}
	if req == nil || strings.TrimSpace(req.OwnerName) == "" {
		return nil, errors.New("owner_name is required")
	}
	retDate, err := normalizeDateISO(req.ReturnedDate)
	if err != nil {
		return nil, err
	}
	handledBy := strings.TrimSpace(req.HandledBy)
	if handledBy == "" {
		handledBy = strings.TrimSpace(callerName)
	}
	item.ReturnedDate = &retDate
	item.OwnerName = strings.TrimSpace(req.OwnerName)
	item.OwnerPhone = strings.TrimSpace(req.OwnerPhone)
	item.OwnerAddress = strings.TrimSpace(req.OwnerAddress)
	item.ReturnedHandledBy = handledBy
	item.Status = LostFoundStatusReturned
	item.UpdatedAt = time.Now()
	if err := s.repo.UpdateLostAndFound(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *housekeepingService) LogLostAndFoundEmail(id string, req *EmailLogLostAndFoundRequest) (*LostAndFoundItem, error) {
	item, err := s.repo.GetLostAndFoundById(id)
	if err != nil {
		return nil, err
	}
	if req == nil || strings.TrimSpace(req.EmailSentTo) == "" || !strings.Contains(req.EmailSentTo, "@") {
		return nil, errors.New("valid email_sent_to is required")
	}
	now := time.Now()
	item.EmailSentTo = strings.TrimSpace(req.EmailSentTo)
	item.EmailSentAt = &now
	item.UpdatedAt = now
	if err := s.repo.UpdateLostAndFound(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *housekeepingService) DeleteLostAndFound(id string) error {
	if _, err := s.repo.GetLostAndFoundById(id); err != nil {
		return err
	}
	return s.repo.DeleteLostAndFound(id)
}
