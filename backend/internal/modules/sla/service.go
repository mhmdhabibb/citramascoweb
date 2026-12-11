package sla

import (
	"time"

	"github.com/google/uuid"
)

type SLAService interface {
	GetPolicies() ([]SLAPolicy, error)
	GetPolicyById(id string) (*SLAPolicy, error)
	CreatePolicy(req *CreateSLAPolicyRequest) (*SLAPolicy, error)
	UpdatePolicy(id string, req *UpdateSLAPolicyRequest) (*SLAPolicy, error)
	DeletePolicy(id string) error

	GetTasks(status, taskType, assignedTo string, page, limit int) ([]OperationalTask, int64, error)
	GetTaskById(id string) (*OperationalTask, error)
	CreateTask(userId string, req *CreateOperationalTaskRequest) (*OperationalTask, error)
	AssignTask(taskId string, req *AssignTaskRequest) (*OperationalTask, error)
	UpdateTaskStatus(taskId string, req *UpdateTaskStatusRequest) (*OperationalTask, error)

	GetDailyPerformance(startDate, endDate string) ([]StaffSLAPerformanceDaily, error)
}

type slaService struct {
	repo SLARepository
}

func NewSLAService(repo SLARepository) SLAService {
	return &slaService{repo: repo}
}

func (s *slaService) GetPolicies() ([]SLAPolicy, error) {
	return s.repo.FindPolicies()
}

func (s *slaService) GetPolicyById(id string) (*SLAPolicy, error) {
	return s.repo.FindPolicyById(id)
}

func (s *slaService) CreatePolicy(req *CreateSLAPolicyRequest) (*SLAPolicy, error) {
	p := &SLAPolicy{
		Id:                      uuid.New().String(),
		Name:                    req.Name,
		Category:                req.Category,
		Priority:                req.Priority,
		TargetResponseMinutes:   req.TargetResponseMinutes,
		TargetResolutionMinutes: req.TargetResolutionMinutes,
		IsActive:                req.IsActive,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}
	if err := s.repo.CreatePolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *slaService) UpdatePolicy(id string, req *UpdateSLAPolicyRequest) (*SLAPolicy, error) {
	p, err := s.repo.FindPolicyById(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Category != "" {
		p.Category = req.Category
	}
	if req.Priority != "" {
		p.Priority = req.Priority
	}
	if req.TargetResponseMinutes > 0 {
		p.TargetResponseMinutes = req.TargetResponseMinutes
	}
	if req.TargetResolutionMinutes > 0 {
		p.TargetResolutionMinutes = req.TargetResolutionMinutes
	}
	p.IsActive = req.IsActive
	p.UpdatedAt = time.Now()
	if err := s.repo.UpdatePolicy(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *slaService) DeletePolicy(id string) error {
	return s.repo.DeletePolicy(id)
}

