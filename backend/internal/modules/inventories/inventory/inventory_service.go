package inventory

import (
	"citramascoweb-backend/internal/dto"
	"time"

	"github.com/google/uuid"
)

type inventoryService struct {
	repo InventoryRepositoryInterface
}

// NewInventoryService constructs an inventoryService backed by the given repository.
func NewInventoryService(repo InventoryRepositoryInterface) *inventoryService {
	return &inventoryService{repo: repo}
}

// ListItems returns all inventory items from the repository.
func (s *inventoryService) ListItems() ([]InventoryItem, error) {
	return s.repo.GetItems()
}

// CreateItem persists a new active inventory item and, when CurrentStock > 0, records
// an opening stock-in transaction with reference "OPENING".
func (s *inventoryService) CreateItem(req *dto.CreateItemRequest) (*InventoryItem, error) {
	now := time.Now()
	item := &InventoryItem{
		Id:           uuid.New().String(),
		Name:         req.Name,
		Category:     req.Category,
		Unit:         req.Unit,
		CurrentStock: req.CurrentStock,
		ReorderLevel: req.ReorderLevel,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateItem(item); err != nil {
		return nil, err
	}

	// Record initial stock as an opening stock-in transaction
	if item.CurrentStock > 0 {
		openingTx := &InventoryTransaction{
			Id:           uuid.New().String(),
			ItemId:       item.Id,
			Type:         TransactionTypeStockIn,
			Quantity:     item.CurrentStock,
			BalanceAfter: item.CurrentStock,
			Reference:    "OPENING",
			Note:         "Opening stock",
			CreatedAt:    now,
		}
		_ = s.repo.CreateTransaction(openingTx)
	}

	return item, nil
}

// UpdateItem fetches the existing item by id and applies non-empty/non-zero fields from req.
func (s *inventoryService) UpdateItem(req *dto.UpdateItemRequest, id string) error {
	item, err := s.repo.GetItemById(id)
	if err != nil {
		return err
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Category != "" {
		item.Category = req.Category
	}
	if req.Unit != "" {
		item.Unit = req.Unit
	}
	if req.ReorderLevel != 0 {
		item.ReorderLevel = req.ReorderLevel
	}
	if req.Status != "" {
		item.Status = req.Status
	}
	item.UpdatedAt = time.Now()
	return s.repo.UpdateItem(item, id)
}

// DeleteItem deletes the inventory item matching id via the repository.
func (s *inventoryService) DeleteItem(id string) error {
	return s.repo.DeleteItem(id)
}

