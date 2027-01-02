package rbac

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type RbacService interface {
	// Roles
	GetAllRoles() ([]Role, error)
	GetRoleById(id string) (*Role, error)
	CreateRole(req *dto.CreateRoleRequest) (*Role, error)
	UpdateRole(id string, req *dto.UpdateRoleRequest) (*Role, error)
	DeleteRole(id string) error
	SyncRolePermissions(roleId string, req *dto.SyncRolePermissionsRequest) error

	// Permissions
	GetAllPermissions(module string) ([]Permission, error)
	GetPermissionById(id string) (*Permission, error)
	CreatePermission(req *dto.CreatePermissionRequest) (*Permission, error)
	UpdatePermission(id string, req *dto.UpdatePermissionRequest) (*Permission, error)
	DeletePermission(id string) error
	GetModules() ([]string, error)

	// User Roles
	GetUserRoles(userId string) ([]UserRole, error)
	GetUsersByRole(roleId string) ([]UserRole, error)
	AssignUserRole(req *dto.AssignUserRoleRequest, assignedBy string) error
	RevokeUserRole(req *dto.RevokeUserRoleRequest) error
	GetUserPermissions(userId string) ([]Permission, error)
}

type rbacService struct {
	repo RbacRepository
}

// NewRbacService creates a new RbacService backed by the provided RbacRepository.
func NewRbacService(repo RbacRepository) RbacService {
	return &rbacService{repo: repo}
}

// GetAllRoles retrieves all roles from the repository.
func (s *rbacService) GetAllRoles() ([]Role, error) {
	return s.repo.FindAllRoles()
}

// GetRoleById retrieves a role by id, returning an error if it does not exist.
func (s *rbacService) GetRoleById(id string) (*Role, error) {
	role, err := s.repo.FindRoleById(id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, errors.New("role not found")
	}
	return role, nil
}

// CreateRole normalizes the slug and name, checks for duplicate slugs, creates the role,
// optionally syncs initial permissions, and returns the reloaded role.
func (s *rbacService) CreateRole(req *dto.CreateRoleRequest) (*Role, error) {
	slug := strings.TrimSpace(strings.ToLower(req.Slug))
	existing, err := s.repo.FindRoleBySlug(slug)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("role with this slug already exists")
	}

	role := &Role{
		Id:          uuid.New().String(),
		Name:        strings.TrimSpace(req.Name),
		Slug:        slug,
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.CreateRole(role); err != nil {
		return nil, err
	}
	if len(req.PermissionIds) > 0 {
		if err := s.repo.SyncRolePermissions(role.Id, req.PermissionIds); err != nil {
			return nil, err
		}
	}
	return s.repo.FindRoleById(role.Id)
}

// UpdateRole validates that the role exists and any changed slug is unique, updates the
// role fields, optionally resyncs permissions when non-nil, and returns the reloaded role.
func (s *rbacService) UpdateRole(id string, req *dto.UpdateRoleRequest) (*Role, error) {
	role, err := s.repo.FindRoleById(id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, errors.New("role not found")
	}

	updated := &Role{
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
	}
	if req.Slug != "" {
		newSlug := strings.TrimSpace(strings.ToLower(req.Slug))
		if newSlug != role.Slug {
			existing, err := s.repo.FindRoleBySlug(newSlug)
			if err != nil {
				return nil, err
			}
			if existing != nil && existing.Id != id {
				return nil, errors.New("role with this slug already exists")
			}
			updated.Slug = newSlug
		}
	}

	if err := s.repo.UpdateRole(id, updated); err != nil {
		return nil, err
	}
	if req.PermissionIds != nil {
		if err := s.repo.SyncRolePermissions(id, req.PermissionIds); err != nil {
			return nil, err
		}
	}
	return s.repo.FindRoleById(id)
}

// DeleteRole verifies the role exists before deleting it via the repository.
func (s *rbacService) DeleteRole(id string) error {
	role, err := s.repo.FindRoleById(id)
	if err != nil {
		return err
	}
	if role == nil {
		return errors.New("role not found")
	}
	return s.repo.DeleteRole(id)
}

// SyncRolePermissions verifies the role exists and replaces its assigned permission IDs.
func (s *rbacService) SyncRolePermissions(roleId string, req *dto.SyncRolePermissionsRequest) error {
	role, err := s.repo.FindRoleById(roleId)
	if err != nil {
		return err
	}
	if role == nil {
		return errors.New("role not found")
	}
	return s.repo.SyncRolePermissions(roleId, req.PermissionIds)
}
