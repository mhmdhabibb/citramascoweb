package auth

import (
	"citramascoweb-backend/config"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// checkShiftAccess verifies whether user is permitted to access the system at the current
// WIB time based on their HRIS shift roster (with a 30-minute tolerance window).
// It bypasses validation when BYPASS_SHIFT_CHECK is "true", for admin/manager roles, or
// when no employee ID, roster entry, or active working shift exists for today.
func (s *authService) checkShiftAccess(token string, user *ExternalUser, roleSlug string) error {
	if config.Config("BYPASS_SHIFT_CHECK") == "true" {
		return nil
	}
	if roleSlug == "admin" || roleSlug == "manager" {
		return nil
	}

	empId := ""
	if user.EmployeeId != nil && *user.EmployeeId != "" {
		empId = *user.EmployeeId
	} else if user.Employee != nil && user.Employee.Id != "" {
		empId = user.Employee.Id
	}
	// No linked HR employee record means there is no shift to validate against.
	// Allow access so users without shift data are not locked out.
	if empId == "" {
		return nil
	}

	loc := time.FixedZone("WIB", 7*3600)
	now := time.Now().In(loc)
	todayStr := now.Format("2006-01-02")

	endpoint := fmt.Sprintf("%s/api/shift-roster/?start_date=%s&end_date=%s", s.getExternalBaseURL(), todayStr, todayStr)
	httpReq, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("gagal membuat request validasi shift: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 CitramascoBackend/1.0")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("gagal menghubungkan ke layanan shift HRIS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("gagal memvalidasi jadwal shift dari HRIS")
	}

	var rosterResp ExternalRosterResponse
	if err := json.NewDecoder(resp.Body).Decode(&rosterResp); err != nil {
		return fmt.Errorf("format data shift tidak valid: %w", err)
	}

	var userRoster *ExternalShiftRoster
	for i := range rosterResp.Data.Data {
		if rosterResp.Data.Data[i].EmployeeId == empId {
			userRoster = &rosterResp.Data.Data[i]
			break
		}
	}
	// No roster entry for today means no shift is assigned — allow access.
	if userRoster == nil {
		return nil
	}
	// Day off / no concrete shift details means there is no working shift to enforce.
	if userRoster.IsDayOff || userRoster.ShiftMaster == nil {
		return nil
	}

	startParts := strings.Split(userRoster.ShiftMaster.StartTime, ":")
	endParts := strings.Split(userRoster.ShiftMaster.EndTime, ":")
	if len(startParts) >= 2 && len(endParts) >= 2 {
		startHour, _ := strconv.Atoi(startParts[0])
		startMin, _ := strconv.Atoi(startParts[1])
		endHour, _ := strconv.Atoi(endParts[0])
		endMin, _ := strconv.Atoi(endParts[1])

		shiftStart := time.Date(now.Year(), now.Month(), now.Day(), startHour, startMin, 0, 0, loc)
		shiftEnd := time.Date(now.Year(), now.Month(), now.Day(), endHour, endMin, 0, 0, loc)

		if userRoster.ShiftMaster.IsOvernight || shiftEnd.Before(shiftStart) {
			if now.Hour() < endHour || (now.Hour() == endHour && now.Minute() <= endMin) {
				shiftStart = shiftStart.AddDate(0, 0, -1)
			} else {
				shiftEnd = shiftEnd.AddDate(0, 0, 1)
			}
		}

		// 30-minute tolerance before and after shift
		if now.Before(shiftStart.Add(-30*time.Minute)) || now.After(shiftEnd.Add(30*time.Minute)) {
			return fmt.Errorf("akses ditolak: Anda berada di luar jam shift kerja Anda (%s: %s - %s). Web otomatis terkunci", userRoster.ShiftMaster.Name, userRoster.ShiftMaster.StartTime, userRoster.ShiftMaster.EndTime)
		}
	}

	return nil
}
