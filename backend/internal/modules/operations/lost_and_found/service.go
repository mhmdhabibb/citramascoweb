package lost_and_found

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxPhotoSizeBytes = 2 * 1024 * 1024 // 2 MB (matches Image #1 UI limit)

type Service interface {
	List(filter ReportFilter) (*ListResponse, error)
	GetSummary() (*Summary, error)
	SearchOwners(search string, limit int) ([]OwnerOption, error)
	GetById(id string) (*LostAndFoundReport, error)
	Create(callerUserId, callerName string, req *CreateReportRequest) (*LostAndFoundReport, error)
	Update(id string, req *UpdateReportRequest) (*LostAndFoundReport, error)
	ReturnItem(id, callerUserId, callerName string, req *ReturnItemRequest) (*LostAndFoundReport, error)
	LogEmail(id string, req *LogEmailRequest) (*LostAndFoundReport, error)
	Delete(id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func wibLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func todayISO() string {
	return time.Now().In(wibLocation()).Format("2006-01-02")
}

func normalizeDateISO(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return todayISO(), nil
	}
	if len(s) >= 10 {
		s = s[:10]
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", fmt.Errorf("invalid date format '%s', expected YYYY-MM-DD", raw)
	}
	return s, nil
}

func strPtrIfNotEmpty(raw string) *string {
	t := strings.TrimSpace(raw)
	if t == "" {
		return nil
	}
	return &t
}

func (s *service) generateReportNo(foundDate string) string {
	compact := strings.ReplaceAll(foundDate, "-", "")
	count, err := s.repo.CountByDate(foundDate)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("LF-%s-%s", compact, short)
	}
	return fmt.Sprintf("LF-%s-%03d", compact, count+1)
}

func (s *service) List(filter ReportFilter) (*ListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 50
	}
	items, total, err := s.repo.List(filter)
	if err != nil {
		return nil, err
	}
	summary, err := s.repo.GetSummary(todayISO())
	if err != nil {
		return nil, err
	}
	return &ListResponse{
		Items:   items,
		Total:   total,
		Page:    filter.Page,
		Limit:   filter.Limit,
		Summary: summary,
	}, nil
}

func (s *service) GetSummary() (*Summary, error) {
	sum, err := s.repo.GetSummary(todayISO())
	if err != nil {
		return nil, err
	}
	return &sum, nil
}

func (s *service) SearchOwners(search string, limit int) ([]OwnerOption, error) {
	return s.repo.SearchOwners(search, limit)
}

func (s *service) GetById(id string) (*LostAndFoundReport, error) {
	return s.repo.GetById(id)
}

func (s *service) Create(callerUserId, callerName string, req *CreateReportRequest) (*LostAndFoundReport, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	itemName := strings.TrimSpace(req.ItemName)
	if itemName == "" {
		return nil, errors.New("item_name is required")
	}
	locationFound := strings.TrimSpace(req.LocationFound)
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
	var roomUnitId *string
	if req.RoomUnitId != nil {
		roomUnitId = strPtrIfNotEmpty(*req.RoomUnitId)
	}

	report := &LostAndFoundReport{
		Id:                   uuid.NewString(),
		ReportNo:             s.generateReportNo(foundDate),
		ItemName:             itemName,
		FoundDate:            foundDate,
		Description:          strings.TrimSpace(req.Description),
		LocationFound:        locationFound,
		RoomUnitId:           roomUnitId,
		RoomNumber:           strings.TrimSpace(req.RoomNumber),
		FoundByUserId:        strPtrIfNotEmpty(callerUserId),
		FoundBy:              foundBy,
		ReceivedBySupervisor: strings.TrimSpace(req.ReceivedBySupervisor),
		PhotoURL:             strings.TrimSpace(req.PhotoURL),
		Status:               StatusStored,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.repo.Create(report); err != nil {
		return nil, err
	}
	return report, nil
}

func (s *service) Update(id string, req *UpdateReportRequest) (*LostAndFoundReport, error) {
	report, err := s.repo.GetById(id)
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
		report.ItemName = name
	}
	if req.FoundDate != nil {
		fd, err := normalizeDateISO(*req.FoundDate)
		if err != nil {
			return nil, err
		}
		report.FoundDate = fd
	}
	if req.Description != nil {
		report.Description = strings.TrimSpace(*req.Description)
	}
	if req.LocationFound != nil {
		loc := strings.TrimSpace(*req.LocationFound)
		if loc == "" {
			return nil, errors.New("location_found cannot be empty")
		}
		report.LocationFound = loc
	}
	if req.RoomUnitId != nil {
		report.RoomUnitId = strPtrIfNotEmpty(*req.RoomUnitId)
	}
	if req.RoomNumber != nil {
		report.RoomNumber = strings.TrimSpace(*req.RoomNumber)
	}
	if req.FoundBy != nil {
		report.FoundBy = strings.TrimSpace(*req.FoundBy)
	}
	if req.ReceivedBySupervisor != nil {
		report.ReceivedBySupervisor = strings.TrimSpace(*req.ReceivedBySupervisor)
	}
	if req.PhotoURL != nil {
		report.PhotoURL = strings.TrimSpace(*req.PhotoURL)
	}

	report.UpdatedAt = time.Now()
	if err := s.repo.Update(report); err != nil {
		return nil, err
	}
	return report, nil
}

func (s *service) ReturnItem(id, callerUserId, callerName string, req *ReturnItemRequest) (*LostAndFoundReport, error) {
	report, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	retDate, err := normalizeDateISO(req.ReturnedDate)
	if err != nil {
		return nil, err
	}

	var ownerGuestId *string
	var ownerMemberId *string
	ownerName := strings.TrimSpace(req.OwnerName)
	ownerPhone := strings.TrimSpace(req.OwnerPhone)
	ownerAddress := strings.TrimSpace(req.OwnerAddress)

	// Pull owner name, phone, and address from guests/members when linked.
	if req.OwnerGuestId != nil && strings.TrimSpace(*req.OwnerGuestId) != "" {
		ownerGuestId = strPtrIfNotEmpty(*req.OwnerGuestId)
	}
	if req.OwnerMemberId != nil && strings.TrimSpace(*req.OwnerMemberId) != "" {
		ownerMemberId = strPtrIfNotEmpty(*req.OwnerMemberId)
	}
	if ownerGuestId != nil || ownerMemberId != nil {
		owner, err := s.repo.FindOwner(ownerGuestId, ownerMemberId)
		if err != nil {
			return nil, err
		}
		if owner != nil {
			ownerGuestId = owner.GuestId
			ownerMemberId = owner.MemberId
			if ownerName == "" {
				ownerName = owner.Name
			}
			if ownerPhone == "" {
				ownerPhone = owner.Phone
			}
			if ownerAddress == "" {
				ownerAddress = owner.Address
			}
		}
	}

	if ownerName == "" {
		return nil, errors.New("owner_name, owner_guest_id, or owner_member_id is required")
	}

	handledBy := strings.TrimSpace(req.HandledBy)
	if handledBy == "" {
		handledBy = strings.TrimSpace(callerName)
	}

	report.Status = StatusReturned
	report.ReturnedDate = &retDate
	report.OwnerGuestId = ownerGuestId
	report.OwnerMemberId = ownerMemberId
	report.OwnerName = ownerName
	report.OwnerPhone = ownerPhone
	report.OwnerAddress = ownerAddress
	report.ReturnedHandledByUserId = strPtrIfNotEmpty(callerUserId)
	report.ReturnedHandledBy = handledBy
	report.UpdatedAt = time.Now()

	if err := s.repo.Update(report); err != nil {
		return nil, err
	}
	return report, nil
}

func (s *service) LogEmail(id string, req *LogEmailRequest) (*LostAndFoundReport, error) {
	report, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if req == nil || strings.TrimSpace(req.EmailSentTo) == "" || !strings.Contains(req.EmailSentTo, "@") {
		return nil, errors.New("valid email_sent_to is required")
	}
	now := time.Now()
	report.EmailSentTo = strings.TrimSpace(req.EmailSentTo)
	report.EmailSentAt = &now
	report.UpdatedAt = now
	if err := s.repo.Update(report); err != nil {
		return nil, err
	}
	return report, nil
}

func (s *service) Delete(id string) error {
	if _, err := s.repo.GetById(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
