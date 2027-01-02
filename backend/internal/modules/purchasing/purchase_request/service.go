package purchase_request

import (
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/purchasing/common"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	List(filter Filter) ([]PurchaseRequest, error)
	GetById(id string) (*PurchaseRequest, error)
	Create(actor common.ActorInfo, req *CreateRequest) (*PurchaseRequest, error)
	Update(id string, req *UpdateRequest) (*PurchaseRequest, error)
	Submit(id string, actor common.ActorInfo) (*PurchaseRequest, error)
	ActOnApproval(id string, actor common.ActorInfo, req *common.ApprovalActionRequest) (*PurchaseRequest, error)
	Cancel(id string) (*PurchaseRequest, error)
	Delete(id string) error
}

type service struct {
	repo        Repository
	approvalSvc approval.Service
}

func NewService(repo Repository, approvalSvc approval.Service) Service {
	return &service{repo: repo, approvalSvc: approvalSvc}
}

func (s *service) generateNo(requestDate string) string {
	compact := strings.ReplaceAll(requestDate, "-", "")
	count, err := s.repo.CountByDate(compact)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("PR-%s-%s", compact, short)
	}
	return fmt.Sprintf("PR-%s-%03d", compact, count+1)
}

func (s *service) buildItems(prId string, inputs []ItemInput, now time.Time) ([]PurchaseRequestItem, error) {
	if len(inputs) == 0 {
		return nil, errors.New("at least one item is required")
	}
	items := make([]PurchaseRequestItem, 0, len(inputs))
	for _, in := range inputs {
		pid := strings.TrimSpace(in.ProductId)
		if pid == "" {
			return nil, errors.New("product_id is required for every item")
		}
		if in.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be > 0 for product %s", pid)
		}
		exists, defaultUnit, err := s.repo.ProductUnit(pid)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, fmt.Errorf("product '%s' not found", pid)
		}
		unit := strings.TrimSpace(in.Unit)
		if unit == "" {
			unit = defaultUnit
		}
		if unit == "" {
			unit = "pcs"
		}
		items = append(items, PurchaseRequestItem{
			Id:                uuid.NewString(),
			PurchaseRequestId: prId,
			ProductId:         pid,
			Quantity:          in.Quantity,
			Unit:              unit,
			Notes:             strings.TrimSpace(in.Notes),
			CreatedAt:         now,
		})
	}
	return items, nil
}

func (s *service) List(filter Filter) ([]PurchaseRequest, error) {
	return s.repo.List(filter)
}

func (s *service) GetById(id string) (*PurchaseRequest, error) {
	return s.repo.GetById(id)
}

func (s *service) Create(actor common.ActorInfo, req *CreateRequest) (*PurchaseRequest, error) {
	if req == nil {
		return nil, errors.New("request body is required")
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

	reqDate, err := common.NormalizeDateISO(req.RequestDate, true)
	if err != nil {
		return nil, err
	}
	neededDate, err := common.NormalizeDateISO(req.NeededDate, false)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	id := uuid.NewString()
	items, err := s.buildItems(id, req.Items, now)
	if err != nil {
		return nil, err
	}

	pr := &PurchaseRequest{
		Id:              id,
		PrNo:            s.generateNo(reqDate),
		WarehouseId:     whId,
		RequestDate:     reqDate,
		NeededDate:      neededDate,
		Status:          common.StatusDraft,
		Notes:           strings.TrimSpace(req.Notes),
		RequestedById:   common.StrPtrIfNotEmpty(actor.UserId),
		RequestedByName: common.ActorDisplayName(actor),
		RequestedByRole: strings.TrimSpace(actor.Role),
		Items:           items,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.Create(pr); err != nil {
		return nil, err
	}
	if req.AutoSubmit {
		return s.Submit(id, actor)
	}
	return s.repo.GetById(id)
}

func (s *service) Update(id string, req *UpdateRequest) (*PurchaseRequest, error) {
	pr, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pr.Status != common.StatusDraft && pr.Status != common.StatusRejected {
		return nil, fmt.Errorf("cannot edit purchase request in status '%s'", pr.Status)
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.WarehouseId != nil {
		wid := strings.TrimSpace(*req.WarehouseId)
		if wid == "" {
			pr.WarehouseId = nil
		} else {
			ok, err := s.repo.WarehouseExists(wid)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New("warehouse not found")
			}
			pr.WarehouseId = &wid
		}
	}
	if req.RequestDate != nil {
		d, err := common.NormalizeDateISO(*req.RequestDate, true)
		if err != nil {
			return nil, err
		}
		pr.RequestDate = d
	}
	if req.NeededDate != nil {
		d, err := common.NormalizeDateISO(*req.NeededDate, false)
		if err != nil {
			return nil, err
		}
		pr.NeededDate = d
	}
	if req.Notes != nil {
		pr.Notes = strings.TrimSpace(*req.Notes)
	}

	now := time.Now()
	replaceItems := req.Items != nil
	if replaceItems {
		items, err := s.buildItems(pr.Id, req.Items, now)
		if err != nil {
			return nil, err
		}
		pr.Items = items
	}
	pr.UpdatedAt = now
	if err := s.repo.Update(pr, replaceItems); err != nil {
		return nil, err
	}
	return s.repo.GetById(pr.Id)
}

func (s *service) Submit(id string, actor common.ActorInfo) (*PurchaseRequest, error) {
	pr, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pr.Status != common.StatusDraft && pr.Status != common.StatusRejected {
		return nil, fmt.Errorf("cannot submit purchase request in status '%s'", pr.Status)
	}
	if len(pr.Items) == 0 {
		return nil, errors.New("purchase request must have at least one item")
	}

	title := fmt.Sprintf("Purchase Request %s", pr.PrNo)
	ar, autoApproved, err := common.SubmitToWorkflow(s.approvalSvc, common.SubModulePR, pr.Id, title, pr.Notes, actor)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	pr.SubmittedAt = &now
	pr.RejectedAt = nil
	pr.UpdatedAt = now
	if autoApproved {
		pr.Status = common.StatusApproved
		pr.ApprovedAt = &now
		pr.ApprovalRequestId = nil
	} else {
		arId := ar.Id
		pr.Status = common.StatusPendingApproval
		pr.ApprovalRequestId = &arId
	}

	if err := s.repo.Update(pr, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pr.Id)
}

func (s *service) ActOnApproval(id string, actor common.ActorInfo, req *common.ApprovalActionRequest) (*PurchaseRequest, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	pr, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pr.Status != common.StatusPendingApproval || pr.ApprovalRequestId == nil || *pr.ApprovalRequestId == "" {
		return nil, fmt.Errorf("purchase request %s is not pending approval", pr.PrNo)
	}

	ar, err := s.approvalSvc.ActOnRequest(*pr.ApprovalRequestId, common.ToApprovalCaller(actor), &approval.DecisionInput{
		Decision: req.Decision,
		Note:     req.Note,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	switch ar.Status {
	case approval.RequestStatusApproved:
		pr.Status = common.StatusApproved
		pr.ApprovedAt = &now
	case approval.RequestStatusRejected:
		pr.Status = common.StatusRejected
		pr.RejectedAt = &now
	}
	pr.UpdatedAt = now
	if err := s.repo.Update(pr, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pr.Id)
}

func (s *service) Cancel(id string) (*PurchaseRequest, error) {
	pr, err := s.repo.GetById(id)
	if err != nil {
		return nil, err
	}
	if pr.Status == common.StatusApproved {
		return nil, errors.New("cannot cancel an approved purchase request")
	}
	if pr.Status == common.StatusCancelled {
		return pr, nil
	}
	if pr.Status == common.StatusPendingApproval && pr.ApprovalRequestId != nil && *pr.ApprovalRequestId != "" {
		if _, err := s.approvalSvc.CancelRequest(*pr.ApprovalRequestId); err != nil {
			return nil, err
		}
	}
	pr.Status = common.StatusCancelled
	pr.UpdatedAt = time.Now()
	if err := s.repo.Update(pr, false); err != nil {
		return nil, err
	}
	return s.repo.GetById(pr.Id)
}

func (s *service) Delete(id string) error {
	pr, err := s.repo.GetById(id)
	if err != nil {
		return err
	}
	if pr.Status != common.StatusDraft && pr.Status != common.StatusRejected && pr.Status != common.StatusCancelled {
		return fmt.Errorf("cannot delete purchase request in status '%s'", pr.Status)
	}
	return s.repo.Delete(id)
}
