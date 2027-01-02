package inventory

import (
	"time"

	"gorm.io/gorm"
)

type InventoryRepositoryInterface interface {
	// Items
	GetItems() ([]InventoryItem, error)
	GetItemById(id string) (*InventoryItem, error)
	CreateItem(item *InventoryItem) error
	UpdateItem(item *InventoryItem, id string) error
	DeleteItem(id string) error
	UpdateItemStock(id string, newStock int) error

	// Transactions
	CreateTransaction(tx *InventoryTransaction) error
	GetTransactions(from time.Time, to time.Time) ([]InventoryTransaction, error)

// Stock Take
	CreateStockTake(st *InventoryStockTake) error
}

type inventoryRepository struct {
	db *gorm.DB
}

// NewInventoryRepository constructs an InventoryRepositoryInterface backed by db.
func NewInventoryRepository(db *gorm.DB) InventoryRepositoryInterface {
	return &inventoryRepository{db: db}
}

// GetItems returns all inventory items ordered ascending by name.
func (r *inventoryRepository) GetItems() ([]InventoryItem, error) {
	var items []InventoryItem
	err := r.db.Order("name asc").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// GetItemById fetches a single inventory item matching id, returning an error if not found.
func (r *inventoryRepository) GetItemById(id string) (*InventoryItem, error) {
	var item InventoryItem
	err := r.db.Where("id = ?", id).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateItem inserts a new inventory item record into the database.
func (r *inventoryRepository) CreateItem(item *InventoryItem) error {
	return r.db.Create(item).Error
}

// UpdateItem applies non-zero fields from item to the inventory item matching id.
func (r *inventoryRepository) UpdateItem(item *InventoryItem, id string) error {
	return r.db.Model(&InventoryItem{}).Where("id = ?", id).Updates(item).Error
}

// DeleteItem deletes the inventory item matching id from the database.
func (r *inventoryRepository) DeleteItem(id string) error {
	return r.db.Where("id = ?", id).Delete(&InventoryItem{}).Error
}

// UpdateItemStock updates the current_stock column for the inventory item matching id.
func (r *inventoryRepository) UpdateItemStock(id string, newStock int) error {
	return r.db.Model(&InventoryItem{}).Where("id = ?", id).Update("current_stock", newStock).Error
}

// CreateTransaction inserts a new inventory transaction record into the database.
func (r *inventoryRepository) CreateTransaction(tx *InventoryTransaction) error {
	return r.db.Create(tx).Error
}

// GetTransactions returns inventory transactions preloaded with their Item, filtered by
// non-zero from/to bounds and ordered newest first.
func (r *inventoryRepository) GetTransactions(from time.Time, to time.Time) ([]InventoryTransaction, error) {
	var txs []InventoryTransaction
	q := r.db.Preload("Item")
	if !from.IsZero() {
		q = q.Where("created_at >= ?", from)
	}
	if !to.IsZero() {
		q = q.Where("created_at <= ?", to)
	}
	err := q.Order("created_at desc").Find(&txs).Error
	if err != nil {
		return nil, err
	}
	return txs, nil
}

// CreateStockTake inserts a new inventory stock take record into the database.
func (r *inventoryRepository) CreateStockTake(stt *InventoryStockTake) error {
	return r.db.Create(stt).Error
}