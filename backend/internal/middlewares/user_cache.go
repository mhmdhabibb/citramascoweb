package middlewares

import (
	"citramascoweb-backend/config"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	userProfileCacheTTL     = 15 * time.Minute
	userProfileNegativeTTL  = 2 * time.Minute
	hrisProfileFetchTimeout = 3 * time.Second
)

// UserProfile caches non-authorization display attributes resolved from the external HRIS.
// Role/permission checks are never cached here.
type UserProfile struct {
	Name     string
	Username string
	Email    string
}

type cachedUserProfile struct {
	profile   UserProfile
	found     bool
	expiresAt time.Time
}

var (
	userProfileCache sync.Map // map[string]cachedUserProfile
	hrisHTTPClient   = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		Timeout: hrisProfileFetchTimeout,
	}
)

// SetCachedUserProfile stores a user's display profile in the in-memory cache.
func SetCachedUserProfile(userId string, profile UserProfile) {
	uid := strings.TrimSpace(userId)
	if uid == "" {
		return
	}
	profile.Name = strings.TrimSpace(profile.Name)
	profile.Username = strings.TrimSpace(profile.Username)
	profile.Email = strings.TrimSpace(profile.Email)
	if profile.Name == "" {
		profile.Name = profile.Username
	}
	if profile.Name == "" {
		profile.Name = profile.Email
	}
	if profile.Name == "" && profile.Username == "" && profile.Email == "" {
		return
	}
	userProfileCache.Store(uid, cachedUserProfile{
		profile:   profile,
		found:     true,
		expiresAt: time.Now().Add(userProfileCacheTTL),
	})
}

// ClearUserProfileCache removes cached entries (used by tests or forced refreshes).
func ClearUserProfileCache() {
	userProfileCache.Range(func(key, _ interface{}) bool {
		userProfileCache.Delete(key)
		return true
	})
}

func getCachedUserProfile(userId string) (UserProfile, bool, bool) {
	uid := strings.TrimSpace(userId)
	if uid == "" {
		return UserProfile{}, false, false
	}
	raw, ok := userProfileCache.Load(uid)
	if !ok {
		return UserProfile{}, false, false
	}
	entry, ok := raw.(cachedUserProfile)
	if !ok || time.Now().After(entry.expiresAt) {
		userProfileCache.Delete(uid)
		return UserProfile{}, false, false
	}
	return entry.profile, entry.found, true
}

func setNegativeUserProfileCache(userId string) {
	uid := strings.TrimSpace(userId)
	if uid == "" {
		return
	}
	userProfileCache.Store(uid, cachedUserProfile{
		found:     false,
		expiresAt: time.Now().Add(userProfileNegativeTTL),
	})
}

func fetchExternalUserProfile(expectedUserId, token string) (UserProfile, bool) {
	token = strings.TrimSpace(token)
	if expectedUserId == "" || token == "" {
		return UserProfile{}, false
	}
	baseURL := strings.TrimRight(strings.TrimSpace(config.Config("EXTERNAL_AUTH_URL")), "/")
	if baseURL == "" {
		baseURL = "https://api-hr.lnginternasional.com"
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/auth/me", nil)
	if err != nil {
		return UserProfile{}, false
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := hrisHTTPClient.Do(req)
	if err != nil {
		return UserProfile{}, false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return UserProfile{}, false
	}

	var meResp struct {
		Data struct {
			Id       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
			Email    string `json:"email"`
			Employee *struct {
				Name string `json:"name"`
			} `json:"employee"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meResp); err != nil {
		return UserProfile{}, false
	}
	if meResp.Data.Id == "" || meResp.Data.Id != expectedUserId {
		return UserProfile{}, false
	}

	name := strings.TrimSpace(meResp.Data.Name)
	if name == "" && meResp.Data.Employee != nil {
		name = strings.TrimSpace(meResp.Data.Employee.Name)
	}
	username := strings.TrimSpace(meResp.Data.Username)
	email := strings.TrimSpace(meResp.Data.Email)
	if name == "" {
		name = username
	}
	if name == "" {
		name = email
	}
	if name == "" {
		return UserProfile{}, false
	}

	return UserProfile{
		Name:     name,
		Username: username,
		Email:    email,
	}, true
}
