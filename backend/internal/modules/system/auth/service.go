package auth

import (
	"bytes"
	"citramascoweb-backend/config"
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/rbac"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AuthService interface {
	SignIn(req *SignInRequest) (*SignInResponse, error)
	GetProfile(userId string, token string) (*SignInResponse, error)
}

type authService struct {
	db         *gorm.DB
	httpClient *http.Client
}

// NewAuthService creates a new AuthService using the given GORM database handle
// and an HTTP client configured with a 15-second timeout and TLS verification skipped.
func NewAuthService(db *gorm.DB) AuthService {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	return &authService{
		db: db,
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   15 * time.Second,
		},
	}
}

// getExternalBaseURL returns the trimmed base URL for the external HRIS auth API
// from EXTERNAL_AUTH_URL, defaulting to https://api-hr.lnginternasional.com.
func (s *authService) getExternalBaseURL() string {
	url := config.Config("EXTERNAL_AUTH_URL")
	if url == "" {
		url = "https://api-hr.lnginternasional.com"
	}
	return strings.TrimRight(url, "/")
}

// extractDepartmentAndPosition safely reads the department and position names
// from an ExternalUser's nested Employee record, returning empty strings if missing.
func extractDepartmentAndPosition(user *ExternalUser) (deptName, posName string) {
	if user == nil || user.Employee == nil {
		return "", ""
	}
	if user.Employee.Department != nil {
		deptName = user.Employee.Department.Name
	}
	if user.Employee.Position != nil {
		posName = user.Employee.Position.Name
	}
	return deptName, posName
}

// fetchUserPermissions queries distinct non-deleted permission names assigned to
// userId via the user_roles and role_permissions join tables.
func (s *authService) fetchUserPermissions(userId string) []string {
	var permissions []string
	s.db.Table("permissions").
		Distinct("permissions.name").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND permissions.deleted_at IS NULL", userId).
		Pluck("permissions.name", &permissions)
	return permissions
}

func extractUserDisplayProfile(user *ExternalUser) middlewares.UserProfile {
	if user == nil {
		return middlewares.UserProfile{}
	}
	name := strings.TrimSpace(user.Name)
	if name == "" && user.Employee != nil {
		name = strings.TrimSpace(user.Employee.Name)
	}
	username := strings.TrimSpace(user.Username)
	email := strings.TrimSpace(user.Email)
	if name == "" {
		name = username
	}
	if name == "" {
		name = email
	}
	return middlewares.UserProfile{
		Name:     name,
		Username: username,
		Email:    email,
	}
}

func (s *authService) syncUserProfile(user *ExternalUser) {
	if user == nil || strings.TrimSpace(user.Id) == "" {
		return
	}
	profile := extractUserDisplayProfile(user)
	middlewares.SetCachedUserProfile(user.Id, profile)
	if s.db != nil && profile.Name != "" {
		_ = s.db.Table("user_roles").
			Where("user_id = ?", user.Id).
			Updates(map[string]interface{}{
				"user_name":     profile.Name,
				"user_username": profile.Username,
				"user_email":    profile.Email,
			}).Error
	}
}

// SignIn authenticates req against the external HRIS sign-in endpoint, auto-assigns
// or upgrades the user's local RBAC role based on department/position mapping, enforces
// shift access rules, and returns a SignInResponse containing tokens, role, and permissions.
func (s *authService) SignIn(req *SignInRequest) (*SignInResponse, error) {
	requestBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/api/auth/sign-in", s.getExternalBaseURL())
	httpReq, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) CitramascoBackend/1.0")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth server: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read auth server response: %w", err)
	}
	if strings.HasPrefix(strings.TrimSpace(string(bodyBytes)), "<") {
		return nil, fmt.Errorf("auth server returned HTML page (HTTP %d). Make sure EXTERNAL_AUTH_URL points to https://api-hr.lnginternasional.com", resp.StatusCode)
	}

	var authResp ExternalAuthResponse
	if err := json.Unmarshal(bodyBytes, &authResp); err != nil {
		return nil, fmt.Errorf("invalid response from auth server: %w", err)
	}
	if resp.StatusCode != http.StatusOK || authResp.Data == nil {
		errMsg := authResp.Error
		if errMsg == "" {
			errMsg = authResp.Message
		}
		if errMsg == "" {
			errMsg = "Invalid username or password"
		}
		return nil, errors.New(errMsg)
	}

	user := authResp.Data.User
	profile := extractUserDisplayProfile(&user)
	citramascoRole := ""
	mappedSlug := mapDepartmentAndPositionToRole(&user)

	var userRole rbac.UserRole
	err = s.db.Preload("Role").Where("user_id = ?", user.Id).First(&userRole).Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		var targetRole rbac.Role
		if err := s.db.Where("slug = ?", mappedSlug).First(&targetRole).Error; err == nil {
			assignedBy := "auto-hr-mapping"
			s.db.Create(&rbac.UserRole{
				UserId:       user.Id,
				RoleId:       targetRole.Id,
				UserName:     profile.Name,
				UserUsername: profile.Username,
				UserEmail:    profile.Email,
				AssignedBy:   &assignedBy,
				AssignedAt:   time.Now(),
			})
			citramascoRole = targetRole.Slug
		}
	} else if err == nil && userRole.Role != nil {
		citramascoRole = userRole.Role.Slug
		if (mappedSlug == "admin" || mappedSlug == "manager") && citramascoRole != mappedSlug {
			var upgradedRole rbac.Role
			if err := s.db.Where("slug = ?", mappedSlug).First(&upgradedRole).Error; err == nil {
				s.db.Model(&userRole).Update("role_id", upgradedRole.Id)
				citramascoRole = upgradedRole.Slug
			}
		}
	}
	s.syncUserProfile(&user)

	if err := s.checkShiftAccess(authResp.Data.AccessToken, &user, citramascoRole); err != nil {
		return nil, err
	}

	deptName, posName := extractDepartmentAndPosition(&user)
	return &SignInResponse{
		AccessToken:    authResp.Data.AccessToken,
		RefreshToken:   authResp.Data.RefreshToken,
		User:           user,
		CitramascoRole: citramascoRole,
		Role:           citramascoRole,
		FirstName:      user.Name,
		Department:     deptName,
		Position:       posName,
		Permissions:    s.fetchUserPermissions(user.Id),
	}, nil
}

// GetProfile fetches the authenticated user's profile from the external HRIS /me endpoint
// using token, ensures their local RBAC role matches the mapped role when missing or
// elevated to admin/manager, verifies shift access, and returns the enriched SignInResponse.
func (s *authService) GetProfile(userId string, token string) (*SignInResponse, error) {
	endpoint := fmt.Sprintf("%s/api/auth/me", s.getExternalBaseURL())
	httpReq, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("failed to retrieve profile")
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to retrieve profile")
	}
	defer resp.Body.Close()

	var meResp struct {
		Data ExternalUser `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meResp); err != nil || meResp.Data.Id == "" {
		return nil, errors.New("failed to retrieve profile")
	}

	var roleSlug string
	s.db.Table("user_roles").
		Select("roles.slug").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND roles.deleted_at IS NULL", userId).
		Limit(1).
		Pluck("roles.slug", &roleSlug)

	profile := extractUserDisplayProfile(&meResp.Data)
	mappedSlug := mapDepartmentAndPositionToRole(&meResp.Data)
	if roleSlug == "" || ((mappedSlug == "admin" || mappedSlug == "manager") && roleSlug != mappedSlug) {
		var targetRole rbac.Role
		if err := s.db.Where("slug = ?", mappedSlug).First(&targetRole).Error; err == nil {
			var existingUserRole rbac.UserRole
			if err := s.db.Where("user_id = ?", userId).First(&existingUserRole).Error; err == nil {
				s.db.Model(&existingUserRole).Update("role_id", targetRole.Id)
			} else {
				assignedBy := "auto-hr-mapping"
				s.db.Create(&rbac.UserRole{
					UserId:       userId,
					RoleId:       targetRole.Id,
					UserName:     profile.Name,
					UserUsername: profile.Username,
					UserEmail:    profile.Email,
					AssignedBy:   &assignedBy,
					AssignedAt:   time.Now(),
				})
			}
			roleSlug = targetRole.Slug
		} else {
			roleSlug = mappedSlug
		}
	}
	s.syncUserProfile(&meResp.Data)

	if err := s.checkShiftAccess(token, &meResp.Data, roleSlug); err != nil {
		return nil, err
	}

	deptName, posName := extractDepartmentAndPosition(&meResp.Data)
	return &SignInResponse{
		AccessToken:    token,
		User:           meResp.Data,
		CitramascoRole: roleSlug,
		Role:           roleSlug,
		FirstName:      meResp.Data.Name,
		Department:     deptName,
		Position:       posName,
		Permissions:    s.fetchUserPermissions(userId),
	}, nil
}
