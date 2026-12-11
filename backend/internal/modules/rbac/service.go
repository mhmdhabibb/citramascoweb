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

func NewRbacService(repo RbacRepository) RbacService {
	return &rbacService{repo: repo}
}

func (s *rbacService) GetAllRoles() ([]Role, error) {
	return s.repo.FindAllRoles()
}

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
