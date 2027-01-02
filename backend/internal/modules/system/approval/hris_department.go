package approval

import (
	"citramascoweb-backend/config"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// fetchCallerDepartment queries HRIS /api/auth/me using the caller's verified Bearer token
// to retrieve their department_id and department name. Fails gracefully if HRIS is unreachable.
func fetchCallerDepartment(token string) (deptId, deptName, userName string) {
	if strings.TrimSpace(token) == "" {
		return "", "", ""
	}

	baseURL := config.Config("EXTERNAL_AUTH_URL")
	if baseURL == "" {
		baseURL = "https://api-hr.lnginternasional.com"
	}
	endpoint := fmt.Sprintf("%s/api/auth/me", strings.TrimRight(baseURL, "/"))

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", ""
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 CitramascoBackend/1.0")

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		Timeout: 8 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return "", "", ""
	}
	defer resp.Body.Close()

	var meResp struct {
		Data struct {
			Name     string `json:"name"`
			Username string `json:"username"`
			Employee *struct {
				Name         string  `json:"name"`
				DepartmentId *string `json:"department_id"`
				Department   *struct {
					Id   string `json:"id"`
					Name string `json:"name"`
				} `json:"department"`
			} `json:"employee"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meResp); err != nil {
		return "", "", ""
	}

	userName = strings.TrimSpace(meResp.Data.Name)
	if meResp.Data.Employee != nil {
		if userName == "" {
			userName = strings.TrimSpace(meResp.Data.Employee.Name)
		}
		if meResp.Data.Employee.DepartmentId != nil {
			deptId = strings.TrimSpace(*meResp.Data.Employee.DepartmentId)
		}
		if meResp.Data.Employee.Department != nil {
			if deptId == "" {
				deptId = strings.TrimSpace(meResp.Data.Employee.Department.Id)
			}
			deptName = strings.TrimSpace(meResp.Data.Employee.Department.Name)
		}
	}
	if userName == "" {
		userName = strings.TrimSpace(meResp.Data.Username)
	}
	return deptId, deptName, userName
}
