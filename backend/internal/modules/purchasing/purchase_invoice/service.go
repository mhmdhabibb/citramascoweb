package purchase_invoice

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/purchasing/common"
	"citramascoweb-backend/internal/modules/purchasing/purchase_order"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	List(filter Filter) ([]PurchaseInvoice, error)
	GetById(id string) (*PurchaseInvoice, error)
	Create(actor common.ActorInfo, req *CreateRequest) (*PurchaseInvoice, error)
	Update(id string, req *UpdateRequest) (*PurchaseInvoice, error)
	Submit(id string, actor common.ActorInfo) (*PurchaseInvoice, error)
	ActOnApproval(id string, actor common.ActorInfo, req *common.ApprovalActionRequest) (*PurchaseInvoice, error)
	Print(id string) (*PurchaseInvoice, error)
	Cancel(id string) (*PurchaseInvoice, error)
	Delete(id string) error
}

type service struct {
	repo        Repository
	poSvc       purchase_order.Service
	approvalSvc approval.Service
}

func NewService(repo Repository, poSvc purchase_order.Service, approvalSvc approval.Service) Service {
	return &service{repo: repo, poSvc: poSvc, approvalSvc: approvalSvc}
}

func (s *service) generateNo(invoiceDate string) string {
	compact := strings.ReplaceAll(invoiceDate, "-", "")
	count, err := s.repo.CountByDate(compact)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("PI-%s-%s", compact, short)
	}
	return fmt.Sprintf("PI-%s-%03d", compact, count+1)
}

func (s *service) buildItems(piId string, inputs []ItemInput, now time.Time) ([]PurchaseInvoiceItem, float64, error) {
	if len(inputs) == 0 {
		return nil, 0, errors.New("at least one item is required")
	}
	items := make([]PurchaseInvoiceItem, 0, len(inputs))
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
		items = append(items, PurchaseInvoiceItem{
			Id:                uuid.NewString(),
			PurchaseInvoiceId: piId,
			ProductId:         pid,
			Quantity:          in.Quantity,
			Unit:              unit,
			UnitPrice:         in.UnitPrice,
			Subtotal:          subtotal,
			Notes:             strings.TrimSpace(in.Notes),
			CreatedAt:         now,
		})
	}
	return items, total, nil
}

func (s *service) ensurePOApproved(poId, action string) error {
	if s.poSvc == nil {
		return errors.New("purchase order service is not configured")
	}
	po, err := s.poSvc.GetById(poId)
	if err != nil {
		return err
	}
	return common.EnsureFinalApproved(s.approvalSvc, "purchase order", po.PoNo, po.Status, po.ApprovalRequestId, po.ApprovalRequest, action)
}

func (s *service) List(filter Filter) ([]PurchaseInvoice, error) {
	return s.repo.List(filter)
}

func (s *service) GetById(id string) (*PurchaseInvoice, error) {
	return s.repo.GetById(id)
}

func (s *service) Create(actor common.ActorInfo, req *CreateRequest) (*PurchaseInvoice, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	supplier := strings.TrimSpace(req.SupplierName)
	if supplier == "" {
		return nil, errors.New("supplier_name is required")
	}

	var poId *string
	if req.PurchaseOrderId != nil && strings.TrimSpace(*req.PurchaseOrderId) != "" {
		id := strings.TrimSpace(*req.PurchaseOrderId)
		if err := s.ensurePOApproved(id, "creating an invoice"); err != nil {
			return nil, err
		}
		poId = &id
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
	invoiceDate, err := common.NormalizeDateISO(req.InvoiceDate, true)
	if err != nil {
		return nil, err
	}
	dueDate, err := common.NormalizeDateISO(req.DueDate, false)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	id := uuid.NewString()
	items, total, err := s.buildItems(id, req.Items, now)
	if err != nil {
		return nil, err
	}

	pi := &PurchaseInvoice{
		Id:                id,
		PiNo:              s.generateNo(invoiceDate),
		PurchaseOrderId:   poId,
		WarehouseId:       whId,
		SupplierName:      supplier,
		SupplierContact:   strings.TrimSpace(req.SupplierContact),
		SupplierInvoiceNo: strings.TrimSpace(req.SupplierInvoiceNo),
		Currency:          currency,
		TotalAmount:       total,
		InvoiceDate:       invoiceDate,
		DueDate:           dueDate,
		Status:            common.StatusDraft,
		Notes:             strings.TrimSpace(req.Notes),
		CreatedById:       common.StrPtrIfNotEmpty(actor.UserId),
		CreatedByName:     common.ActorDisplayName(actor),
		CreatedByRole:     strings.TrimSpace(actor.Role),
		Items:             items,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.repo.Create(pi); err != nil {
		return nil, err
	}
	if req.AutoSubmit {
		return s.Submit(id, actor)
	}
	return s.repo.GetById(id)
}

func (s *service) Update(id string, req *UpdateRequest) (*PurchaseInvoice, error) {
	pi, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pi.Status != common.StatusDraft && pi.Status != common.StatusRejected {
		return nil, fmt.Errorf("cannot edit purchase invoice in status '%s'", pi.Status)
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.PurchaseOrderId != nil {
		pid := strings.TrimSpace(*req.PurchaseOrderId)
		if pid == "" {
			pi.PurchaseOrderId = nil
		} else {
			if err := s.ensurePOApproved(pid, "linking to an invoice"); err != nil {
				return nil, err
			}
			pi.PurchaseOrderId = &pid
		}
	}
	if req.WarehouseId != nil {
		wid := strings.TrimSpace(*req.WarehouseId)
		if wid == "" {
			pi.WarehouseId = nil
		} else {
			ok, err := s.repo.WarehouseExists(wid)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New("warehouse not found")
			}
			pi.WarehouseId = &wid
		}
	}
	if req.SupplierName != nil {
		sup := strings.TrimSpace(*req.SupplierName)
		if sup == "" {
			return nil, errors.New("supplier_name cannot be empty")
		}
		pi.SupplierName = sup
	}
	if req.SupplierContact != nil {
		pi.SupplierContact = strings.TrimSpace(*req.SupplierContact)
	}
	if req.SupplierInvoiceNo != nil {
		pi.SupplierInvoiceNo = strings.TrimSpace(*req.SupplierInvoiceNo)
	}
	if req.Currency != nil {
		cur, err := common.NormalizeCurrency(*req.Currency)
		if err != nil {
			return nil, err
		}
		pi.Currency = cur
	}
	if req.InvoiceDate != nil {
		d, err := common.NormalizeDateISO(*req.InvoiceDate, true)
		if err != nil {
			return nil, err
		}
		pi.InvoiceDate = d
	}
	if req.DueDate != nil {
		d, err := common.NormalizeDateISO(*req.DueDate, false)
		if err != nil {
			return nil, err
		}
		pi.DueDate = d
	}
	if req.Notes != nil {
		pi.Notes = strings.TrimSpace(*req.Notes)
	}

	now := time.Now()
	replaceItems := req.Items != nil
	if replaceItems {
		items, total, err := s.buildItems(pi.Id, req.Items, now)
		if err != nil {
			return nil, err
		}
		pi.Items = items
		pi.TotalAmount = total
	}
	pi.UpdatedAt = now
	if err := s.repo.Update(pi, replaceItems); err != nil {
		return nil, err
	}
	return s.repo.GetById(pi.Id)
}

func (s *service) Submit(id string, actor common.ActorInfo) (*PurchaseInvoice, error) {
	pi, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pi.Status != common.StatusDraft && pi.Status != common.StatusRejected {
		return nil, fmt.Errorf("cannot submit purchase invoice in status '%s'", pi.Status)
	}
	if len(pi.Items) == 0 {
		return nil, errors.New("purchase invoice must have at least one item")
	}

	title := fmt.Sprintf("Purchase Invoice %s (%s)", pi.PiNo, pi.SupplierName)
	ar, autoApproved, err := common.SubmitToWorkflow(s.approvalSvc, common.SubModulePI, pi.Id, title, pi.Notes, actor)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	pi.SubmittedAt = &now
	pi.RejectedAt = nil
	pi.UpdatedAt = now
	if autoApproved {
		pi.Status = common.StatusApproved
		pi.ApprovedAt = &now
		pi.ApprovalRequestId = nil
	} else {
		arId := ar.Id
		pi.Status = common.StatusPendingApproval
		pi.ApprovalRequestId = &arId
	}

	if err := s.repo.Update(pi, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pi.Id)
}

func (s *service) ActOnApproval(id string, actor common.ActorInfo, req *common.ApprovalActionRequest) (*PurchaseInvoice, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	pi, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pi.Status != common.StatusPendingApproval || pi.ApprovalRequestId == nil || *pi.ApprovalRequestId == "" {
		return nil, fmt.Errorf("purchase invoice %s is not pending approval", pi.PiNo)
	}

	ar, err := s.approvalSvc.ActOnRequest(*pi.ApprovalRequestId, common.ToApprovalCaller(actor), &approval.DecisionInput{
		Decision: req.Decision,
		Note:     req.Note,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	switch ar.Status {
	case approval.RequestStatusApproved:
		pi.Status = common.StatusApproved
		pi.ApprovedAt = &now
	case approval.RequestStatusRejected:
		pi.Status = common.StatusRejected
		pi.RejectedAt = &now
	}
	pi.UpdatedAt = now
	if err := s.repo.Update(pi, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pi.Id)
}

// Print enforces that a Purchase Invoice can only be printed once it has been approved
// by the final approver in its configured approval workflow.
func (s *service) Print(id string) (*PurchaseInvoice, error) {
	pi, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if err := common.EnsureFinalApproved(s.approvalSvc, "purchase invoice", pi.PiNo, pi.Status, pi.ApprovalRequestId, pi.ApprovalRequest, "printing"); err != nil {
		return nil, err
	}
	now := time.Now()
	pi.PrintedAt = &now
	pi.PrintCount++
	pi.UpdatedAt = now
	if err := s.repo.Update(pi, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pi.Id)
}

func (s *service) Cancel(id string) (*PurchaseInvoice, error) {
	pi, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pi.Status == common.StatusApproved {
		return nil, errors.New("cannot cancel an approved purchase invoice")
	}
	if pi.Status == common.StatusCancelled {
		return pi, nil
	}
	if pi.Status == common.StatusPendingApproval && pi.ApprovalRequestId != nil && *pi.ApprovalRequestId != "" {
		if _, err := s.approvalSvc.CancelRequest(*pi.ApprovalRequestId); err != nil {
			return nil, err
		}
	}
	pi.Status = common.StatusCancelled
	pi.UpdatedAt = time.Now()
	if err := s.repo.Update(pi, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pi.Id)
}

func (s *service) Delete(id string) error {
	pi, err := s.repo.GetById(id)
	if err != nil {
		return err
	}
	if pi.Status != common.StatusDraft && pi.Status != common.StatusRejected && pi.Status != common.StatusCancelled {
		return fmt.Errorf("cannot delete purchase invoice in status '%s'", pi.Status)
	}
	return s.repo.Delete(id)
}
