package housekeeping

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func normalizeDateISO(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now().In(wibLocation()).Format("2006-01-02"), nil
	}
	if len(s) >= 10 {
		s = s[:10]
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", fmt.Errorf("invalid date format '%s', expected YYYY-MM-DD", raw)
	}
	return s, nil
}

func normalizeMonthKey(raw string) (string, time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		now := time.Now().In(wibLocation())
		return now.Format("2006-01"), time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, wibLocation()), nil
	}
	t, err := time.ParseInLocation("2006-01", s, wibLocation())
	if err != nil {
		return "", time.Time{}, fmt.Errorf("invalid month format '%s', expected YYYY-MM", raw)
	}
	return s, t, nil
}

func decodeSubmissionItems(sub *HousekeepingAreaSubmission) {
	if sub == nil || strings.TrimSpace(sub.ItemsJSON) == "" {
		return
	}
	var items []AreaSubmissionItemSnapshot
	if err := json.Unmarshal([]byte(sub.ItemsJSON), &items); err == nil {
		sub.Items = items
	}
}

func (s *housekeepingService) GetChecklistAreas() ([]HousekeepingArea, error) {
	areas, err := s.repo.GetAreas(true)
	if err != nil {
		return nil, err
	}
	if len(areas) == 0 {
		_ = s.repo.SeedDefaultAreas()
		areas, err = s.repo.GetAreas(true)
	}
	return areas, err
}

func (s *housekeepingService) GetAreaChecklistDaily(dateISO string) (*AreaChecklistDailyResponse, error) {
	dateKey, err := normalizeDateISO(dateISO)
	if err != nil {
		return nil, err
	}
	areas, err := s.GetChecklistAreas()
	if err != nil {
		return nil, err
	}
	checks, err := s.repo.GetAreaChecksByDate(dateKey)
	if err != nil {
		return nil, err
	}
	checkByArea := make(map[string]HousekeepingAreaCheck, len(checks))
	for _, c := range checks {
		checkByArea[c.AreaId] = c
	}

	items := make([]AreaChecklistDayItem, 0, len(areas))
	stats := AreaChecklistDayStats{Total: len(areas)}
	for _, area := range areas {
		var entry *HousekeepingAreaCheck
		if c, ok := checkByArea[area.Id]; ok {
			cp := c
			entry = &cp
			switch c.Status {
			case AreaCheckStatusDone:
				stats.Done++
			case AreaCheckStatusIssue:
				stats.Issue++
			}
		}
		items = append(items, AreaChecklistDayItem{
			Area:  area,
			Entry: entry,
		})
	}
	stats.Pending = stats.Total - stats.Done - stats.Issue
	if stats.Pending < 0 {
		stats.Pending = 0
	}
	if stats.Total > 0 {
		stats.Pct = (stats.Done * 100) / stats.Total
	}

	subs, _ := s.repo.GetAreaSubmissions(dateKey, "")
	var latest *HousekeepingAreaSubmission
	if len(subs) > 0 {
		cp := subs[0]
		decodeSubmissionItems(&cp)
		latest = &cp
	}

	return &AreaChecklistDailyResponse{
		Date:             dateKey,
		Stats:            stats,
		Items:            items,
		LatestSubmission: latest,
	}, nil
}

func (s *housekeepingService) GetAreaChecklistMonthly(monthKey string) (*AreaChecklistMonthlyResponse, error) {
	mk, firstOfMonth, err := normalizeMonthKey(monthKey)
	if err != nil {
		return nil, err
	}
	areas, err := s.GetChecklistAreas()
	if err != nil {
		return nil, err
	}
	checks, err := s.repo.GetAreaChecksByMonth(mk)
	if err != nil {
		return nil, err
	}

	daysInMonth := time.Date(firstOfMonth.Year(), firstOfMonth.Month()+1, 0, 0, 0, 0, 0, wibLocation()).Day()
	now := time.Now().In(wibLocation())
	elapsedDays := 0
	if firstOfMonth.Year() == now.Year() && firstOfMonth.Month() == now.Month() {
		elapsedDays = now.Day()
	} else if firstOfMonth.Before(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, wibLocation())) {
		elapsedDays = daysInMonth
	}

	byAreaDay := make(map[string]map[string]HousekeepingAreaCheck)
	for _, c := range checks {
		if len(c.CheckDate) < 10 {
			continue
		}
		dayKey := c.CheckDate[8:10]
		if _, ok := byAreaDay[c.AreaId]; !ok {
			byAreaDay[c.AreaId] = make(map[string]HousekeepingAreaCheck)
		}
		byAreaDay[c.AreaId][dayKey] = c
	}

	rows := make([]AreaChecklistMonthlyRow, 0, len(areas))
	monthDone := 0
	for _, area := range areas {
		entries := byAreaDay[area.Id]
		if entries == nil {
			entries = make(map[string]HousekeepingAreaCheck)
		}
		for d := 1; d <= elapsedDays; d++ {
			dk := fmt.Sprintf("%02d", d)
			if e, ok := entries[dk]; ok && e.Status == AreaCheckStatusDone {
				monthDone++
			}
		}
		rows = append(rows, AreaChecklistMonthlyRow{
			Area:    area,
			Entries: entries,
		})
	}

	targetCells := elapsedDays * len(areas)
	monthPct := 0
	if targetCells > 0 {
		monthPct = (monthDone * 100) / targetCells
	}

	return &AreaChecklistMonthlyResponse{
		Month:       mk,
		DaysInMonth: daysInMonth,
		TotalAreas:  len(areas),
		MonthDone:   monthDone,
		TargetCells: targetCells,
		MonthPct:    monthPct,
		Rows:        rows,
	}, nil
}

func (s *housekeepingService) UpsertAreaCheck(callerUserId, callerRole, callerName string, req *UpsertAreaCheckRequest) (*HousekeepingAreaCheck, error) {
	if req == nil || strings.TrimSpace(req.AreaId) == "" {
		return nil, errors.New("area_id is required")
	}
	dateKey, err := normalizeDateISO(req.CheckDate)
	if err != nil {
		return nil, err
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != AreaCheckStatusDone && status != AreaCheckStatusIssue && status != AreaCheckStatusPending {
		return nil, errors.New("status must be 'done', 'issue', or 'pending'")
	}

	area, err := s.repo.GetAreaByIdOrCode(strings.TrimSpace(req.AreaId))
	if err != nil {
		return nil, err
	}
	if status == AreaCheckStatusPending {
		if err := s.repo.DeleteAreaCheck(area.Id, dateKey); err != nil {
			return nil, err
		}
		return &HousekeepingAreaCheck{
			AreaId:    area.Id,
			AreaCode:  area.Code,
			CheckDate: dateKey,
			Status:    AreaCheckStatusPending,
		}, nil
	}

	var severityPtr *string
	if status == AreaCheckStatusIssue {
		sev := strings.ToLower(strings.TrimSpace(req.Severity))
		if sev != "low" && sev != "medium" && sev != "urgent" {
			sev = "medium"
		}
		severityPtr = &sev
	}

	checkedBy := strings.TrimSpace(req.CheckedBy)
	if checkedBy == "" {
		checkedBy = strings.TrimSpace(callerName)
	}
	if checkedBy == "" {
		checkedBy = strings.TrimSpace(callerUserId)
	}
	now := time.Now()
	check := &HousekeepingAreaCheck{
		Id:              uuid.NewString(),
		AreaId:          area.Id,
		AreaCode:        area.Code,
		CheckDate:       dateKey,
		Status:          status,
		Note:            strings.TrimSpace(req.Note),
		Severity:        severityPtr,
		CheckedByUserId: strPtrIfNotEmpty(callerUserId),
		CheckedBy:       checkedBy,
		CheckedByRole:   strings.TrimSpace(callerRole),
		Shift:           strings.TrimSpace(req.Shift),
		CheckedAt:       &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.UpsertAreaCheck(check); err != nil {
		return nil, err
	}
	return check, nil
}

func (s *housekeepingService) DeleteAreaCheck(areaId, dateISO string) error {
	dateKey, err := normalizeDateISO(dateISO)
	if err != nil {
		return err
	}
	if strings.TrimSpace(areaId) == "" {
		return errors.New("area_id is required")
	}
	return s.repo.DeleteAreaCheck(strings.TrimSpace(areaId), dateKey)
}

func (s *housekeepingService) MarkRemainingAreasDone(callerUserId, callerRole, callerName string, req *MarkRemainingDoneRequest) (*AreaChecklistDailyResponse, error) {
	dateRaw := ""
	shift := ""
	checkedBy := ""
	if req != nil {
		dateRaw = req.CheckDate
		shift = req.Shift
		checkedBy = req.CheckedBy
	}
	dateKey, err := normalizeDateISO(dateRaw)
	if err != nil {
		return nil, err
	}
	areas, err := s.GetChecklistAreas()
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.GetAreaChecksByDate(dateKey)
	if err != nil {
		return nil, err
	}
	checked := make(map[string]bool, len(existing))
	for _, e := range existing {
		checked[e.AreaId] = true
	}

	name := strings.TrimSpace(checkedBy)
	if name == "" {
		name = strings.TrimSpace(callerName)
	}
	if name == "" {
		name = strings.TrimSpace(callerUserId)
	}
	now := time.Now()
	for _, area := range areas {
		if checked[area.Id] {
			continue
		}
		_ = s.repo.UpsertAreaCheck(&HousekeepingAreaCheck{
			Id:              uuid.NewString(),
			AreaId:          area.Id,
			AreaCode:        area.Code,
			CheckDate:       dateKey,
			Status:          AreaCheckStatusDone,
			CheckedByUserId: strPtrIfNotEmpty(callerUserId),
			CheckedBy:       name,
			CheckedByRole:   strings.TrimSpace(callerRole),
			Shift:           strings.TrimSpace(shift),
			CheckedAt:       &now,
			CreatedAt:       now,
			UpdatedAt:       now,
		})
	}
	return s.GetAreaChecklistDaily(dateKey)
}

func (s *housekeepingService) GetAreaSubmissions(dateKey, monthKey string) ([]HousekeepingAreaSubmission, error) {
	list, err := s.repo.GetAreaSubmissions(dateKey, monthKey)
	if err != nil {
		return nil, err
	}
	for i := range list {
		decodeSubmissionItems(&list[i])
	}
	return list, nil
}

func (s *housekeepingService) CreateAreaSubmission(callerUserId, callerRole, callerName string, req *CreateAreaSubmissionRequest) (*HousekeepingAreaSubmission, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	dateKey, err := normalizeDateISO(req.DateKey)
	if err != nil {
		return nil, err
	}
	daily, err := s.GetAreaChecklistDaily(dateKey)
	if err != nil {
		return nil, err
	}
	if daily.Stats.Done+daily.Stats.Issue == 0 {
		return nil, errors.New("check or flag at least 1 area before submitting")
	}

	recipient := strings.ToLower(strings.TrimSpace(req.Recipient))
	if recipient != "supervisor" && recipient != "manager" && recipient != "both" {
		recipient = "supervisor"
	}
	submittedBy := strings.TrimSpace(req.SubmittedBy)
	if submittedBy == "" {
		submittedBy = strings.TrimSpace(callerName)
	}
	if submittedBy == "" {
		submittedBy = strings.TrimSpace(callerUserId)
	}

	snapshots := make([]AreaSubmissionItemSnapshot, 0, len(daily.Items))
	for _, item := range daily.Items {
		snap := AreaSubmissionItemSnapshot{
			AreaId:   item.Area.Id,
			AreaCode: item.Area.Code,
			Label:    item.Area.Label,
			Status:   AreaCheckStatusPending,
		}
		if item.Entry != nil {
			snap.Status = item.Entry.Status
			snap.Note = item.Entry.Note
			snap.Severity = item.Entry.Severity
			snap.CheckedBy = item.Entry.CheckedBy
			if item.Entry.CheckedAt != nil {
				snap.CheckedAt = item.Entry.CheckedAt.Format(time.RFC3339)
			}
		}
		snapshots = append(snapshots, snap)
	}
	itemsJSON, _ := json.Marshal(snapshots)
	now := time.Now()
	sub := &HousekeepingAreaSubmission{
		Id:                uuid.NewString(),
		DateKey:           dateKey,
		SubmittedByUserId: strPtrIfNotEmpty(callerUserId),
		SubmittedBy:       submittedBy,
		Role:              strings.TrimSpace(callerRole),
		Shift:             strings.TrimSpace(req.Shift),
		Recipient:         recipient,
		Note:              strings.TrimSpace(req.Note),
		TotalAreas:        daily.Stats.Total,
		DoneCount:         daily.Stats.Done,
		IssueCount:        daily.Stats.Issue,
		PendingCount:      daily.Stats.Pending,
		ItemsJSON:         string(itemsJSON),
		Items:             snapshots,
		SubmittedAt:       now,
		CreatedAt:         now,
	}
	if err := s.repo.CreateAreaSubmission(sub); err != nil {
		return nil, err
	}
	return sub, nil
}
