package approval

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

func callerIdentity(c *gin.Context) (userId, role, name string) {
	userId = c.GetString("user_id")
	role = c.GetString("role")
	name = strings.TrimSpace(c.GetString("name"))
	if name == "" {
		name = strings.TrimSpace(c.GetString("username"))
	}
	if name == "" {
		name = strings.TrimSpace(c.GetString("email"))
	}
	if name == "" {
		name = userId
	}
	return userId, role, name
}

// resolveCallerContext gathers trusted identity + department info from Gin context,
// falling back to HRIS /api/auth/me via the verified Bearer token when department is absent.
func resolveCallerContext(c *gin.Context) CallerContext {
	userId, role, name := callerIdentity(c)
	deptId := strings.TrimSpace(c.GetString("department_id"))
	deptName := strings.TrimSpace(c.GetString("department"))
	if deptId == "" && deptName == "" {
		if tok := extractBearerToken(c); tok != "" {
			hdId, hdName, hUser := fetchCallerDepartment(tok)
			deptId = hdId
			deptName = hdName
			if (name == "" || name == userId) && hUser != "" {
				name = hUser
			}
		}
	}
	return CallerContext{
		UserId:         userId,
		Role:           role,
		Name:           name,
		DepartmentId:   deptId,
		DepartmentName: deptName,
	}
}

// --- Modules helper ---

func (h *Handler) ListModules(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": h.service.ListModules()})
}

// --- Workflows & Levels ---

func (h *Handler) ListWorkflows(c *gin.Context) {
	activeOnly := strings.EqualFold(c.Query("active_only"), "true")
	list, err := h.service.ListWorkflows(c.Query("module"), c.Query("sub_module"), activeOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetWorkflowById(c *gin.Context) {
	wf, err := h.service.GetWorkflowById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": wf})
}

func (h *Handler) GetWorkflowByModule(c *gin.Context) {
	sub := c.Param("subModule")
	if sub == "" {
		sub = c.Query("sub_module")
	}
	wf, err := h.service.GetWorkflowByModule(c.Param("module"), sub)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": wf})
}

func (h *Handler) CreateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, _, _ := callerIdentity(c)
	wf, err := h.service.CreateWorkflow(userId, &req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already exists") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Approval workflow created", "data": wf})
}

func (h *Handler) UpdateWorkflow(c *gin.Context) {
	var req UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, _, _ := callerIdentity(c)
	wf, err := h.service.UpdateWorkflow(c.Param("id"), userId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval workflow updated", "data": wf})
}

func (h *Handler) DeleteWorkflow(c *gin.Context) {
	if err := h.service.DeleteWorkflow(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval workflow deleted"})
}

func (h *Handler) ReplaceLevels(c *gin.Context) {
	var req ReplaceLevelsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	wf, err := h.service.ReplaceLevels(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval levels updated", "data": wf})
}

func (h *Handler) AddLevel(c *gin.Context) {
	var req LevelInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	lvl, err := h.service.AddLevel(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Approval level added", "data": lvl})
}

func (h *Handler) UpdateLevel(c *gin.Context) {
	var req LevelInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	lvl, err := h.service.UpdateLevel(c.Param("id"), c.Param("levelId"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval level updated", "data": lvl})
}

func (h *Handler) DeleteLevel(c *gin.Context) {
	if err := h.service.DeleteLevel(c.Param("id"), c.Param("levelId")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval level deleted"})
}

// --- Runtime Approval Requests ---

func (h *Handler) ListRequests(c *gin.Context) {
	list, err := h.service.ListRequests(RequestFilter{
		Module:    c.Query("module"),
		SubModule: c.Query("sub_module"),
		Status:    c.Query("status"),
		TargetId:  c.Query("target_id"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) ListPendingForMe(c *gin.Context) {
	caller := resolveCallerContext(c)
	list, err := h.service.ListPendingForApprover(caller)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetRequestById(c *gin.Context) {
	ar, err := h.service.GetRequestById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": ar})
}

func (h *Handler) SubmitRequest(c *gin.Context) {
	var req SubmitRequestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, _, name := callerIdentity(c)
	ar, err := h.service.SubmitRequest(userId, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Approval request submitted", "data": ar})
}

func (h *Handler) ActOnRequest(c *gin.Context) {
	var req DecisionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	caller := resolveCallerContext(c)
	ar, err := h.service.ActOnRequest(c.Param("id"), caller, &req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(strings.ToLower(err.Error()), "forbidden:") {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval decision recorded", "data": ar})
}

func (h *Handler) CancelRequest(c *gin.Context) {
	ar, err := h.service.CancelRequest(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval request cancelled", "data": ar})
}
