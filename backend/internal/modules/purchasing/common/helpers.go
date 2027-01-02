package common

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
)

const (
	WorkflowModule  = "purchasing"
	SubModulePR     = "pr"
	SubModulePO     = "po"
	SubModulePI     = "pi"
	DefaultCurrency = "IDR"

	StatusDraft           = "draft"
	StatusPendingApproval = "pending_approval"
	StatusApproved        = "approved"
	StatusRejected        = "rejected"
	StatusCancelled       = "cancelled"
)

// ActorInfo holds trusted identity details extracted from the authenticated caller.
type ActorInfo struct {
	UserId         string
	Name           string
	Role           string
	DepartmentId   string
	DepartmentName string
}

// ApprovalActionRequest approves or rejects the active approval level of a PR, PO, or PI.
type ApprovalActionRequest struct {
	Decision string `json:"decision" binding:"required"` // approve | approved | reject | rejected
	Note     string `json:"note"`
}

func CallerActor(c *gin.Context) ActorInfo {
	userId := c.GetString("user_id")
	role := c.GetString("role")
	name := strings.TrimSpace(c.GetString("name"))
	if name == "" {
		name = strings.TrimSpace(c.GetString("username"))
	}
	if name == "" {
		name = strings.TrimSpace(c.GetString("email"))
	}
	if name == "" {
		name = userId
	}
	return ActorInfo{
		UserId:         userId,
		Name:           name,
		Role:           role,
		DepartmentId:   strings.TrimSpace(c.GetString("department_id")),
		DepartmentName: strings.TrimSpace(c.GetString("department")),
	}
}

func StatusForErr(err error) int {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "forbidden"):
		return http.StatusForbidden
	case strings.Contains(msg, "not found"):
		return http.StatusNotFound
	case strings.Contains(msg, "already exists"), strings.Contains(msg, "already in use"):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}

func StrPtrIfNotEmpty(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func ActorDisplayName(actor ActorInfo) string {
	if n := strings.TrimSpace(actor.Name); n != "" {
		return n
	}
	return strings.TrimSpace(actor.UserId)
}

func ToApprovalCaller(actor ActorInfo) approval.CallerContext {
	return approval.CallerContext{
		UserId:         actor.UserId,
		Role:           actor.Role,
		Name:           ActorDisplayName(actor),
		DepartmentId:   actor.DepartmentId,
		DepartmentName: actor.DepartmentName,
	}
}

func TodayISO() string {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return time.Now().In(loc).Format("2006-01-02")
}

func NormalizeDateISO(raw string, defaultToday bool) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		if defaultToday {
			return TodayISO(), nil
		}
		return "", nil
	}
	if len(s) >= 10 {
		s = s[:10]
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", fmt.Errorf("invalid date format '%s', expected YYYY-MM-DD", raw)
	}
	return s, nil
}

func NormalizeCurrency(raw string) (string, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "" {
		return DefaultCurrency, nil
	}
	if len(s) < 3 || len(s) > 10 {
		return "", errors.New("currency code must be between 3 and 10 characters (e.g. IDR, USD, SGD, EUR)")
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return "", errors.New("currency code must contain only letters or digits")
		}
	}
	return s, nil
}

func CountActiveLevels(wf *approval.ApprovalWorkflow) int {
	if wf == nil {
		return 0
	}
	n := 0
	for _, lvl := range wf.Levels {
		if lvl.IsActive {
			n++
		}
	}
	return n
}

// EnsureFinalApproved enforces that a document has reached StatusApproved AND that
// the last level approver in its linked ApprovalRequest has approved it.
func EnsureFinalApproved(approvalSvc approval.Service, docType, docNo, status string, approvalRequestId *string, ar *approval.ApprovalRequest, action string) error {
	if status != StatusApproved {
		return fmt.Errorf("forbidden: %s %s must be approved by the last approver before %s (current status: %s)", docType, docNo, action, status)
	}
	if approvalRequestId == nil || *approvalRequestId == "" {
		return nil
	}
	if ar == nil && approvalSvc != nil {
		loaded, err := approvalSvc.GetRequestById(*approvalRequestId)
		if err != nil {
			return fmt.Errorf("forbidden: could not verify approval status for %s %s: %w", docType, docNo, err)
		}
		ar = loaded
	}
	if ar == nil || ar.Status != approval.RequestStatusApproved {
		return fmt.Errorf("forbidden: %s %s has not completed final approval", docType, docNo)
	}
	if len(ar.Steps) > 0 {
		lastStep := ar.Steps[len(ar.Steps)-1]
		for _, st := range ar.Steps {
			if st.Level > lastStep.Level {
				lastStep = st
			}
		}
		if lastStep.Status != approval.StepStatusApproved {
			return fmt.Errorf("forbidden: %s %s is awaiting final approval from level %d (%s)", docType, docNo, lastStep.Level, lastStep.ApproverName)
		}
	}
	return nil
}

// SubmitToWorkflow checks the configured approval workflow for (purchasing, subModule).
// If the workflow is inactive or has 0 active levels, the document is auto-approved (returns nil, true, nil).
func SubmitToWorkflow(approvalSvc approval.Service, subModule, targetId, title, notes string, actor ActorInfo) (*approval.ApprovalRequest, bool, error) {
	if approvalSvc == nil {
		return nil, false, errors.New("approval workflow service is not configured")
	}
	wf, err := approvalSvc.GetWorkflowByModule(WorkflowModule, subModule)
	if err != nil {
		fallback, ferr := approvalSvc.GetWorkflowByModule(WorkflowModule, "")
		if ferr != nil || fallback == nil {
			return nil, false, fmt.Errorf("approval workflow '%s/%s' not found: %w", WorkflowModule, subModule, err)
		}
		wf = fallback
	}
	if !wf.IsActive || CountActiveLevels(wf) == 0 {
		return nil, true, nil
	}
	ar, err := approvalSvc.SubmitRequest(actor.UserId, ActorDisplayName(actor), &approval.SubmitRequestInput{
		Module:    WorkflowModule,
		SubModule: subModule,
		TargetId:  targetId,
		Title:     title,
		Notes:     notes,
	})
	if err != nil {
		return nil, false, err
	}
	return ar, false, nil
}
