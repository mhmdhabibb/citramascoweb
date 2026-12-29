package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

func strPtrIfNotEmpty(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func (s *housekeepingService) recordAudit(action string, roomUnitId *string, roomNumber, prevStatus, nextStatus, reason, actorId, actorName, actorRole string) {
	if s.repo == nil {
		return
	}
	name := strings.TrimSpace(actorName)
	if name == "" {
		name = strings.TrimSpace(actorId)
	}
	_ = s.repo.CreateAuditLog(&HousekeepingAuditLog{
		Id:         uuid.NewString(),
		Action:     action,
		RoomUnitId: roomUnitId,
		RoomNumber: roomNumber,
		PrevStatus: prevStatus,
		NextStatus: nextStatus,
		Reason:     strings.TrimSpace(reason),
		ActorId:    strPtrIfNotEmpty(actorId),
		ActorName:  name,
		ActorRole:  strings.TrimSpace(actorRole),
		CreatedAt:  time.Now(),
	})
}

func generateOOOTicketNumber(now time.Time, id string) string {
	short := strings.ToUpper(strings.ReplaceAll(id, "-", ""))
	if len(short) > 4 {
		short = short[:4]
	}
	return fmt.Sprintf("OOO-%s-%s", now.Format("060102"), short)
}

func isHighPriority(p string) bool {
	lp := strings.ToLower(strings.TrimSpace(p))
	return lp == "high" || lp == "urgent"
}

// GetDashboard aggregates KPIs, floor readiness, prioritized dirty queue, checklist today, L&F, and approvals.
func (s *housekeepingService) GetDashboard(dateISO string) (*HousekeepingDashboardResponse, error) {
	loc := wibLocation()
	today := strings.TrimSpace(dateISO)
	if today == "" {
		today = time.Now().In(loc).Format("2006-01-02")
	}

	units, err := s.repo.GetAllActiveRoomUnits()
	if err != nil {
		return nil, err
	}
	checkInToday, _ := s.repo.GetCheckInTodayRoomUnitIds(today)
	activeTasks, _ := s.repo.GetTasks("", "", "", "")
	activeTaskByUnit := make(map[string]HousekeepingTask)
	for _, t := range activeTasks {
		if t.Status == TaskStatusPending || t.Status == TaskStatusAssigned || t.Status == TaskStatusInProgress {
			if _, exists := activeTaskByUnit[t.RoomUnitId]; !exists {
				activeTaskByUnit[t.RoomUnitId] = t
			}
		}
	}

	var counts DashboardRoomCounts
	floorMap := make(map[int]*DashboardFloorStat)
	dirtyQueue := make([]DashboardDirtyQueueItem, 0)

	for _, u := range units {
		floorNum := u.Floor.FloorNumber
		if floorNum <= 0 {
			floorNum = 1
		}
		fs, ok := floorMap[floorNum]
		if !ok {
			fs = &DashboardFloorStat{FloorNumber: floorNum}
			floorMap[floorNum] = fs
		}
		counts.Total++
		fs.Total++

		task, hasTask := activeTaskByUnit[u.Id]
		isOOO := unit.IsMaintenanceStatus(u.Status, u.RoomStatus)
		isDirty := unit.IsDirtyStatus(u.Status, u.RoomStatus)
		isInProgress := hasTask && task.Status == TaskStatusInProgress

		switch {
		case isOOO:
			counts.OOO++
			fs.OOO++
		case isInProgress:
			counts.InProgress++
			fs.InProgress++
		case isDirty:
			counts.Dirty++
			fs.Dirty++
		default:
			counts.Clean++
			fs.Clean++
		}

		// Vacant Dirty queue excludes Occupied Dirty (OD)
		isVD := isDirty && !unit.IsOccupiedStatus(u.Status, u.RoomStatus) && !strings.EqualFold(u.Status, "OD")
		if u.RoomStatus != nil && strings.EqualFold(u.RoomStatus.Code, "OD") {
			isVD = false
		}
		if isVD {
			item := DashboardDirtyQueueItem{
				RoomUnitId:        u.Id,
				RoomNumber:        u.RoomNumber,
				FloorNumber:       floorNum,
				RoomTypeName:      u.Room.Name,
				OperationalStatus: unit.ResolveOperationalStatus(u.Status, u.RoomStatus),
				HasCheckInToday:   checkInToday[u.Id],
			}
			if hasTask {
				item.TaskId = task.Id
				item.TaskStatus = task.Status
				item.Priority = task.Priority
			}
			dirtyQueue = append(dirtyQueue, item)
		}
	}

	counts.VacantDirty = len(dirtyQueue)
	if counts.Total > 0 {
		counts.ReadyPct = (counts.Clean * 100) / counts.Total
	}

	// Sort: 1) High/Urgent priority, 2) Check-In Today, 3) Room Number ascending
	sort.Slice(dirtyQueue, func(i, j int) bool {
		pi, pj := isHighPriority(dirtyQueue[i].Priority), isHighPriority(dirtyQueue[j].Priority)
		if pi != pj {
			return pi
		}
		if dirtyQueue[i].HasCheckInToday != dirtyQueue[j].HasCheckInToday {
			return dirtyQueue[i].HasCheckInToday
		}
		return dirtyQueue[i].RoomNumber < dirtyQueue[j].RoomNumber
	})

	floorStats := make([]DashboardFloorStat, 0, len(floorMap))
	for _, fs := range floorMap {
		floorStats = append(floorStats, *fs)
	}
	sort.Slice(floorStats, func(i, j int) bool {
		return floorStats[i].FloorNumber < floorStats[j].FloorNumber
	})

	// Area checklist today
	checklistSummary := DashboardChecklistSummary{}
	if daily, err := s.GetAreaChecklistDaily(today); err == nil && daily != nil {
		checklistSummary = DashboardChecklistSummary{
			Total:           daily.Stats.Total,
			Done:            daily.Stats.Done,
			Pending:         daily.Stats.Pending,
			Issues:          daily.Stats.Issue,
			Pct:             daily.Stats.Pct,
			TodaySubmission: daily.LatestSubmission,
		}
	}

	// Lost & Found summary
	totalLF, storedLF, returnedLF, todayLF, _ := s.repo.CountLostAndFoundByDate(today)
	lfSummary := LostAndFoundSummary{
		Total:       totalLF,
		Stored:      storedLF,
		Returned:    returnedLF,
		LoggedToday: todayLF,
	}

	// Approval summary
	approvals, _ := s.repo.GetRoomApprovals("", "")
	var appSum DashboardApprovalSummary
	for _, a := range approvals {
		switch a.ApprovalStatus {
		case ApprovalStatusApproved:
			appSum.Approved++
		case ApprovalStatusRejected:
			appSum.Rejected++
		default:
			appSum.Pending++
		}
	}
	if len(approvals) > 4 {
		appSum.Recent = approvals[:4]
	} else {
		appSum.Recent = approvals
	}

	openTickets, _ := s.repo.GetOOOTickets(OOOTicketStatusOpen, "")

	return &HousekeepingDashboardResponse{
		Date:           today,
		Counts:         counts,
		DirtyQueue:     dirtyQueue,
		FloorStats:     floorStats,
		ChecklistToday: checklistSummary,
		LostAndFound:   lfSummary,
		Approvals:      appSum,
		OpenOOOTickets: len(openTickets),
	}, nil
}

// --- Settings ---

func (s *housekeepingService) GetSettings() (*HousekeepingSettings, error) {
	return s.repo.GetSettings()
}

func (s *housekeepingService) UpdateSettings(callerUserId, callerName string, req *UpdateSettingsRequest) (*HousekeepingSettings, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	current, err := s.repo.GetSettings()
	if err != nil {
		return nil, err
	}
	if req.RequireInspection != nil {
		current.RequireInspection = *req.RequireInspection
	}
	if req.MaxCleaningMinutes != nil {
		if *req.MaxCleaningMinutes < 5 || *req.MaxCleaningMinutes > 480 {
			return nil, errors.New("max_cleaning_minutes must be between 5 and 480")
		}
		current.MaxCleaningMinutes = *req.MaxCleaningMinutes
	}
	now := time.Now()
	if current.CreatedAt.IsZero() {
		current.CreatedAt = now
	}
	current.UpdatedAt = now
	current.UpdatedByUserId = strPtrIfNotEmpty(callerUserId)
	current.UpdatedBy = strings.TrimSpace(callerName)

	if err := s.repo.SaveSettings(current); err != nil {
		return nil, err
	}
	return current, nil
}

// --- Attendants Roster ---

func (s *housekeepingService) GetAttendants(includeInactive bool) ([]HousekeepingAttendant, error) {
	return s.repo.GetAttendants(includeInactive)
}

func (s *housekeepingService) CreateAttendant(req *SaveAttendantRequest) (*HousekeepingAttendant, error) {
	if req == nil || strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("attendant name is required")
	}
	shift := strings.TrimSpace(req.Shift)
	if shift == "" {
		shift = "Shift 1"
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	floors := req.AssignedFloors
	if len(floors) == 0 {
		floors = []int{1, 2, 3, 4, 5}
	}
	now := time.Now()
	att := &HousekeepingAttendant{
		Id:        uuid.NewString(),
		UserId:    req.UserId,
		Name:      strings.TrimSpace(req.Name),
		Shift:     shift,
		Floors:    floors,
		Active:    active,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.SaveAttendant(att); err != nil {
		return nil, err
	}
	return s.repo.GetAttendantById(att.Id)
}

func (s *housekeepingService) UpdateAttendant(id string, req *SaveAttendantRequest) (*HousekeepingAttendant, error) {
	att, err := s.repo.GetAttendantById(id)
	if err != nil {
		return nil, err
	}
	if req == nil || strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("attendant name is required")
	}
	att.Name = strings.TrimSpace(req.Name)
	if req.UserId != nil {
		att.UserId = req.UserId
	}
	if strings.TrimSpace(req.Shift) != "" {
		att.Shift = strings.TrimSpace(req.Shift)
	}
	if len(req.AssignedFloors) > 0 {
		att.Floors = req.AssignedFloors
	}
	if req.Active != nil {
		att.Active = *req.Active
	}
	att.UpdatedAt = time.Now()
	if err := s.repo.SaveAttendant(att); err != nil {
		return nil, err
	}
	return s.repo.GetAttendantById(att.Id)
}

func (s *housekeepingService) DeleteAttendant(id string) error {
	if _, err := s.repo.GetAttendantById(id); err != nil {
		return err
	}
	return s.repo.DeleteAttendant(id)
}

// --- OOO Tickets ---

func (s *housekeepingService) GetOOOTickets(status, roomUnitId string) ([]HousekeepingOOOTicket, error) {
	return s.repo.GetOOOTickets(status, roomUnitId)
}

func (s *housekeepingService) CreateOOOTicket(callerUserId, callerRole, callerName string, req *CreateOOOTicketRequest) (*HousekeepingOOOTicket, error) {
	if req == nil || strings.TrimSpace(req.RoomUnitId) == "" {
		return nil, errors.New("room_unit_id is required")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, errors.New("reason is required when reporting a room Out of Order")
	}
	roomUnit, err := s.repo.GetRoomUnitById(req.RoomUnitId)
	if err != nil {
		return nil, err
	}

	reportedBy := strings.TrimSpace(req.ReportedBy)
	if reportedBy == "" {
		reportedBy = strings.TrimSpace(callerName)
	}
	if reportedBy == "" {
		reportedBy = strings.TrimSpace(callerUserId)
	}

	if existing, err := s.repo.GetOpenOOOTicketByRoomUnitId(roomUnit.Id); err == nil && existing != nil {
		existing.Reason = reason
		existing.ReportedBy = reportedBy
		existing.UpdatedAt = time.Now()
		if err := s.repo.CreateOOOTicket(existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	now := time.Now()
	id := uuid.NewString()
	prevStatus := roomUnit.Status
	ticket := &HousekeepingOOOTicket{
		Id:           id,
		TicketNumber: generateOOOTicketNumber(now, id),
		RoomUnitId:   roomUnit.Id,
		RoomNumber:   roomUnit.RoomNumber,
		Reason:       reason,
		Status:       OOOTicketStatusOpen,
		ReportedById: strPtrIfNotEmpty(callerUserId),
		ReportedBy:   reportedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateOOOTicket(ticket); err != nil {
		return nil, err
	}
	s.recordAudit("REPORTED_OOO", &roomUnit.Id, roomUnit.RoomNumber, prevStatus, unit.StatusMaintenance, reason, callerUserId, reportedBy, callerRole)
	return ticket, nil
}

func (s *housekeepingService) CloseOOOTicket(id, callerUserId, callerRole, callerName string, req *CloseOOOTicketRequest) (*HousekeepingOOOTicket, error) {
	ticket, err := s.repo.GetOOOTicketById(id)
	if err != nil {
		return nil, err
	}
	if ticket.Status == OOOTicketStatusClosed {
		return ticket, nil
	}
	note := "Maintenance resolved — ready for housekeeping clean"
	if req != nil && strings.TrimSpace(req.ResolutionNote) != "" {
		note = strings.TrimSpace(req.ResolutionNote)
	}
	resolvedBy := strings.TrimSpace(callerName)
	if resolvedBy == "" {
		resolvedBy = strings.TrimSpace(callerUserId)
	}
	now := time.Now()
	ticket.Status = OOOTicketStatusClosed
	ticket.ResolvedById = strPtrIfNotEmpty(callerUserId)
	ticket.ResolvedBy = resolvedBy
	ticket.ResolutionNote = note
	ticket.ResolvedAt = &now
	ticket.UpdatedAt = now

	if err := s.repo.CloseOOOTicketAndMarkDirty(ticket); err != nil {
		return nil, err
	}
	s.recordAudit("OOO_TICKET_CLOSED", &ticket.RoomUnitId, ticket.RoomNumber, unit.StatusMaintenance, unit.StatusDirty, note, callerUserId, resolvedBy, callerRole)
	return ticket, nil
}

// --- Supervisor Room Actions ---

func (s *housekeepingService) InspectRoomUnit(roomUnitId, callerUserId, callerRole, callerName string, req *InspectRoomRequest) (*unit.RoomUnit, error) {
	roomUnit, err := s.repo.GetRoomUnitById(roomUnitId)
	if err != nil {
		return nil, err
	}
	if unit.IsMaintenanceStatus(roomUnit.Status, roomUnit.RoomStatus) {
		return nil, fmt.Errorf("room %s is Out of Order; close OOO ticket before inspecting", roomUnit.RoomNumber)
	}
	prevStatus := roomUnit.Status
	if err := s.repo.UpdateRoomUnitStatus(roomUnitId, unit.StatusVacantClean); err != nil {
		return nil, err
	}
	reason := "Supervisor inspection passed"
	if req != nil && strings.TrimSpace(req.Notes) != "" {
		reason = strings.TrimSpace(req.Notes)
	}
	s.recordAudit("SUPERVISOR_INSPECTED", &roomUnit.Id, roomUnit.RoomNumber, prevStatus, unit.StatusVacantClean, reason, callerUserId, callerName, callerRole)
	return s.repo.GetRoomUnitById(roomUnitId)
}

func (s *housekeepingService) OverrideRoomStatus(roomUnitId, callerUserId, callerRole, callerName string, req *OverrideRoomStatusRequest) (*unit.RoomUnit, error) {
	if req == nil || strings.TrimSpace(req.Reason) == "" {
		return nil, errors.New("audit reason is mandatory for supervisor status override")
	}
	code, ok := unit.NormalizeStatusInput(req.NextStatus)
	if !ok {
		return nil, fmt.Errorf("invalid target room status '%s'", req.NextStatus)
	}
	roomUnit, err := s.repo.GetRoomUnitById(roomUnitId)
	if err != nil {
		return nil, err
	}
	prevStatus := roomUnit.Status
	reason := strings.TrimSpace(req.Reason)

	if code == unit.StatusMaintenance {
		if _, err := s.CreateOOOTicket(callerUserId, callerRole, callerName, &CreateOOOTicketRequest{
			RoomUnitId: roomUnitId,
			Reason:     reason,
			ReportedBy: callerName,
		}); err != nil {
			return nil, err
		}
	} else {
		if existing, err := s.repo.GetOpenOOOTicketByRoomUnitId(roomUnitId); err == nil && existing != nil {
			now := time.Now()
			existing.Status = OOOTicketStatusClosed
			existing.ResolvedById = strPtrIfNotEmpty(callerUserId)
			existing.ResolvedBy = callerName
			existing.ResolutionNote = "Supervisor override: " + reason
			existing.ResolvedAt = &now
			existing.UpdatedAt = now
			_ = s.repo.CloseOOOTicketAndMarkDirty(existing)
		}
		if err := s.repo.UpdateRoomUnitStatus(roomUnitId, code); err != nil {
			return nil, err
		}
	}

	s.recordAudit("SUPERVISOR_OVERRIDE", &roomUnit.Id, roomUnit.RoomNumber, prevStatus, code, reason, callerUserId, callerName, callerRole)
	return s.repo.GetRoomUnitById(roomUnitId)
}

func (s *housekeepingService) RequestRoomPriority(roomUnitId, callerUserId, callerRole, callerName string, req *RoomPriorityRequest) (*unit.RoomUnit, error) {
	roomUnit, err := s.repo.GetRoomUnitById(roomUnitId)
	if err != nil {
		return nil, err
	}
	prevStatus := roomUnit.Status
	nextStatus := prevStatus
	if req != nil && req.RequestClean && !unit.IsMaintenanceStatus(roomUnit.Status, roomUnit.RoomStatus) {
		if err := s.repo.UpdateRoomUnitStatus(roomUnitId, unit.StatusDirty); err != nil {
			return nil, err
		}
		nextStatus = unit.StatusDirty
	}

	note := "Cleaning priority requested"
	if req != nil && strings.TrimSpace(req.Notes) != "" {
		note = strings.TrimSpace(req.Notes)
	}
	if req != nil && strings.TrimSpace(req.Priority) != "" {
		if active, err := s.repo.GetActiveTaskByRoomUnitId(roomUnitId); err == nil && active != nil {
			active.Priority = strings.ToLower(strings.TrimSpace(req.Priority))
			if strings.TrimSpace(req.Notes) != "" {
				active.Notes = strings.TrimSpace(req.Notes)
			}
			active.UpdatedAt = time.Now()
			_ = s.repo.UpdateTask(active)
		}
	}

	s.recordAudit("CLEANING_REQUESTED", &roomUnit.Id, roomUnit.RoomNumber, prevStatus, nextStatus, note, callerUserId, callerName, callerRole)
	return s.repo.GetRoomUnitById(roomUnitId)
}

func (s *housekeepingService) GetAuditLogs(roomUnitId, action string, limit int) ([]HousekeepingAuditLog, error) {
	return s.repo.GetAuditLogs(roomUnitId, action, limit)
}
