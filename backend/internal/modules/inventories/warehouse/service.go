package warehouse

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	// Warehouses
	ListWarehouses(filter WarehouseFilter) ([]Warehouse, error)
	GetWarehouseById(id string) (*Warehouse, error)
	CreateWarehouse(req *CreateWarehouseRequest, actor ActorInfo) (*Warehouse, error)
	UpdateWarehouse(id string, req *UpdateWarehouseRequest) (*Warehouse, error)
	DeleteWarehouse(id string) error

	// Warehouse Stocks & Movements
	GetWarehouseStocks(warehouseId, search string) ([]WarehouseStock, error)
	AdjustStock(warehouseId string, req *AdjustStockRequest, actor ActorInfo) (*WarehouseStock, error)
	ListMovements(filter MovementFilter) ([]WarehouseStockMovement, error)

	// Warehouse Transfers
	ListTransfers(filter TransferFilter) ([]WarehouseTransfer, error)
	GetTransferById(id string) (*WarehouseTransfer, error)
	CreateTransfer(actor ActorInfo, req *CreateTransferRequest) (*WarehouseTransfer, error)
	UpdateTransfer(id string, req *UpdateTransferRequest) (*WarehouseTransfer, error)
	CompleteTransfer(id string, actor ActorInfo) (*WarehouseTransfer, error)
	CancelTransfer(id string) (*WarehouseTransfer, error)
	DeleteTransfer(id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func strPtrIfNotEmpty(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func todayISO() string {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return time.Now().In(loc).Format("2006-01-02")
}

func normalizeDateISO(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return todayISO(), nil
	}
	if len(s) >= 10 {
		s = s[:10]
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", fmt.Errorf("invalid date format '%s', expected YYYY-MM-DD", raw)
	}
	return s, nil
}

// --- Warehouses ---

func (s *service) generateWarehouseCode() string {
	const prefix = "GD"
	count, err := s.repo.CountWarehousesByPrefix(prefix)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("%s-%s", prefix, short)
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1)
}

func (s *service) ListWarehouses(filter WarehouseFilter) ([]Warehouse, error) {
	list, err := s.repo.ListWarehouses(filter)
	if err != nil {
		return nil, err
	}
	if sums, err := s.repo.GetStockSummariesByWarehouse(); err == nil {
		for i := range list {
			pair := sums[list[i].Id]
			list[i].ItemCount = pair[0]
			list[i].TotalQty = pair[1]
		}
	}
	return list, nil
}

func (s *service) GetWarehouseById(id string) (*Warehouse, error) {
	w, err := s.repo.GetWarehouseById(id)
	if err != nil {
		return nil, err
	}
	if sums, err := s.repo.GetStockSummariesByWarehouse(); err == nil {
		pair := sums[w.Id]
		w.ItemCount = pair[0]
		w.TotalQty = pair[1]
	}
	return w, nil
}

func (s *service) CreateWarehouse(req *CreateWarehouseRequest, actor ActorInfo) (*Warehouse, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		code = s.generateWarehouseCode()
	}
	if existing, err := s.repo.GetWarehouseByCode(code); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("warehouse code '%s' is already in use", code)
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	now := time.Now()
	w := &Warehouse{
		Id:          uuid.NewString(),
		Code:        code,
		Name:        name,
		Location:    strings.TrimSpace(req.Location),
		Description: strings.TrimSpace(req.Description),
		PicUserId:   strPtrIfNotEmpty(actor.UserId),
		PicName:     actorDisplayName(actor),
		IsDefault:   req.IsDefault,
		IsActive:    isActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateWarehouse(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *service) UpdateWarehouse(id string, req *UpdateWarehouseRequest) (*Warehouse, error) {
	w, err := s.repo.GetWarehouseById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*req.Code))
		if code == "" {
			return nil, errors.New("code cannot be empty")
		}
		if !strings.EqualFold(code, w.Code) {
			if existing, err := s.repo.GetWarehouseByCode(code); err != nil {
				return nil, err
			} else if existing != nil && existing.Id != w.Id {
				return nil, fmt.Errorf("warehouse code '%s' is already in use", code)
			}
			w.Code = code
		}
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		w.Name = name
	}
	if req.Location != nil {
		w.Location = strings.TrimSpace(*req.Location)
	}
	if req.Description != nil {
		w.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsDefault != nil {
		w.IsDefault = *req.IsDefault
	}
	if req.IsActive != nil {
		w.IsActive = *req.IsActive
	}
	w.UpdatedAt = time.Now()
	if err := s.repo.UpdateWarehouse(w); err != nil {
		return nil, err
	}
	return s.GetWarehouseById(w.Id)
}

func (s *service) DeleteWarehouse(id string) error {
	if _, err := s.repo.GetWarehouseById(id); err != nil {
		return err
	}
	hasStock, err := s.repo.HasNonZeroStock(id)
	if err != nil {
		return err
	}
	if hasStock {
		return errors.New("cannot delete warehouse: still holds stock")
	}
	return s.repo.DeleteWarehouse(id)
}

// --- Warehouse Stocks ---

func (s *service) GetWarehouseStocks(warehouseId, search string) ([]WarehouseStock, error) {
	if _, err := s.repo.GetWarehouseById(warehouseId); err != nil {
		return nil, err
	}
	return s.repo.GetWarehouseStocks(warehouseId, search)
}

func (s *service) AdjustStock(warehouseId string, req *AdjustStockRequest, actor ActorInfo) (*WarehouseStock, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if _, err := s.repo.GetWarehouseById(warehouseId); err != nil {
		return nil, err
	}
	exists, err := s.repo.ProductExists(strings.TrimSpace(req.ProductId))
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("product not found")
	}
	return s.repo.AdjustStock(warehouseId, req, actor)
}

func (s *service) ListMovements(filter MovementFilter) ([]WarehouseStockMovement, error) {
	return s.repo.ListMovements(filter)
}

// --- Warehouse Transfers ---

func (s *service) generateTransferNo(transferDate string) string {
	compact := strings.ReplaceAll(transferDate, "-", "")
	count, err := s.repo.CountTransfersByDate(compact)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("TRF-%s-%s", compact, short)
	}
	return fmt.Sprintf("TRF-%s-%03d", compact, count+1)
}

func (s *service) buildTransferItems(transferId string, inputs []TransferItemInput, now time.Time) ([]WarehouseTransferItem, error) {
	if len(inputs) == 0 {
		return nil, errors.New("at least one transfer item is required")
	}
	// Aggregate duplicate product rows so stock deduction is always exact.
	mergedQty := make(map[string]int, len(inputs))
	mergedNote := make(map[string]string, len(inputs))
	order := make([]string, 0, len(inputs))

	for _, in := range inputs {
		pid := strings.TrimSpace(in.ProductId)
		if pid == "" {
			return nil, errors.New("product_id is required for every transfer item")
		}
		if in.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be > 0 for product %s", pid)
		}
		exists, err := s.repo.ProductExists(pid)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, fmt.Errorf("product '%s' not found", pid)
		}
		if _, seen := mergedQty[pid]; !seen {
			order = append(order, pid)
		}
		mergedQty[pid] += in.Quantity
		if n := strings.TrimSpace(in.Notes); n != "" {
			mergedNote[pid] = n
		}
	}

	items := make([]WarehouseTransferItem, 0, len(order))
	for _, pid := range order {
		items = append(items, WarehouseTransferItem{
			Id:         uuid.NewString(),
			TransferId: transferId,
			ProductId:  pid,
			Quantity:   mergedQty[pid],
			Notes:      mergedNote[pid],
			CreatedAt:  now,
		})
	}
	return items, nil
}

func (s *service) ListTransfers(filter TransferFilter) ([]WarehouseTransfer, error) {
	return s.repo.ListTransfers(filter)
}

func (s *service) GetTransferById(id string) (*WarehouseTransfer, error) {
	return s.repo.GetTransferById(id)
}

func (s *service) CreateTransfer(actor ActorInfo, req *CreateTransferRequest) (*WarehouseTransfer, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	fromId := strings.TrimSpace(req.FromWarehouseId)
	toId := strings.TrimSpace(req.ToWarehouseId)
	if fromId == "" || toId == "" {
		return nil, errors.New("from_warehouse_id and to_warehouse_id are required")
	}
	if fromId == toId {
		return nil, errors.New("source and destination warehouse cannot be the same")
	}
	if _, err := s.repo.GetWarehouseById(fromId); err != nil {
		return nil, fmt.Errorf("source warehouse not found: %w", err)
	}
	if _, err := s.repo.GetWarehouseById(toId); err != nil {
		return nil, fmt.Errorf("destination warehouse not found: %w", err)
	}

	trDate, err := normalizeDateISO(req.TransferDate)
	if err != nil {
		return nil, err
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != TransferStatusPending {
		status = TransferStatusDraft
	}

	now := time.Now()
	id := uuid.NewString()
	items, err := s.buildTransferItems(id, req.Items, now)
	if err != nil {
		return nil, err
	}

	tr := &WarehouseTransfer{
		Id:              id,
		TransferNo:      s.generateTransferNo(trDate),
		FromWarehouseId: fromId,
		ToWarehouseId:   toId,
		TransferDate:    trDate,
		Status:          status,
		Notes:           strings.TrimSpace(req.Notes),
		RequestedById:   strPtrIfNotEmpty(actor.UserId),
		RequestedByName: actorDisplayName(actor),
		RequestedByRole: strings.TrimSpace(actor.Role),
		Items:           items,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateTransfer(tr); err != nil {
		return nil, err
	}
	if req.AutoComplete {
		return s.repo.CompleteTransfer(id, actor, time.Now())
	}
	return s.repo.GetTransferById(id)
}

func (s *service) UpdateTransfer(id string, req *UpdateTransferRequest) (*WarehouseTransfer, error) {
	tr, err := s.repo.GetTransferById(id)
	if err != nil {
		return nil, err
	}
	if tr.Status == TransferStatusCompleted || tr.Status == TransferStatusCancelled {
		return nil, fmt.Errorf("cannot edit transfer in status '%s'", tr.Status)
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}

	if req.FromWarehouseId != nil && strings.TrimSpace(*req.FromWarehouseId) != "" {
		fid := strings.TrimSpace(*req.FromWarehouseId)
		if _, err := s.repo.GetWarehouseById(fid); err != nil {
			return nil, fmt.Errorf("source warehouse not found: %w", err)
		}
		tr.FromWarehouseId = fid
	}
	if req.ToWarehouseId != nil && strings.TrimSpace(*req.ToWarehouseId) != "" {
		tid := strings.TrimSpace(*req.ToWarehouseId)
		if _, err := s.repo.GetWarehouseById(tid); err != nil {
			return nil, fmt.Errorf("destination warehouse not found: %w", err)
		}
		tr.ToWarehouseId = tid
	}
	if tr.FromWarehouseId == tr.ToWarehouseId {
		return nil, errors.New("source and destination warehouse cannot be the same")
	}
	if req.TransferDate != nil {
		td, err := normalizeDateISO(*req.TransferDate)
		if err != nil {
			return nil, err
		}
		tr.TransferDate = td
	}
	if req.Notes != nil {
		tr.Notes = strings.TrimSpace(*req.Notes)
	}
	if req.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if st == TransferStatusDraft || st == TransferStatusPending {
			tr.Status = st
		}
	}

	now := time.Now()
	replaceItems := req.Items != nil
	if replaceItems {
		items, err := s.buildTransferItems(tr.Id, req.Items, now)
		if err != nil {
			return nil, err
		}
		tr.Items = items
	}
	tr.UpdatedAt = now
	if err := s.repo.UpdateTransfer(tr, replaceItems); err != nil {
		return nil, err
	}
	return s.repo.GetTransferById(tr.Id)
}

func (s *service) CompleteTransfer(id string, actor ActorInfo) (*WarehouseTransfer, error) {
	return s.repo.CompleteTransfer(id, actor, time.Now())
}

func (s *service) CancelTransfer(id string) (*WarehouseTransfer, error) {
	tr, err := s.repo.GetTransferById(id)
	if err != nil {
		return nil, err
	}
	if tr.Status == TransferStatusCompleted {
		return nil, errors.New("cannot cancel an already completed transfer")
	}
	if tr.Status == TransferStatusCancelled {
		return tr, nil
	}
	tr.Status = TransferStatusCancelled
	tr.UpdatedAt = time.Now()
	if err := s.repo.UpdateTransfer(tr, false); err != nil {
		return nil, err
	}
	return s.repo.GetTransferById(tr.Id)
}

func (s *service) DeleteTransfer(id string) error {
	tr, err := s.repo.GetTransferById(id)
	if err != nil {
		return err
	}
	if tr.Status == TransferStatusCompleted {
		return errors.New("cannot delete a completed transfer")
	}
	return s.repo.DeleteTransfer(id)
}
