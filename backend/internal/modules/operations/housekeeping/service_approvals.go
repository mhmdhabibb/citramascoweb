package housekeeping

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func generateApprovalRequestNo(now time.Time, id string) string {
	short := strings.ToUpper(strings.ReplaceAll(id, "-", ""))
	if len(short) > 4 {
		short = short[:4]
	}
	return fmt.Sprintf("HKA-%s-%s", now.Format("20060102"), short)
}

func parseOptionalTimestamp(raw string) *time.Time {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	if t, err := parseAssignedAtTime(raw); err == nil {
		return &t
	}
	return nil
}

func (s *housekeepingService) GetRoomApprovals(status, search string) ([]HousekeepingRoomApproval, error) {
	return s.repo.GetRoomApprovals(status, search)
}

func (s *housekeepingService) GetRoomApprovalById(id string) (*HousekeepingRoomApproval, error) {
	return s.repo.GetRoomApprovalById(id)
}

func (s *housekeepingService) CreateRoomApproval(callerUserId, callerName string, req *CreateRoomApprovalRequest) (*HousekeepingRoomApproval, error) {
	if req == nil || strings.TrimSpace(req.RoomUnitId) == "" {
		return nil, errors.New("room_unit_id is required")
	}

	roomNumber := strings.TrimSpace(req.RoomNumber)
	floorNumber := req.FloorNumber
	roomTypeName := strings.TrimSpace(req.RoomTypeName)

	if u, err := s.repo.GetRoomUnitById(req.RoomUnitId); err == nil && u != nil {
		if roomNumber == "" {
			roomNumber = u.RoomNumber
		}
		if floorNumber <= 0 && u.Floor.FloorNumber > 0 {
			floorNumber = u.Floor.FloorNumber
		}
		if roomTypeName == "" {
			roomTypeName = u.Room.Name
		}
	}
	if floorNumber <= 0 {
		floorNumber = 1
	}

	statusIn := strings.ToUpper(strings.TrimSpace(req.StatusIn))
	if statusIn == "" {
		statusIn = "VD"
	}
	statusOut := strings.ToUpper(strings.TrimSpace(req.StatusOut))
	if statusOut == "" {
		statusOut = "VC"
	}
	personCount := req.PersonCount
	if personCount <= 0 {
		personCount = 2
	}
	reportedBy := strings.TrimSpace(req.ReportedBy)
	if reportedBy == "" {
		reportedBy = strings.TrimSpace(callerName)
	}
	if reportedBy == "" {
		reportedBy = "Housekeeping"
	}

	now := time.Now()
	approvalId := uuid.NewString()
	timeIn := parseOptionalTimestamp(req.TimeIn)
	timeOut := parseOptionalTimestamp(req.TimeOut)
	if timeOut == nil {
		timeOut = &now
	}

	totalIn := 0
	totalOut := 0
	items := make([]HousekeepingApprovalItem, 0, len(req.ItemMovements))
	for _, m := range req.ItemMovements {
		qtyIn := m.QtyIn
		qtyOut := m.QtyOut
		if qtyIn < 0 {
			qtyIn = 0
		}
		if qtyOut < 0 {
			qtyOut = 0
		}
		if qtyIn == 0 && qtyOut == 0 {
			continue
		}
		name := strings.TrimSpace(m.Name)
		if name == "" {
			name = strings.TrimSpace(m.ItemKey)
		}
		if name == "" {
			continue
		}
		totalIn += qtyIn
		totalOut += qtyOut
		items = append(items, HousekeepingApprovalItem{
			Id:              uuid.NewString(),
			ApprovalId:      approvalId,
			InventoryItemId: m.InventoryItemId,
			ItemKey:         strings.TrimSpace(m.ItemKey),
			Name:            name,
			Category:        strings.TrimSpace(m.Category),
			Unit:            strings.TrimSpace(m.Unit),
			QtyIn:           qtyIn,
			QtyOut:          qtyOut,
			CreatedAt:       now,
		})
	}

	approval := &HousekeepingRoomApproval{
		Id:               approvalId,
		RequestNo:        generateApprovalRequestNo(now, approvalId),
		TaskId:           req.TaskId,
		RoomUnitId:       strings.TrimSpace(req.RoomUnitId),
		RoomNumber:       roomNumber,
		FloorNumber:      floorNumber,
		RoomTypeName:     roomTypeName,
		StatusIn:         statusIn,
		StatusOut:        statusOut,
		TimeIn:           timeIn,
		TimeOut:          timeOut,
		PersonCount:      personCount,
		ReportedByUserId: strPtrIfNotEmpty(callerUserId),
		ReportedBy:       reportedBy,
		Remarks:          strings.TrimSpace(req.Remarks),
		TotalIn:          totalIn,
		TotalOut:         totalOut,
		ApprovalStatus:   ApprovalStatusPending,
		Items:            items,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateRoomApproval(approval); err != nil {
		return nil, err
	}
	return s.repo.GetRoomApprovalById(approvalId)
}

func (s *housekeepingService) DecideRoomApproval(id, callerUserId, callerRole, callerName string, req *ApprovalDecisionRequest) (*HousekeepingRoomApproval, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	decisionRaw := strings.ToLower(strings.TrimSpace(req.Decision))
	var decision string
	switch decisionRaw {
	case "approved", "approve":
		decision = ApprovalStatusApproved
	case "rejected", "reject":
		decision = ApprovalStatusRejected
	default:
		return nil, errors.New("decision must be 'Approved' or 'Rejected'")
	}

	approval, err := s.repo.GetRoomApprovalById(id)
	if err != nil {
		return nil, err
	}
	if approval.ApprovalStatus != ApprovalStatusPending {
		return nil, fmt.Errorf("approval request %s is already %s", approval.RequestNo, approval.ApprovalStatus)
	}

	approver := strings.TrimSpace(callerName)
	if approver == "" {
		approver = strings.TrimSpace(callerUserId)
	}
	now := time.Now()
	approval.ApprovalStatus = decision
	approval.ApprovedByUserId = strPtrIfNotEmpty(callerUserId)
	approval.ApprovedBy = approver
	approval.ApprovalNote = strings.TrimSpace(req.Note)
	approval.DecidedAt = &now
	approval.UpdatedAt = now

	if err := s.repo.DecideRoomApproval(approval, decision == ApprovalStatusApproved); err != nil {
		return nil, err
	}
	s.recordAudit(
		"APPROVAL_"+strings.ToUpper(decision),
		&approval.RoomUnitId,
		approval.RoomNumber,
		approval.StatusIn,
		approval.StatusOut,
		fmt.Sprintf("%s: %s", approval.RequestNo, approval.ApprovalNote),
		callerUserId,
		approver,
		callerRole,
	)
	return s.repo.GetRoomApprovalById(id)
}
