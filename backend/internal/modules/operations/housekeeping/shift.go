package housekeeping

import (
	"citramascoweb-backend/config"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// wibLocation returns the Asia/Jakarta timezone location, falling back to a fixed UTC+7 zone.
func wibLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// IsWithinShiftWindow checks whether targetTime falls within [startTime, endTime] with +/- toleranceMinutes.
// Supports overnight shifts (when isOvernight is true or endTime < startTime).
func IsWithinShiftWindow(targetTime time.Time, startTime, endTime string, isOvernight bool, toleranceMinutes int) bool {
	startParts := strings.Split(strings.TrimSpace(startTime), ":")
	endParts := strings.Split(strings.TrimSpace(endTime), ":")
	if len(startParts) < 2 || len(endParts) < 2 {
		return false
	}

	startHour, err1 := strconv.Atoi(strings.TrimSpace(startParts[0]))
	startMin, err2 := strconv.Atoi(strings.TrimSpace(startParts[1]))
	endHour, err3 := strconv.Atoi(strings.TrimSpace(endParts[0]))
	endMin, err4 := strconv.Atoi(strings.TrimSpace(endParts[1]))
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return false
	}

	loc := targetTime.Location()
	shiftStart := time.Date(targetTime.Year(), targetTime.Month(), targetTime.Day(), startHour, startMin, 0, 0, loc)
	shiftEnd := time.Date(targetTime.Year(), targetTime.Month(), targetTime.Day(), endHour, endMin, 0, 0, loc)

	if isOvernight || shiftEnd.Before(shiftStart) {
		if targetTime.Hour() < endHour || (targetTime.Hour() == endHour && targetTime.Minute() <= endMin) {
			shiftStart = shiftStart.AddDate(0, 0, -1)
		} else {
			shiftEnd = shiftEnd.AddDate(0, 0, 1)
		}
	}

	allowedStart := shiftStart.Add(-time.Duration(toleranceMinutes) * time.Minute)
	allowedEnd := shiftEnd.Add(time.Duration(toleranceMinutes) * time.Minute)
	return !targetTime.Before(allowedStart) && !targetTime.After(allowedEnd)
}

type hrisShiftMaster struct {
	Id          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	IsOvernight bool   `json:"is_overnight"`
}

type hrisEmployeeInfo struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	UserId     string `json:"user_id"`
	Department *struct {
		Id   string `json:"id"`
		Name string `json:"name"`
	} `json:"department"`
	Position *struct {
		Id   string `json:"id"`
		Name string `json:"name"`
	} `json:"position"`
}

type hrisShiftRoster struct {
	Id            string            `json:"id"`
	EmployeeId    string            `json:"employee_id"`
	UserId        string            `json:"user_id"`
	Date          string            `json:"date"`
	IsDayOff      bool              `json:"is_day_off"`
	ShiftMasterId *string           `json:"shift_master_id"`
	ShiftMaster   *hrisShiftMaster  `json:"shift_master"`
	Employee      *hrisEmployeeInfo `json:"employee"`
}

type hrisRosterResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Data []hrisShiftRoster `json:"data"`
	} `json:"data"`
}

// isHousekeepingRosterEntry reports whether an HRIS shift roster entry belongs to housekeeping or has no department/position metadata.
func isHousekeepingRosterEntry(item hrisShiftRoster) bool {
	if item.Employee == nil {
		return true
	}
	dept := ""
	pos := ""
	if item.Employee.Department != nil {
		dept = strings.ToLower(item.Employee.Department.Name)
	}
	if item.Employee.Position != nil {
		pos = strings.ToLower(item.Employee.Position.Name)
	}
	if dept == "" && pos == "" {
		return true
	}
	combined := dept + " " + pos
	return strings.Contains(combined, "housekeep") ||
		strings.Contains(combined, "house keep") ||
		strings.Contains(combined, "clean") ||
		strings.Contains(combined, "room attendant") ||
		strings.Contains(combined, "hk")
}

// fetchHRISShiftRoster queries HRIS shift-roster for dateStr and returns entries keyed by employee_id and user_id.
// Fails gracefully by returning an empty map if token is missing or HRIS is unavailable.
func fetchHRISShiftRoster(token, dateStr string) map[string]hrisShiftRoster {
	result := make(map[string]hrisShiftRoster)
	if strings.TrimSpace(token) == "" {
		return result
	}

	baseURL := config.Config("EXTERNAL_AUTH_URL")
	if baseURL == "" {
		baseURL = "https://api-hr.lnginternasional.com"
	}
	endpoint := fmt.Sprintf("%s/api/shift-roster/?start_date=%s&end_date=%s", strings.TrimRight(baseURL, "/"), dateStr, dateStr)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return result
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 CitramascoBackend/1.0")

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result
	}

	var parsed hrisRosterResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return result
	}

	for _, entry := range parsed.Data.Data {
		if !isHousekeepingRosterEntry(entry) {
			continue
		}
		if entry.EmployeeId != "" {
			result[entry.EmployeeId] = entry
		}
		if entry.UserId != "" {
			result[entry.UserId] = entry
		}
		if entry.Employee != nil && entry.Employee.UserId != "" {
			result[entry.Employee.UserId] = entry
		}
	}
	return result
}
