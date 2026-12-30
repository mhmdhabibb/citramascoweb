package approval

import (
	"time"

	"gorm.io/gorm"
)

const (
	ApproverTypeUser       = "user"
	ApproverTypeDepartment = "department"
	ApproverTypeRole       = "role"

	RequestStatusPending   = "pending"
	RequestStatusApproved  = "approved"
	RequestStatusRejected  = "rejected"
	RequestStatusCancelled = "cancelled"

	StepStatusWaiting  = "waiting"
	StepStatusPending  = "pending"
	StepStatusApproved = "approved"
	StepStatusRejected = "rejected"
	StepStatusSkipped  = "skipped"
)

// ApprovalWorkflow defines a configurable multi-level approval chain for a module (and optional sub_module).
// One module can have many distinct sub-module workflows. Levels are unlimited (no cap on level count or number).
type ApprovalWorkflow struct {
	Id          string                  `gorm:"type:varchar(191);primaryKey" json:"id"`
	Module      string                  `gorm:"type:varchar(100);uniqueIndex:idx_approval_wf_mod_sub;not null" json:"module"`
	SubModule   string                  `gorm:"type:varchar(100);uniqueIndex:idx_approval_wf_mod_sub;not null;default:''" json:"sub_module"`
	Name        string                  `gorm:"type:varchar(191);not null" json:"name"`
	Description string                  `gorm:"type:text" json:"description"`
	IsActive    bool                    `gorm:"default:true" json:"is_active"`
	Levels      []ApprovalWorkflowLevel `gorm:"foreignKey:WorkflowId;constraint:OnDelete:CASCADE" json:"levels"`
	CreatedBy   *string                 `gorm:"type:varchar(191)" json:"created_by,omitempty"`
	UpdatedBy   *string                 `gorm:"type:varchar(191)" json:"updated_by,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
	DeletedAt   gorm.DeletedAt          `gorm:"index" json:"-"`
}

func (ApprovalWorkflow) TableName() string {
	return "approval_workflows"
}

// ApprovalWorkflowLevel represents one sequential approval step in a workflow.
type ApprovalWorkflowLevel struct {
	Id             string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	WorkflowId     string    `gorm:"type:varchar(191);index;uniqueIndex:idx_approval_wf_level;not null" json:"workflow_id"`
	Level          int       `gorm:"uniqueIndex:idx_approval_wf_level;not null" json:"level"`
	Name           string    `gorm:"type:varchar(150)" json:"name"`
	ApproverType           string    `gorm:"type:varchar(20);not null;default:'user'" json:"approver_type"` // user | department | role
	ApproverUserId         *string   `gorm:"type:varchar(191);index" json:"approver_user_id,omitempty"`
	ApproverDepartmentId   *string   `gorm:"type:varchar(191);index" json:"approver_department_id,omitempty"`
	ApproverDepartmentName string    `gorm:"type:varchar(191)" json:"approver_department_name,omitempty"`
	ApproverRoleId         *string   `gorm:"type:varchar(191);index" json:"approver_role_id,omitempty"`
	ApproverName           string    `gorm:"type:varchar(191)" json:"approver_name"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ApprovalWorkflowLevel) TableName() string {
	return "approval_workflow_levels"
}

// ApprovalRequest tracks a runtime approval instance for a specific record in any module.
type ApprovalRequest struct {
	Id              string                `gorm:"type:varchar(191);primaryKey" json:"id"`
	RequestNo       string                `gorm:"type:varchar(60);uniqueIndex;not null" json:"request_no"`
	WorkflowId      string                `gorm:"type:varchar(191);index;not null" json:"workflow_id"`
	Module          string                `gorm:"type:varchar(100);index;not null" json:"module"`
	SubModule       string                `gorm:"type:varchar(100);index;not null;default:''" json:"sub_module"`
	TargetId        string                `gorm:"type:varchar(191);index;not null" json:"target_id"`
	Title           string                `gorm:"type:varchar(255)" json:"title"`
	Notes           string                `gorm:"type:text" json:"notes"`
	Status          string                `gorm:"type:varchar(30);index;not null;default:'pending'" json:"status"`
	CurrentLevel    int                   `gorm:"default:1" json:"current_level"`
	TotalLevels     int                   `gorm:"default:0" json:"total_levels"`
	RequestedById   *string               `gorm:"type:varchar(191);index" json:"requested_by_id,omitempty"`
	RequestedByName string                `gorm:"type:varchar(150)" json:"requested_by_name"`
	CompletedAt     *time.Time            `json:"completed_at,omitempty"`
	Steps           []ApprovalRequestStep `gorm:"foreignKey:RequestId;constraint:OnDelete:CASCADE" json:"steps"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	DeletedAt       gorm.DeletedAt        `gorm:"index" json:"-"`
}

func (ApprovalRequest) TableName() string {
	return "approval_requests"
}

// ApprovalRequestStep stores the snapshot and decision state of one level inside an ApprovalRequest.
type ApprovalRequestStep struct {
	Id             string     `gorm:"type:varchar(191);primaryKey" json:"id"`
	RequestId      string     `gorm:"type:varchar(191);index;uniqueIndex:idx_approval_req_level;not null" json:"request_id"`
	Level          int        `gorm:"uniqueIndex:idx_approval_req_level;not null" json:"level"`
	LevelName      string     `gorm:"type:varchar(150)" json:"level_name"`
	ApproverType           string     `gorm:"type:varchar(20);not null;default:'user'" json:"approver_type"`
	ApproverUserId         *string    `gorm:"type:varchar(191);index" json:"approver_user_id,omitempty"`
	ApproverDepartmentId   *string    `gorm:"type:varchar(191);index" json:"approver_department_id,omitempty"`
	ApproverDepartmentName string     `gorm:"type:varchar(191)" json:"approver_department_name,omitempty"`
	ApproverRoleId         *string    `gorm:"type:varchar(191);index" json:"approver_role_id,omitempty"`
	ApproverName           string     `gorm:"type:varchar(191)" json:"approver_name"`
	Status         string     `gorm:"type:varchar(30);index;not null;default:'waiting'" json:"status"`
	ActedByUserId  *string    `gorm:"type:varchar(191)" json:"acted_by_user_id,omitempty"`
	ActedByName    string     `gorm:"type:varchar(150)" json:"acted_by_name"`
	ActionNote     string     `gorm:"type:text" json:"action_note"`
	ActedAt        *time.Time `json:"acted_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (ApprovalRequestStep) TableName() string {
	return "approval_request_steps"
}
