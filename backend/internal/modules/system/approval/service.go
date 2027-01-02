package approval

import (
	"citramascoweb-backend/internal/modules/system/rbac"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	ListModules() []ModuleOption

	// Workflows & Levels (unlimited levels per module / sub-module)
	ListWorkflows(module, subModule string, activeOnly bool) ([]ApprovalWorkflow, error)
	GetWorkflowById(id string) (*ApprovalWorkflow, error)
	GetWorkflowByModule(module, subModule string) (*ApprovalWorkflow, error)
	CreateWorkflow(callerUserId string, req *CreateWorkflowRequest) (*ApprovalWorkflow, error)
	UpdateWorkflow(id, callerUserId string, req *UpdateWorkflowRequest) (*ApprovalWorkflow, error)
	DeleteWorkflow(id string) error
	ReplaceLevels(workflowId string, req *ReplaceLevelsRequest) (*ApprovalWorkflow, error)
	AddLevel(workflowId string, req *LevelInput) (*ApprovalWorkflowLevel, error)
	UpdateLevel(workflowId, levelId string, req *LevelInput) (*ApprovalWorkflowLevel, error)
	DeleteLevel(workflowId, levelId string) error

	// Runtime Approval Requests
	ListRequests(filter RequestFilter) ([]ApprovalRequest, error)
	ListPendingForApprover(caller CallerContext) ([]ApprovalRequest, error)
	GetRequestById(id string) (*ApprovalRequest, error)
	SubmitRequest(callerUserId, callerName string, req *SubmitRequestInput) (*ApprovalRequest, error)
	ActOnRequest(id string, caller CallerContext, req *DecisionInput) (*ApprovalRequest, error)
	CancelRequest(id string) (*ApprovalRequest, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func strPtrIfNotEmpty(raw string) *string {
	t := strings.TrimSpace(raw)
	if t == "" {
		return nil
	}
	return &t
}

func normalizeModule(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

var suggestedSubModules = map[string][]string{
	"purchasing":   {"pr", "po", "pi"},
	"housekeeping": {"room_supply", "area_checklist", "ooo_ticket"},
	"finance":      {"transaction", "invoice", "refund", "expense", "purchase_request", "purchase_order"},
	"inventory":    {"stock_in", "usage", "adjustment", "stock_take", "purchase_request"},
	"reservations": {"booking", "cancellation", "discount", "refund", "check_in", "check_out"},
	"rooms":        {"categories", "types", "floors", "rates", "units"},
	"lost_and_found": {"report", "return_disposition"},
}

func (s *service) ListModules() []ModuleOption {
	out := make([]ModuleOption, 0, len(rbac.DefaultModules))
	for _, m := range rbac.DefaultModules {
		out = append(out, ModuleOption{
			Key:        m.Key,
			Label:      m.Label,
			SubModules: suggestedSubModules[m.Key],
		})
	}
	return out
}

// buildAndValidateLevels normalizes, validates, and sorts an unlimited number of approval levels.
func buildAndValidateLevels(workflowId string, inputs []LevelInput, now time.Time) ([]ApprovalWorkflowLevel, error) {
	seen := make(map[int]bool, len(inputs))
	levels := make([]ApprovalWorkflowLevel, 0, len(inputs))

	for idx, in := range inputs {
		lvlNum := in.Level
		if lvlNum <= 0 {
			lvlNum = idx + 1
		}
		if seen[lvlNum] {
			return nil, fmt.Errorf("duplicate approval level %d", lvlNum)
		}
		seen[lvlNum] = true

		lvl, err := buildSingleLevel(workflowId, lvlNum, in, now)
		if err != nil {
			return nil, err
		}
		levels = append(levels, *lvl)
	}

	sort.Slice(levels, func(i, j int) bool {
		return levels[i].Level < levels[j].Level
	})
	return levels, nil
}

func buildSingleLevel(workflowId string, levelNum int, in LevelInput, now time.Time) (*ApprovalWorkflowLevel, error) {
	if levelNum < 1 {
		return nil, errors.New("level must be >= 1")
	}

	approverType := strings.ToLower(strings.TrimSpace(in.ApproverType))
	if approverType == "" {
		switch {
		case (in.ApproverDepartmentId != nil && strings.TrimSpace(*in.ApproverDepartmentId) != "") || strings.TrimSpace(in.ApproverDepartmentName) != "":
			approverType = ApproverTypeDepartment
		case in.ApproverRoleId != nil && strings.TrimSpace(*in.ApproverRoleId) != "":
			approverType = ApproverTypeRole
		default:
			approverType = ApproverTypeUser
		}
	}
	if approverType != ApproverTypeUser && approverType != ApproverTypeDepartment && approverType != ApproverTypeRole {
		return nil, fmt.Errorf("level %d: approver_type must be 'user', 'department', or 'role'", levelNum)
	}

	var userId *string
	var deptId *string
	var roleId *string
	if in.ApproverUserId != nil {
		userId = strPtrIfNotEmpty(*in.ApproverUserId)
	}
	if in.ApproverDepartmentId != nil {
		deptId = strPtrIfNotEmpty(*in.ApproverDepartmentId)
	}
	if in.ApproverRoleId != nil {
		roleId = strPtrIfNotEmpty(*in.ApproverRoleId)
	}
	deptName := strings.TrimSpace(in.ApproverDepartmentName)

	switch approverType {
	case ApproverTypeUser:
		if userId == nil {
			return nil, fmt.Errorf("level %d: approver_user_id is required when approver_type is 'user'", levelNum)
		}
	case ApproverTypeDepartment:
		if deptId == nil && deptName == "" {
			return nil, fmt.Errorf("level %d: approver_department_id or approver_department_name is required when approver_type is 'department'", levelNum)
		}
	case ApproverTypeRole:
		if roleId == nil {
			return nil, fmt.Errorf("level %d: approver_role_id is required when approver_type is 'role'", levelNum)
		}
	}

	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = fmt.Sprintf("Level %d", levelNum)
	}
	approverName := strings.TrimSpace(in.ApproverName)
	if approverName == "" {
		switch approverType {
		case ApproverTypeUser:
			if userId != nil {
				approverName = *userId
			}
		case ApproverTypeDepartment:
			if deptName != "" {
				approverName = deptName
			} else if deptId != nil {
				approverName = *deptId
			}
		case ApproverTypeRole:
			if roleId != nil {
				approverName = *roleId
			}
		}
	}

	return &ApprovalWorkflowLevel{
		Id:                     uuid.NewString(),
		WorkflowId:             workflowId,
		Level:                  levelNum,
		Name:                   name,
		ApproverType:           approverType,
		ApproverUserId:         userId,
		ApproverDepartmentId:   deptId,
		ApproverDepartmentName: deptName,
		ApproverRoleId:         roleId,
		ApproverName:           approverName,
		IsActive:               isActive,
		CreatedAt:              now,
		UpdatedAt:              now,
	}, nil
}

// --- Workflows & Levels ---

func (s *service) ListWorkflows(module, subModule string, activeOnly bool) ([]ApprovalWorkflow, error) {
	return s.repo.ListWorkflows(module, subModule, activeOnly)
}

func (s *service) GetWorkflowById(id string) (*ApprovalWorkflow, error) {
	return s.repo.GetWorkflowById(id)
}

func (s *service) GetWorkflowByModule(module, subModule string) (*ApprovalWorkflow, error) {
	return s.repo.GetWorkflowByModule(module, subModule)
}

func (s *service) CreateWorkflow(callerUserId string, req *CreateWorkflowRequest) (*ApprovalWorkflow, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	mod := normalizeModule(req.Module)
	if mod == "" {
		return nil, errors.New("module is required")
	}
	sub := normalizeModule(req.SubModule)
	if existing, err := s.repo.GetWorkflowByModule(mod, sub); err == nil && existing != nil {
		if sub != "" {
			return nil, fmt.Errorf("approval workflow already exists for module '%s' sub-module '%s'", mod, sub)
		}
		return nil, fmt.Errorf("approval workflow already exists for module '%s'", mod)
	}

	now := time.Now()
	wfId := uuid.NewString()
	levels, err := buildAndValidateLevels(wfId, req.Levels, now)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		if sub != "" {
			name = fmt.Sprintf("%s / %s Approval Workflow", strings.ToUpper(mod), sub)
		} else {
			name = strings.ToUpper(mod) + " Approval Workflow"
		}
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	wf := &ApprovalWorkflow{
		Id:          wfId,
		Module:      mod,
		SubModule:   sub,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		IsActive:    isActive,
		Levels:      levels,
		CreatedBy:   strPtrIfNotEmpty(callerUserId),
		UpdatedBy:   strPtrIfNotEmpty(callerUserId),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateWorkflow(wf); err != nil {
		return nil, err
	}
	return s.repo.GetWorkflowById(wfId)
}

func (s *service) UpdateWorkflow(id, callerUserId string, req *UpdateWorkflowRequest) (*ApprovalWorkflow, error) {
	wf, err := s.repo.GetWorkflowById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.SubModule != nil {
		nextSub := normalizeModule(*req.SubModule)
		if nextSub != wf.SubModule {
			if existing, err := s.repo.GetWorkflowByModule(wf.Module, nextSub); err == nil && existing != nil && existing.Id != wf.Id {
				return nil, fmt.Errorf("approval workflow already exists for module '%s' sub-module '%s'", wf.Module, nextSub)
			}
			wf.SubModule = nextSub
		}
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		wf.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		wf.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsActive != nil {
		wf.IsActive = *req.IsActive
	}
	now := time.Now()
	wf.UpdatedBy = strPtrIfNotEmpty(callerUserId)
	wf.UpdatedAt = now

	if err := s.repo.UpdateWorkflow(wf); err != nil {
		return nil, err
	}
	if req.Levels != nil {
		levels, err := buildAndValidateLevels(wf.Id, req.Levels, now)
		if err != nil {
			return nil, err
		}
		if err := s.repo.ReplaceWorkflowLevels(wf.Id, levels); err != nil {
			return nil, err
		}
	}
	return s.repo.GetWorkflowById(id)
}

func (s *service) DeleteWorkflow(id string) error {
	if _, err := s.repo.GetWorkflowById(id); err != nil {
		return err
	}
	return s.repo.DeleteWorkflow(id)
}

func (s *service) ReplaceLevels(workflowId string, req *ReplaceLevelsRequest) (*ApprovalWorkflow, error) {
	wf, err := s.repo.GetWorkflowById(workflowId)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	levels, err := buildAndValidateLevels(wf.Id, req.Levels, time.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReplaceWorkflowLevels(wf.Id, levels); err != nil {
		return nil, err
	}
	return s.repo.GetWorkflowById(workflowId)
}

func (s *service) AddLevel(workflowId string, req *LevelInput) (*ApprovalWorkflowLevel, error) {
	wf, err := s.repo.GetWorkflowById(workflowId)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}

	nextNum := req.Level
	if nextNum <= 0 {
		maxLvl := 0
		for _, l := range wf.Levels {
			if l.Level > maxLvl {
				maxLvl = l.Level
			}
		}
		nextNum = maxLvl + 1
	} else {
		for _, l := range wf.Levels {
			if l.Level == nextNum {
				return nil, fmt.Errorf("approval level %d already exists on this workflow", nextNum)
			}
		}
	}

	lvl, err := buildSingleLevel(wf.Id, nextNum, *req, time.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateLevel(lvl); err != nil {
		return nil, err
	}
	return lvl, nil
}

func (s *service) UpdateLevel(workflowId, levelId string, req *LevelInput) (*ApprovalWorkflowLevel, error) {
	wf, err := s.repo.GetWorkflowById(workflowId)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.GetLevelById(wf.Id, levelId)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}

	targetNum := existing.Level
	if req.Level > 0 && req.Level != existing.Level {
		for _, l := range wf.Levels {
			if l.Id != existing.Id && l.Level == req.Level {
				return nil, fmt.Errorf("approval level %d already exists on this workflow", req.Level)
			}
		}
		targetNum = req.Level
	}

	built, err := buildSingleLevel(wf.Id, targetNum, *req, time.Now())
	if err != nil {
		return nil, err
	}
	built.Id = existing.Id
	built.CreatedAt = existing.CreatedAt
	if err := s.repo.UpdateLevel(built); err != nil {
		return nil, err
	}
	return built, nil
}

func (s *service) DeleteLevel(workflowId, levelId string) error {
	if _, err := s.repo.GetLevelById(workflowId, levelId); err != nil {
		return err
	}
	return s.repo.DeleteLevel(workflowId, levelId)
}

// --- Runtime Approval Requests ---

func (s *service) generateRequestNo() string {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	datePrefix := time.Now().In(loc).Format("20060102")
	count, err := s.repo.CountRequestsByDate(datePrefix)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("APR-%s-%s", datePrefix, short)
	}
	return fmt.Sprintf("APR-%s-%03d", datePrefix, count+1)
}

func (s *service) ListRequests(filter RequestFilter) ([]ApprovalRequest, error) {
	return s.repo.ListRequests(filter)
}

func (s *service) ListPendingForApprover(caller CallerContext) ([]ApprovalRequest, error) {
	isAdmin := strings.EqualFold(strings.TrimSpace(caller.Role), "admin")
	return s.repo.ListPendingForApprover(caller, isAdmin)
}

func (s *service) GetRequestById(id string) (*ApprovalRequest, error) {
	return s.repo.GetRequestById(id)
}

func (s *service) SubmitRequest(callerUserId, callerName string, req *SubmitRequestInput) (*ApprovalRequest, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	mod := normalizeModule(req.Module)
	sub := normalizeModule(req.SubModule)
	targetId := strings.TrimSpace(req.TargetId)
	if mod == "" || targetId == "" {
		return nil, errors.New("module and target_id are required")
	}

	wf, err := s.repo.GetWorkflowByModule(mod, sub)
	if err != nil && sub != "" {
		// Fall back to module-wide default workflow (sub_module = "") if configured.
		if fallback, ferr := s.repo.GetWorkflowByModule(mod, ""); ferr == nil && fallback != nil {
			wf = fallback
			err = nil
		}
	}
	if err != nil {
		return nil, err
	}
	if !wf.IsActive {
		return nil, fmt.Errorf("approval workflow for module '%s' sub-module '%s' is inactive", mod, sub)
	}

	activeLevels := make([]ApprovalWorkflowLevel, 0, len(wf.Levels))
	for _, lvl := range wf.Levels {
		if lvl.IsActive {
			activeLevels = append(activeLevels, lvl)
		}
	}
	if len(activeLevels) == 0 {
		return nil, fmt.Errorf("approval workflow for module '%s' has no active approver levels", mod)
	}
	sort.Slice(activeLevels, func(i, j int) bool {
		return activeLevels[i].Level < activeLevels[j].Level
	})

	now := time.Now()
	reqId := uuid.NewString()
	steps := make([]ApprovalRequestStep, 0, len(activeLevels))
	for i, lvl := range activeLevels {
		status := StepStatusWaiting
		if i == 0 {
			status = StepStatusPending
		}
		steps = append(steps, ApprovalRequestStep{
			Id:                     uuid.NewString(),
			RequestId:              reqId,
			Level:                  lvl.Level,
			LevelName:              lvl.Name,
			ApproverType:           lvl.ApproverType,
			ApproverUserId:         lvl.ApproverUserId,
			ApproverDepartmentId:   lvl.ApproverDepartmentId,
			ApproverDepartmentName: lvl.ApproverDepartmentName,
			ApproverRoleId:         lvl.ApproverRoleId,
			ApproverName:           lvl.ApproverName,
			Status:                 status,
			CreatedAt:              now,
			UpdatedAt:              now,
		})
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = fmt.Sprintf("%s #%s", wf.Name, targetId)
	}

	ar := &ApprovalRequest{
		Id:              reqId,
		RequestNo:       s.generateRequestNo(),
		WorkflowId:      wf.Id,
		Module:          mod,
		SubModule:       sub,
		TargetId:        targetId,
		Title:           title,
		Notes:           strings.TrimSpace(req.Notes),
		Status:          RequestStatusPending,
		CurrentLevel:    activeLevels[0].Level,
		TotalLevels:     len(activeLevels),
		RequestedById:   strPtrIfNotEmpty(callerUserId),
		RequestedByName: strings.TrimSpace(callerName),
		Steps:           steps,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateRequest(ar); err != nil {
		return nil, err
	}
	return s.repo.GetRequestById(reqId)
}

func isAuthorizedForStep(step *ApprovalRequestStep, caller CallerContext) bool {
	if strings.EqualFold(strings.TrimSpace(caller.Role), "admin") {
		return true
	}
	switch step.ApproverType {
	case ApproverTypeUser:
		return step.ApproverUserId != nil && strings.TrimSpace(*step.ApproverUserId) == strings.TrimSpace(caller.UserId)
	case ApproverTypeDepartment:
		if step.ApproverDepartmentId != nil && strings.TrimSpace(*step.ApproverDepartmentId) != "" && strings.TrimSpace(caller.DepartmentId) != "" {
			if strings.TrimSpace(*step.ApproverDepartmentId) == strings.TrimSpace(caller.DepartmentId) {
				return true
			}
		}
		if strings.TrimSpace(step.ApproverDepartmentName) != "" && strings.TrimSpace(caller.DepartmentName) != "" {
			if strings.EqualFold(strings.TrimSpace(step.ApproverDepartmentName), strings.TrimSpace(caller.DepartmentName)) {
				return true
			}
		}
		return false
	case ApproverTypeRole:
		return step.ApproverRoleId != nil && strings.EqualFold(strings.TrimSpace(*step.ApproverRoleId), strings.TrimSpace(caller.Role))
	default:
		return false
	}
}

func (s *service) ActOnRequest(id string, caller CallerContext, req *DecisionInput) (*ApprovalRequest, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	decisionRaw := strings.ToLower(strings.TrimSpace(req.Decision))
	var approve bool
	switch decisionRaw {
	case "approve", "approved":
		approve = true
	case "reject", "rejected":
		approve = false
	default:
		return nil, errors.New("decision must be 'approve' or 'reject'")
	}

	ar, err := s.repo.GetRequestById(id)
	if err != nil {
		return nil, err
	}
	if ar.Status != RequestStatusPending {
		return nil, fmt.Errorf("approval request %s is already %s", ar.RequestNo, ar.Status)
	}

	sort.Slice(ar.Steps, func(i, j int) bool {
		return ar.Steps[i].Level < ar.Steps[j].Level
	})

	currentIdx := -1
	for i := range ar.Steps {
		if ar.Steps[i].Level == ar.CurrentLevel && ar.Steps[i].Status == StepStatusPending {
			currentIdx = i
			break
		}
	}
	if currentIdx == -1 {
		return nil, errors.New("no pending approval step found for current level")
	}

	step := &ar.Steps[currentIdx]
	if !isAuthorizedForStep(step, caller) {
		return nil, fmt.Errorf("forbidden: you are not the assigned approver for level %d (%s)", step.Level, step.ApproverName)
	}

	now := time.Now()
	step.ActedByUserId = strPtrIfNotEmpty(caller.UserId)
	step.ActedByName = strings.TrimSpace(caller.Name)
	step.ActionNote = strings.TrimSpace(req.Note)
	step.ActedAt = &now
	step.UpdatedAt = now
	ar.UpdatedAt = now

	if approve {
		step.Status = StepStatusApproved
		if currentIdx+1 < len(ar.Steps) {
			next := &ar.Steps[currentIdx+1]
			next.Status = StepStatusPending
			next.UpdatedAt = now
			ar.CurrentLevel = next.Level
		} else {
			ar.Status = RequestStatusApproved
			ar.CompletedAt = &now
		}
	} else {
		step.Status = StepStatusRejected
		for j := currentIdx + 1; j < len(ar.Steps); j++ {
			if ar.Steps[j].Status == StepStatusWaiting || ar.Steps[j].Status == StepStatusPending {
				ar.Steps[j].Status = StepStatusSkipped
				ar.Steps[j].UpdatedAt = now
			}
		}
		ar.Status = RequestStatusRejected
		ar.CompletedAt = &now
	}

	if err := s.repo.UpdateRequestAndSteps(ar, ar.Steps); err != nil {
		return nil, err
	}
	return s.repo.GetRequestById(id)
}

func (s *service) CancelRequest(id string) (*ApprovalRequest, error) {
	ar, err := s.repo.GetRequestById(id)
	if err != nil {
		return nil, err
	}
	if ar.Status != RequestStatusPending {
		return nil, fmt.Errorf("cannot cancel approval request in status '%s'", ar.Status)
	}

	now := time.Now()
	ar.Status = RequestStatusCancelled
	ar.CompletedAt = &now
	ar.UpdatedAt = now
	for i := range ar.Steps {
		if ar.Steps[i].Status == StepStatusPending || ar.Steps[i].Status == StepStatusWaiting {
			ar.Steps[i].Status = StepStatusSkipped
			ar.Steps[i].UpdatedAt = now
		}
	}

	if err := s.repo.UpdateRequestAndSteps(ar, ar.Steps); err != nil {
		return nil, err
	}
	return s.repo.GetRequestById(id)
}
