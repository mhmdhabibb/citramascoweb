package approval

// LevelInput defines a single approval level in workflow create/update requests.
type LevelInput struct {
	Level                  int     `json:"level"`
	Name                   string  `json:"name"`
	ApproverType           string  `json:"approver_type"` // user | department | role
	ApproverUserId         *string `json:"approver_user_id"`
	ApproverDepartmentId   *string `json:"approver_department_id"`
	ApproverDepartmentName string  `json:"approver_department_name"`
	ApproverRoleId         *string `json:"approver_role_id"`
	ApproverName           string  `json:"approver_name"`
	IsActive               *bool   `json:"is_active"`
}

// CallerContext holds trusted identity attributes for the authenticated caller.
type CallerContext struct {
	UserId         string
	Role           string
	Name           string
	DepartmentId   string
	DepartmentName string
}

// CreateWorkflowRequest creates a workflow for a module (and optional sub_module) with any number of sequential levels.
type CreateWorkflowRequest struct {
	Module      string       `json:"module" binding:"required"`
	SubModule   string       `json:"sub_module"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	IsActive    *bool        `json:"is_active"`
	Levels      []LevelInput `json:"levels"`
}

// UpdateWorkflowRequest updates workflow metadata and optionally replaces its levels.
type UpdateWorkflowRequest struct {
	SubModule   *string      `json:"sub_module"`
	Name        *string      `json:"name"`
	Description *string      `json:"description"`
	IsActive    *bool        `json:"is_active"`
	Levels      []LevelInput `json:"levels"` // when non-nil, replaces all levels
}

// ReplaceLevelsRequest replaces the full list of approval levels for a workflow (unlimited count).
type ReplaceLevelsRequest struct {
	Levels []LevelInput `json:"levels" binding:"required"`
}

// SubmitRequestInput submits a module (and optional sub_module) record into its configured approval workflow.
type SubmitRequestInput struct {
	Module    string `json:"module" binding:"required"`
	SubModule string `json:"sub_module"`
	TargetId  string `json:"target_id" binding:"required"`
	Title     string `json:"title"`
	Notes     string `json:"notes"`
}

// DecisionInput approves or rejects the currently active level of an ApprovalRequest.
type DecisionInput struct {
	Decision string `json:"decision" binding:"required"` // approve | approved | reject | rejected
	Note     string `json:"note"`
}

// RequestFilter filters approval request listings.
type RequestFilter struct {
	Module    string
	SubModule string
	Status    string
	TargetId  string
}

// ModuleOption exposes selectable module names (and suggested sub-modules) for the workflow settings UI.
type ModuleOption struct {
	Key        string   `json:"key"`
	Label      string   `json:"label"`
	SubModules []string `json:"sub_modules,omitempty"`
}
