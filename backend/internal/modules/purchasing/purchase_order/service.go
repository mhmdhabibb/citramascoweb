package purchase_order

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/purchasing/common"
	"citramascoweb-backend/internal/modules/purchasing/purchase_request"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	List(filter Filter) ([]PurchaseOrder, error)
	GetById(id string) (*PurchaseOrder, error)
	Create(actor common.ActorInfo, req *CreateRequest) (*PurchaseOrder, error)
	Update(id string, req *UpdateRequest) (*PurchaseOrder, error)
	Submit(id string, actor common.ActorInfo) (*PurchaseOrder, error)
	ActOnApproval(id string, actor common.ActorInfo, req *common.ApprovalActionRequest) (*PurchaseOrder, error)
	Cancel(id string) (*PurchaseOrder, error)
	Delete(id string) error
}

type service struct {
	repo        Repository
	prSvc       purchase_request.Service
	approvalSvc approval.Service
}

func NewService(repo Repository, prSvc purchase_request.Service, approvalSvc approval.Service) Service {
	return &service{repo: repo, prSvc: prSvc, approvalSvc: approvalSvc}
}

func (s *service) generateNo(orderDate string) string {
	compact := strings.ReplaceAll(orderDate, "-", "")
	count, err := s.repo.CountByDate(compact)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("PO-%s-%s", compact, short)
	}
	return fmt.Sprintf("PO-%s-%03d", compact, count+1)
}

func (s *service) buildItems(poId string, inputs []ItemInput, now time.Time) ([]PurchaseOrderItem, float64, error) {
	if len(inputs) == 0 {
		return nil, 0, errors.New("at least one item is required")
	}
	items := make([]PurchaseOrderItem, 0, len(inputs))
	total := 0.0
	for _, in := range inputs {
		pid := strings.TrimSpace(in.ProductId)
		if pid == "" {
			return nil, 0, errors.New("product_id is required for every item")
		}
		if in.Quantity <= 0 {
			return nil, 0, fmt.Errorf("quantity must be > 0 for product %s", pid)
		}
		if in.UnitPrice < 0 {
			return nil, 0, fmt.Errorf("unit_price cannot be negative for product %s", pid)
		}
		exists, defaultUnit, err := s.repo.ProductUnit(pid)
		if err != nil {
			return nil, 0, err
		}
		if !exists {
			return nil, 0, fmt.Errorf("product '%s' not found", pid)
		}
		unit := strings.TrimSpace(in.Unit)
		if unit == "" {
			unit = defaultUnit
		}
		if unit == "" {
			unit = "pcs"
		}
		subtotal := float64(in.Quantity) * in.UnitPrice
		total += subtotal
		items = append(items, PurchaseOrderItem{
			Id:              uuid.NewString(),
			PurchaseOrderId: poId,
			ProductId:       pid,
			Quantity:        in.Quantity,
			Unit:            unit,
			UnitPrice:       in.UnitPrice,
			Subtotal:        subtotal,
			Notes:           strings.TrimSpace(in.Notes),
			CreatedAt:       now,
		})
	}
	return items, total, nil
}

func (s *service) ensurePRApproved(prId, action string) error {
	if s.prSvc == nil {
		return errors.New("purchase request service is not configured")
	}
	pr, err := s.prSvc.GetById(prId)
	if err != nil {
		return err
	}
	return common.EnsureFinalApproved(s.approvalSvc, "purchase request", pr.PrNo, pr.Status, pr.ApprovalRequestId, pr.ApprovalRequest, action)
}

func (s *service) List(filter Filter) ([]PurchaseOrder, error) {
	return s.repo.List(filter)
}

func (s *service) GetById(id string) (*PurchaseOrder, error) {
	return s.repo.GetById(id)
}

func (s *service) Create(actor common.ActorInfo, req *CreateRequest) (*PurchaseOrder, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	supplier := strings.TrimSpace(req.SupplierName)
	if supplier == "" {
		return nil, errors.New("supplier_name is required")
	}

	var prId *string
	if req.PurchaseRequestId != nil && strings.TrimSpace(*req.PurchaseRequestId) != "" {
		pid := strings.TrimSpace(*req.PurchaseRequestId)
		if err := s.ensurePRApproved(pid, "creating a PO"); err != nil {
			return nil, err
		}
		prId = &pid
	}

	var whId *string
	if req.WarehouseId != nil && strings.TrimSpace(*req.WarehouseId) != "" {
		wid := strings.TrimSpace(*req.WarehouseId)
		ok, err := s.repo.WarehouseExists(wid)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errors.New("warehouse not found")
		}
		whId = &wid
	}

	currency, err := common.NormalizeCurrency(req.Currency)
	if err != nil {
		return nil, err
	}
	orderDate, err := common.NormalizeDateISO(req.OrderDate, true)
	if err != nil {
		return nil, err
	}
	expectedDate, err := common.NormalizeDateISO(req.ExpectedDate, false)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	id := uuid.NewString()
	items, total, err := s.buildItems(id, req.Items, now)
	if err != nil {
		return nil, err
	}

	po := &PurchaseOrder{
		Id:                id,
		PoNo:              s.generateNo(orderDate),
		PurchaseRequestId: prId,
		WarehouseId:       whId,
		SupplierName:      supplier,
		SupplierContact:   strings.TrimSpace(req.SupplierContact),
		Currency:          currency,
		TotalAmount:       total,
		OrderDate:         orderDate,
		ExpectedDate:      expectedDate,
		Status:            common.StatusDraft,
		Notes:             strings.TrimSpace(req.Notes),
		CreatedById:       common.StrPtrIfNotEmpty(actor.UserId),
		CreatedByName:     common.ActorDisplayName(actor),
		CreatedByRole:     strings.TrimSpace(actor.Role),
		Items:             items,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.repo.Create(po); err != nil {
		return nil, err
	}
	if req.AutoSubmit {
		return s.Submit(id, actor)
	}
	return s.repo.GetById(id)
}

func (s *service) Update(id string, req *UpdateRequest) (*PurchaseOrder, error) {
	po, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if po.Status != common.StatusDraft && po.Status != common.StatusRejected {
		return nil, fmt.Errorf("cannot edit purchase order in status '%s'", po.Status)
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.PurchaseRequestId != nil {
		pid := strings.TrimSpace(*req.PurchaseRequestId)
		if pid == "" {
			po.PurchaseRequestId = nil
		} else {
			if err := s.ensurePRApproved(pid, "linking to a PO"); err != nil {
				return nil, err
			}
			po.PurchaseRequestId = &pid
		}
	}
	if req.WarehouseId != nil {
		wid := strings.TrimSpace(*req.WarehouseId)
		if wid == "" {
			po.WarehouseId = nil
		} else {
			ok, err := s.repo.WarehouseExists(wid)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New("warehouse not found")
			}
			po.WarehouseId = &wid
		}
	}
	if req.SupplierName != nil {
		sup := strings.TrimSpace(*req.SupplierName)
		if sup == "" {
			return nil, errors.New("supplier_name cannot be empty")
		}
		po.SupplierName = sup
	}
	if req.SupplierContact != nil {
		po.SupplierContact = strings.TrimSpace(*req.SupplierContact)
	}
	if req.Currency != nil {
		cur, err := common.NormalizeCurrency(*req.Currency)
		if err != nil {
			return nil, err
		}
		po.Currency = cur
	}
	if req.OrderDate != nil {
		d, err := common.NormalizeDateISO(*req.OrderDate, true)
		if err != nil {
			return nil, err
		}
		po.OrderDate = d
	}
	if req.ExpectedDate != nil {
		d, err := common.NormalizeDateISO(*req.ExpectedDate, false)
		if err != nil {
			return nil, err
		}
		po.ExpectedDate = d
	}
	if req.Notes != nil {
		po.Notes = strings.TrimSpace(*req.Notes)
	}

	now := time.Now()
	replaceItems := req.Items != nil
	if replaceItems {
		items, total, err := s.buildItems(po.Id, req.Items, now)
		if err != nil {
			return nil, err
		}
		po.Items = items
		po.TotalAmount = total
	}
	po.UpdatedAt = now
	if err := s.repo.Update(po, replaceItems); err != nil {
		return nil, err
	}
	return s.repo.GetById(po.Id)
}

func (s *service) Submit(id string, actor common.ActorInfo) (*PurchaseOrder, error) {
	po, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if po.Status != common.StatusDraft && po.Status != common.StatusRejected {
		return nil, fmt.Errorf("cannot submit purchase order in status '%s'", po.Status)
	}
	if len(po.Items) == 0 {
		return nil, errors.New("purchase order must have at least one item")
	}

	title := fmt.Sprintf("Purchase Order %s (%s)", po.PoNo, po.SupplierName)
	ar, autoApproved, err := common.SubmitToWorkflow(s.approvalSvc, common.SubModulePO, po.Id, title, po.Notes, actor)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	po.SubmittedAt = &now
	po.RejectedAt = nil
	po.UpdatedAt = now
	if autoApproved {
		po.Status = common.StatusApproved
		po.ApprovedAt = &now
		po.ApprovalRequestId = nil
	} else {
		arId := ar.Id
		po.Status = common.StatusPendingApproval
		po.ApprovalRequestId = &arId
	}

	if err := s.repo.Update(po, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(po.Id)
}

func (s *service) ActOnApproval(id string, actor common.ActorInfo, req *common.ApprovalActionRequest) (*PurchaseOrder, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	po, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if po.Status != common.StatusPendingApproval || po.ApprovalRequestId == nil || *po.ApprovalRequestId == "" {
		return nil, fmt.Errorf("purchase order %s is not pending approval", po.PoNo)
	}

	ar, err := s.approvalSvc.ActOnRequest(*po.ApprovalRequestId, common.ToApprovalCaller(actor), &approval.DecisionInput{
		Decision: req.Decision,
		Note:     req.Note,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	switch ar.Status {
	case approval.RequestStatusApproved:
		po.Status = common.StatusApproved
		po.ApprovedAt = &now
	case approval.RequestStatusRejected:
		po.Status = common.StatusRejected
		po.RejectedAt = &now
	}
	po.UpdatedAt = now
	if err := s.repo.Update(po, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(po.Id)
}

func (s *service) Cancel(id string) (*PurchaseOrder, error) {
	po, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if po.Status == common.StatusApproved {
		return nil, errors.New("cannot cancel an approved purchase order")
	}
	if po.Status == common.StatusCancelled {
		return po, nil
	}
	if po.Status == common.StatusPendingApproval && po.ApprovalRequestId != nil && *po.ApprovalRequestId != "" {
		if _, err := s.approvalSvc.CancelRequest(*po.ApprovalRequestId); err != nil {
			return nil, err
		}
	}
	po.Status = common.StatusCancelled
	po.UpdatedAt = time.Now()
	if err := s.repo.Update(po, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(po.Id)
}

func (s *service) Delete(id string) error {
	po, err := s.repo.GetById(id)
	if err != nil {
		return err
	}
	if po.Status != common.StatusDraft && po.Status != common.StatusRejected && po.Status != common.StatusCancelled {
		return fmt.Errorf("cannot delete purchase order in status '%s'", po.Status)
	}
	return s.repo.Delete(id)
}
