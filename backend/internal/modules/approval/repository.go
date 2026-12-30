package approval

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	// Workflows & Levels
	ListWorkflows(module, subModule string, activeOnly bool) ([]ApprovalWorkflow, error)
	GetWorkflowById(id string) (*ApprovalWorkflow, error)
	GetWorkflowByModule(module, subModule string) (*ApprovalWorkflow, error)
	CreateWorkflow(wf *ApprovalWorkflow) error
	UpdateWorkflow(wf *ApprovalWorkflow) error
	DeleteWorkflow(id string) error
	ReplaceWorkflowLevels(workflowId string, levels []ApprovalWorkflowLevel) error
	GetLevelById(workflowId, levelId string) (*ApprovalWorkflowLevel, error)
	CreateLevel(level *ApprovalWorkflowLevel) error
	UpdateLevel(level *ApprovalWorkflowLevel) error
	DeleteLevel(workflowId, levelId string) error

	// Runtime Approval Requests
	ListRequests(filter RequestFilter) ([]ApprovalRequest, error)
	ListPendingForApprover(caller CallerContext, isAdmin bool) ([]ApprovalRequest, error)
	GetRequestById(id string) (*ApprovalRequest, error)
	CountRequestsByDate(datePrefix string) (int64, error)
	CreateRequest(req *ApprovalRequest) error
	UpdateRequestAndSteps(req *ApprovalRequest, steps []ApprovalRequestStep) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func preloadOrderedLevels(db *gorm.DB) *gorm.DB {
	return db.Order("level ASC")
}

func preloadOrderedSteps(db *gorm.DB) *gorm.DB {
	return db.Order("level ASC")
}

func (r *repository) ListWorkflows(module, subModule string, activeOnly bool) ([]ApprovalWorkflow, error) {
	var list []ApprovalWorkflow
	q := r.db.Preload("Levels", preloadOrderedLevels)
	if mod := strings.ToLower(strings.TrimSpace(module)); mod != "" {
		q = q.Where("LOWER(module) = ?", mod)
	}
	if sub := strings.ToLower(strings.TrimSpace(subModule)); sub != "" {
		q = q.Where("LOWER(sub_module) = ?", sub)
	}
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Order("module ASC, sub_module ASC").Find(&list).Error
	return list, err
}

func (r *repository) GetWorkflowById(id string) (*ApprovalWorkflow, error) {
	var wf ApprovalWorkflow
	if err := r.db.Preload("Levels", preloadOrderedLevels).Where("id = ?", id).First(&wf).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("approval workflow not found")
		}
		return nil, err
	}
	return &wf, nil
}

func (r *repository) GetWorkflowByModule(module, subModule string) (*ApprovalWorkflow, error) {
	var wf ApprovalWorkflow
	if err := r.db.Preload("Levels", preloadOrderedLevels).
		Where("LOWER(module) = ? AND LOWER(sub_module) = ?", strings.ToLower(strings.TrimSpace(module)), strings.ToLower(strings.TrimSpace(subModule))).
		First(&wf).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("approval workflow not configured for this module/sub-module")
		}
		return nil, err
	}
	return &wf, nil
}

func (r *repository) CreateWorkflow(wf *ApprovalWorkflow) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Levels").Create(wf).Error; err != nil {
			return err
		}
		for i := range wf.Levels {
			lvl := wf.Levels[i]
			lvl.WorkflowId = wf.Id
			if err := tx.Create(&lvl).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) UpdateWorkflow(wf *ApprovalWorkflow) error {
	return r.db.Omit("Levels").Save(wf).Error
}

func (r *repository) DeleteWorkflow(id string) error {
	return r.db.Where("id = ?", id).Delete(&ApprovalWorkflow{}).Error
}

func (r *repository) ReplaceWorkflowLevels(workflowId string, levels []ApprovalWorkflowLevel) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("workflow_id = ?", workflowId).Delete(&ApprovalWorkflowLevel{}).Error; err != nil {
			return err
		}
		for i := range levels {
			lvl := levels[i]
			lvl.WorkflowId = workflowId
			if err := tx.Create(&lvl).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) GetLevelById(workflowId, levelId string) (*ApprovalWorkflowLevel, error) {
	var lvl ApprovalWorkflowLevel
	if err := r.db.Where("workflow_id = ? AND id = ?", workflowId, levelId).First(&lvl).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("approval workflow level not found")
		}
		return nil, err
	}
	return &lvl, nil
}

func (r *repository) CreateLevel(level *ApprovalWorkflowLevel) error {
	return r.db.Create(level).Error
}

func (r *repository) UpdateLevel(level *ApprovalWorkflowLevel) error {
	return r.db.Save(level).Error
}

func (r *repository) DeleteLevel(workflowId, levelId string) error {
	return r.db.Where("workflow_id = ? AND id = ?", workflowId, levelId).Delete(&ApprovalWorkflowLevel{}).Error
}

func (r *repository) ListRequests(filter RequestFilter) ([]ApprovalRequest, error) {
	var list []ApprovalRequest
	q := r.db.Preload("Steps", preloadOrderedSteps)
	if mod := strings.ToLower(strings.TrimSpace(filter.Module)); mod != "" {
		q = q.Where("LOWER(module) = ?", mod)
	}
	if sub := strings.ToLower(strings.TrimSpace(filter.SubModule)); sub != "" {
		q = q.Where("LOWER(sub_module) = ?", sub)
	}
	if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" && st != "all" {
		q = q.Where("LOWER(status) = ?", st)
	}
	if tid := strings.TrimSpace(filter.TargetId); tid != "" {
		q = q.Where("target_id = ?", tid)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *repository) ListPendingForApprover(caller CallerContext, isAdmin bool) ([]ApprovalRequest, error) {
	var list []ApprovalRequest
	q := r.db.Preload("Steps", preloadOrderedSteps).
		Where("approval_requests.status = ?", RequestStatusPending)
	if !isAdmin {
		uid := strings.TrimSpace(caller.UserId)
		rl := strings.ToLower(strings.TrimSpace(caller.Role))
		deptId := strings.TrimSpace(caller.DepartmentId)
		deptName := strings.ToLower(strings.TrimSpace(caller.DepartmentName))
		q = q.Where(
			`EXISTS (
				SELECT 1 FROM approval_request_steps s
				WHERE s.request_id = approval_requests.id
				  AND s.level = approval_requests.current_level
				  AND s.status = ?
				  AND (
				    (s.approver_type = ? AND s.approver_user_id = ?)
				    OR (s.approver_type = ? AND LOWER(s.approver_role_id) = ?)
				    OR (s.approver_type = ? AND (
				        (? <> '' AND s.approver_department_id = ?)
				        OR (? <> '' AND LOWER(s.approver_department_name) = ?)
				    ))
				  )
			)`,
			StepStatusPending,
			ApproverTypeUser, uid,
			ApproverTypeRole, rl,
			ApproverTypeDepartment, deptId, deptId, deptName, deptName,
		)
	}
	err := q.Order("approval_requests.created_at DESC").Find(&list).Error
	return list, err
}

func (r *repository) GetRequestById(id string) (*ApprovalRequest, error) {
	var req ApprovalRequest
	if err := r.db.Preload("Steps", preloadOrderedSteps).Where("id = ?", id).First(&req).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("approval request not found")
		}
		return nil, err
	}
	return &req, nil
}

func (r *repository) CountRequestsByDate(datePrefix string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&ApprovalRequest{}).
		Where("request_no LIKE ?", "APR-"+datePrefix+"-%").
		Count(&count).Error
	return count, err
}

func (r *repository) CreateRequest(req *ApprovalRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Steps").Create(req).Error; err != nil {
			return err
		}
		for i := range req.Steps {
			step := req.Steps[i]
			step.RequestId = req.Id
			if err := tx.Create(&step).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) UpdateRequestAndSteps(req *ApprovalRequest, steps []ApprovalRequestStep) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Steps").Save(req).Error; err != nil {
			return err
		}
		for i := range steps {
			if err := tx.Save(&steps[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
