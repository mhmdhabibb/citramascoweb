package rbac

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GetAllPermissions retrieves permissions from the repository, optionally filtered by module.
func (s *rbacService) GetAllPermissions(module string) ([]Permission, error) {
	return s.repo.FindAllPermissions(module)
}

// GetPermissionById retrieves a permission by id, returning an error if not found.
func (s *rbacService) GetPermissionById(id string) (*Permission, error) {
	p, err := s.repo.FindPermissionById(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("permission not found")
	}
	return p, nil
}

// CreatePermission trims name and lowercases module, generates a UUID, persists the
// permission, and returns the created entity.
func (s *rbacService) CreatePermission(req *dto.CreatePermissionRequest) (*Permission, error) {
	permission := &Permission{
		Id:          uuid.New().String(),
		Name:        strings.TrimSpace(req.Name),
		Module:      strings.TrimSpace(strings.ToLower(req.Module)),
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.CreatePermission(permission); err != nil {
		return nil, err
	}
	return permission, nil
}

// UpdatePermission verifies the permission exists, updates its fields with normalized
// name/module values, and returns the reloaded permission.
func (s *rbacService) UpdatePermission(id string, req *dto.UpdatePermissionRequest) (*Permission, error) {
	p, err := s.repo.FindPermissionById(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("permission not found")
	}

	updated := &Permission{
		Name:        strings.TrimSpace(req.Name),
		Module:      strings.TrimSpace(strings.ToLower(req.Module)),
		Description: req.Description,
	}
	if err := s.repo.UpdatePermission(id, updated); err != nil {
		return nil, err
	}
	return s.repo.FindPermissionById(id)
}

// DeletePermission verifies the permission exists before deleting it via the repository.
func (s *rbacService) DeletePermission(id string) error {
	p, err := s.repo.FindPermissionById(id)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("permission not found")
	}
	return s.repo.DeletePermission(id)
}

// GetModules returns the distinct list of permission module names.
func (s *rbacService) GetModules() ([]string, error) {
	return s.repo.GetDistinctModules()
}

// GetUserRoles returns all role assignments for the specified userId.
func (s *rbacService) GetUserRoles(userId string) ([]UserRole, error) {
	return s.repo.FindUserRolesByUserId(userId)
}

// GetUsersByRole returns all user assignments for the specified roleId.
func (s *rbacService) GetUsersByRole(roleId string) ([]UserRole, error) {
	return s.repo.FindUsersByRoleId(roleId)
}

// AssignUserRole validates that req.RoleId exists, resolves the assigner from req.AssignedBy
// or assignedBy, and delegates upsert to the repository.
func (s *rbacService) AssignUserRole(req *dto.AssignUserRoleRequest, assignedBy string) error {
	role, err := s.repo.FindRoleById(req.RoleId)
	if err != nil {
		return err
	}
	if role == nil {
		return errors.New("role not found")
	}

	assigner := assignedBy
	if req.AssignedBy != nil && *req.AssignedBy != "" {
		assigner = *req.AssignedBy
	}
	var assignerPtr *string
	if assigner != "" {
		assignerPtr = &assigner
	}

	return s.repo.AssignUserRole(&UserRole{
		UserId:     req.UserId,
		RoleId:     req.RoleId,
		AssignedBy: assignerPtr,
		AssignedAt: time.Now(),
	})
}

// RevokeUserRole removes the role specified in req from req.UserId.
func (s *rbacService) RevokeUserRole(req *dto.RevokeUserRoleRequest) error {
	return s.repo.RevokeUserRole(req.UserId, req.RoleId)
}

// GetUserPermissions returns all distinct permissions granted to userId.
func (s *rbacService) GetUserPermissions(userId string) ([]Permission, error) {
	return s.repo.GetUserPermissions(userId)
}
