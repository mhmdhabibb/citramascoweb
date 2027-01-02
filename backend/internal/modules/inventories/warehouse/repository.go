package warehouse

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	// Warehouses
	ListWarehouses(filter WarehouseFilter) ([]Warehouse, error)
	GetWarehouseById(id string) (*Warehouse, error)
	GetWarehouseByCode(code string) (*Warehouse, error)
	CountWarehousesByPrefix(prefix string) (int64, error)
	CreateWarehouse(w *Warehouse) error
	UpdateWarehouse(w *Warehouse) error
	DeleteWarehouse(id string) error
	GetStockSummariesByWarehouse() (map[string][2]int64, error)
	HasNonZeroStock(warehouseId string) (bool, error)

	// Stocks
	GetWarehouseStocks(warehouseId, search string) ([]WarehouseStock, error)
	GetStock(warehouseId, productId string) (*WarehouseStock, error)
	AdjustStock(warehouseId string, req *AdjustStockRequest, actor ActorInfo) (*WarehouseStock, error)
	ProductExists(productId string) (bool, error)

	// Stock Movement History / Audit Trail
	ListMovements(filter MovementFilter) ([]WarehouseStockMovement, error)

	// Transfers
	ListTransfers(filter TransferFilter) ([]WarehouseTransfer, error)
	GetTransferById(id string) (*WarehouseTransfer, error)
	CountTransfersByDate(datePrefix string) (int64, error)
	CreateTransfer(t *WarehouseTransfer) error
	UpdateTransfer(t *WarehouseTransfer, replaceItems bool) error
	CompleteTransfer(transferId string, actor ActorInfo, completedAt time.Time) (*WarehouseTransfer, error)
	DeleteTransfer(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

// --- Warehouses ---

func (r *repository) ListWarehouses(filter WarehouseFilter) ([]Warehouse, error) {
	var list []Warehouse
	q := r.db.Model(&Warehouse{})
	if filter.ActiveOnly {
		q = q.Where("is_active = ?", true)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(code) LIKE ? OR LOWER(name) LIKE ? OR LOWER(location) LIKE ?", like, like, like)
	}
	err := q.Order("is_default DESC, code ASC, name ASC").Find(&list).Error
	return list, err
}

func (r *repository) GetWarehouseById(id string) (*Warehouse, error) {
	var w Warehouse
	if err := r.db.Where("id = ?", id).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("warehouse not found")
		}
		return nil, err
	}
	return &w, nil
}

func (r *repository) GetWarehouseByCode(code string) (*Warehouse, error) {
	var w Warehouse
	if err := r.db.Where("UPPER(code) = ?", strings.ToUpper(strings.TrimSpace(code))).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

func (r *repository) CountWarehousesByPrefix(prefix string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&Warehouse{}).
		Where("UPPER(code) LIKE ?", strings.ToUpper(prefix)+"-%").
		Count(&count).Error
	return count, err
}

func (r *repository) CreateWarehouse(w *Warehouse) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if w.IsDefault {
			if err := tx.Model(&Warehouse{}).Where("is_default = ?", true).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(w).Error
	})
}

func (r *repository) UpdateWarehouse(w *Warehouse) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if w.IsDefault {
			if err := tx.Model(&Warehouse{}).Where("is_default = ? AND id <> ?", true, w.Id).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(w).Error
	})
}

func (r *repository) DeleteWarehouse(id string) error {
	return r.db.Where("id = ?", id).Delete(&Warehouse{}).Error
}

func (r *repository) GetStockSummariesByWarehouse() (map[string][2]int64, error) {
	type sumRow struct {
		WarehouseId string `gorm:"column:warehouse_id"`
		ItemCount   int64  `gorm:"column:item_count"`
		TotalQty    int64  `gorm:"column:total_qty"`
	}
	var rows []sumRow
	err := r.db.Model(&WarehouseStock{}).
		Select("warehouse_id, COUNT(*) AS item_count, COALESCE(SUM(quantity), 0) AS total_qty").
		Where("quantity > 0").
		Group("warehouse_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string][2]int64, len(rows))
	for _, row := range rows {
		out[row.WarehouseId] = [2]int64{row.ItemCount, row.TotalQty}
	}
	return out, nil
}

func (r *repository) HasNonZeroStock(warehouseId string) (bool, error) {
	var count int64
	err := r.db.Model(&WarehouseStock{}).
		Where("warehouse_id = ? AND quantity > 0", warehouseId).
		Count(&count).Error
	return count > 0, err
}

// --- Warehouse Stocks ---

func (r *repository) GetWarehouseStocks(warehouseId, search string) ([]WarehouseStock, error) {
	var stocks []WarehouseStock
	q := r.db.Model(&WarehouseStock{}).
		Preload("Product").
		Preload("Product.Category").
		Preload("Warehouse").
		Where("warehouse_stocks.warehouse_id = ?", warehouseId)
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Joins("JOIN products p ON p.id = warehouse_stocks.product_id AND p.deleted_at IS NULL").
			Where("LOWER(p.name) LIKE ? OR LOWER(p.code) LIKE ?", like, like)
	}
	err := q.Order("warehouse_stocks.updated_at DESC").Find(&stocks).Error
	return stocks, err
}

func (r *repository) GetStock(warehouseId, productId string) (*WarehouseStock, error) {
	var st WarehouseStock
	err := r.db.Preload("Product").Preload("Product.Category").
		Where("warehouse_id = ? AND product_id = ?", warehouseId, productId).
		First(&st).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &st, nil
}

func (r *repository) ProductExists(productId string) (bool, error) {
	var count int64
	err := r.db.Table("products").Where("id = ? AND deleted_at IS NULL", productId).Count(&count).Error
	return count > 0, err
}

func actorUserIdPtr(userId string) *string {
	t := strings.TrimSpace(userId)
	if t == "" {
		return nil
	}
	return &t
}

func actorDisplayName(actor ActorInfo) string {
	if n := strings.TrimSpace(actor.Name); n != "" {
		return n
	}
	return strings.TrimSpace(actor.UserId)
}

func (r *repository) AdjustStock(warehouseId string, req *AdjustStockRequest, actor ActorInfo) (*WarehouseStock, error) {
	var result WarehouseStock
	err := r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		var st WarehouseStock
		err := tx.Where("warehouse_id = ? AND product_id = ?", warehouseId, req.ProductId).First(&st).Error
		exists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if !exists {
			st = WarehouseStock{
				Id:          uuid.NewString(),
				WarehouseId: warehouseId,
				ProductId:   req.ProductId,
				Quantity:    0,
				UpdatedAt:   now,
			}
		}

		qtyBefore := st.Quantity
		moveType := MovementStockSet
		moveQty := req.Quantity

		mode := strings.ToLower(strings.TrimSpace(req.Type))
		switch mode {
		case StockAdjustIn:
			if req.Quantity <= 0 {
				return errors.New("quantity must be > 0 for stock-in")
			}
			st.Quantity += req.Quantity
			moveType = MovementStockIn
		case StockAdjustOut:
			if req.Quantity <= 0 {
				return errors.New("quantity must be > 0 for stock-out")
			}
			if st.Quantity < req.Quantity {
				return fmt.Errorf("insufficient stock: available %d, requested %d", st.Quantity, req.Quantity)
			}
			st.Quantity -= req.Quantity
			moveType = MovementStockOut
		case StockAdjustSet:
			if req.Quantity < 0 {
				return errors.New("quantity cannot be negative")
			}
			st.Quantity = req.Quantity
			moveType = MovementStockSet
			moveQty = st.Quantity - qtyBefore
			if moveQty < 0 {
				moveQty = -moveQty
			}
		default:
			return errors.New("type must be 'in', 'out', or 'set'")
		}

		if req.MinStock != nil {
			if *req.MinStock < 0 {
				return errors.New("min_stock cannot be negative")
			}
			st.MinStock = *req.MinStock
		}
		if req.BackupStock != nil {
			if *req.BackupStock < 0 {
				return errors.New("backup_stock cannot be negative")
			}
			st.BackupStock = *req.BackupStock
		}
		st.UpdatedAt = now
		if exists {
			if err := tx.Save(&st).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Create(&st).Error; err != nil {
				return err
			}
		}

		// Record who adjusted stock automatically inside the same transaction.
		mov := WarehouseStockMovement{
			Id:             uuid.NewString(),
			WarehouseId:    warehouseId,
			ProductId:      req.ProductId,
			ReferenceNo:    "ADJ",
			MovementType:   moveType,
			Quantity:       moveQty,
			QuantityBefore: qtyBefore,
			QuantityAfter:  st.Quantity,
			MovedById:      actorUserIdPtr(actor.UserId),
			MovedByName:    actorDisplayName(actor),
			MovedByRole:    strings.TrimSpace(actor.Role),
			CreatedAt:      now,
		}
		if err := tx.Create(&mov).Error; err != nil {
			return err
		}

		result = st
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetStock(result.WarehouseId, result.ProductId)
}

func (r *repository) ListMovements(filter MovementFilter) ([]WarehouseStockMovement, error) {
	var list []WarehouseStockMovement
	q := r.db.Model(&WarehouseStockMovement{}).
		Preload("Warehouse").
		Preload("CounterpartyWarehouse").
		Preload("Product").
		Preload("Product.Category").
		Preload("Product.UnitRef")

	if wid := strings.TrimSpace(filter.WarehouseId); wid != "" {
		q = q.Where("warehouse_stock_movements.warehouse_id = ?", wid)
	}
	if pid := strings.TrimSpace(filter.ProductId); pid != "" {
		q = q.Where("warehouse_stock_movements.product_id = ?", pid)
	}
	if tid := strings.TrimSpace(filter.TransferId); tid != "" {
		q = q.Where("warehouse_stock_movements.transfer_id = ?", tid)
	}
	if mt := strings.ToLower(strings.TrimSpace(filter.MovementType)); mt != "" {
		q = q.Where("LOWER(warehouse_stock_movements.movement_type) = ?", mt)
	}
	if mb := strings.TrimSpace(filter.MovedById); mb != "" {
		q = q.Where("warehouse_stock_movements.moved_by_id = ?", mb)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(warehouse_stock_movements.reference_no) LIKE ? OR LOWER(warehouse_stock_movements.moved_by_name) LIKE ? OR LOWER(warehouse_stock_movements.notes) LIKE ?", like, like, like)
	}
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	err := q.Order("warehouse_stock_movements.created_at DESC").Limit(limit).Find(&list).Error
	return list, err
}

// --- Warehouse Transfers ---

func (r *repository) ListTransfers(filter TransferFilter) ([]WarehouseTransfer, error) {
	var list []WarehouseTransfer
	q := r.db.Model(&WarehouseTransfer{}).
		Preload("FromWarehouse").
		Preload("ToWarehouse").
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Category")

	if f := strings.TrimSpace(filter.FromWarehouseId); f != "" {
		q = q.Where("from_warehouse_id = ?", f)
	}
	if t := strings.TrimSpace(filter.ToWarehouseId); t != "" {
		q = q.Where("to_warehouse_id = ?", t)
	}
	if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" && st != "all" {
		q = q.Where("LOWER(status) = ?", st)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(transfer_no) LIKE ? OR LOWER(notes) LIKE ?", like, like)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *repository) GetTransferById(id string) (*WarehouseTransfer, error) {
	var t WarehouseTransfer
	err := r.db.Preload("FromWarehouse").
		Preload("ToWarehouse").
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Category").
		Where("id = ?", id).
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("warehouse transfer not found")
		}
		return nil, err
	}
	return &t, nil
}

func (r *repository) CountTransfersByDate(datePrefix string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&WarehouseTransfer{}).
		Where("transfer_no LIKE ?", "TRF-"+datePrefix+"-%").
		Count(&count).Error
	return count, err
}

func (r *repository) CreateTransfer(t *WarehouseTransfer) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("FromWarehouse", "ToWarehouse", "Items").Create(t).Error; err != nil {
			return err
		}
		for i := range t.Items {
			item := t.Items[i]
			item.TransferId = t.Id
			if err := tx.Omit("Product").Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) UpdateTransfer(t *WarehouseTransfer, replaceItems bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("FromWarehouse", "ToWarehouse", "Items").Save(t).Error; err != nil {
			return err
		}
		if replaceItems {
			if err := tx.Where("transfer_id = ?", t.Id).Delete(&WarehouseTransferItem{}).Error; err != nil {
				return err
			}
			for i := range t.Items {
				item := t.Items[i]
				item.TransferId = t.Id
				if err := tx.Omit("Product").Create(&item).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// CompleteTransfer atomically moves stock for every line item from FromWarehouseId to ToWarehouseId
// and records immutable transfer_out / transfer_in movement rows attributed to actor.
func (r *repository) CompleteTransfer(transferId string, actor ActorInfo, completedAt time.Time) (*WarehouseTransfer, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var tr WarehouseTransfer
		if err := tx.Preload("Items").Where("id = ?", transferId).First(&tr).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("warehouse transfer not found")
			}
			return err
		}
		if tr.Status == TransferStatusCompleted {
			return errors.New("transfer is already completed")
		}
		if tr.Status == TransferStatusCancelled {
			return errors.New("cannot complete a cancelled transfer")
		}
		if len(tr.Items) == 0 {
			return errors.New("transfer has no items")
		}
		if tr.FromWarehouseId == tr.ToWarehouseId {
			return errors.New("source and destination warehouse cannot be the same")
		}

		movedById := actorUserIdPtr(actor.UserId)
		movedByName := actorDisplayName(actor)
		movedByRole := strings.TrimSpace(actor.Role)
		trId := tr.Id
		fromWhId := tr.FromWarehouseId
		toWhId := tr.ToWarehouseId

		for _, item := range tr.Items {
			// Deduct from source warehouse
			var src WarehouseStock
			err := tx.Where("warehouse_id = ? AND product_id = ?", tr.FromWarehouseId, item.ProductId).First(&src).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("insufficient stock in source warehouse for product %s (available 0, requested %d)", item.ProductId, item.Quantity)
				}
				return err
			}
			if src.Quantity < item.Quantity {
				return fmt.Errorf("insufficient stock in source warehouse for product %s (available %d, requested %d)", item.ProductId, src.Quantity, item.Quantity)
			}
			srcBefore := src.Quantity
			src.Quantity -= item.Quantity
			src.UpdatedAt = completedAt
			if err := tx.Save(&src).Error; err != nil {
				return err
			}

			// Log outbound movement on source warehouse
			outMov := WarehouseStockMovement{
				Id:                      uuid.NewString(),
				WarehouseId:             fromWhId,
				CounterpartyWarehouseId: &toWhId,
				ProductId:               item.ProductId,
				TransferId:              &trId,
				ReferenceNo:             tr.TransferNo,
				MovementType:            MovementTransferOut,
				Quantity:                item.Quantity,
				QuantityBefore:          srcBefore,
				QuantityAfter:           src.Quantity,
				Notes:                   item.Notes,
				MovedById:               movedById,
				MovedByName:             movedByName,
				MovedByRole:             movedByRole,
				CreatedAt:               completedAt,
			}
			if err := tx.Create(&outMov).Error; err != nil {
				return err
			}

			// Add to destination warehouse
			var dst WarehouseStock
			dstBefore := 0
			err = tx.Where("warehouse_id = ? AND product_id = ?", tr.ToWarehouseId, item.ProductId).First(&dst).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				dst = WarehouseStock{
					Id:          uuid.NewString(),
					WarehouseId: tr.ToWarehouseId,
					ProductId:   item.ProductId,
					Quantity:    item.Quantity,
					UpdatedAt:   completedAt,
				}
				if err := tx.Create(&dst).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				dstBefore = dst.Quantity
				dst.Quantity += item.Quantity
				dst.UpdatedAt = completedAt
				if err := tx.Save(&dst).Error; err != nil {
					return err
				}
			}

			// Log inbound movement on destination warehouse
			inMov := WarehouseStockMovement{
				Id:                      uuid.NewString(),
				WarehouseId:             toWhId,
				CounterpartyWarehouseId: &fromWhId,
				ProductId:               item.ProductId,
				TransferId:              &trId,
				ReferenceNo:             tr.TransferNo,
				MovementType:            MovementTransferIn,
				Quantity:                item.Quantity,
				QuantityBefore:          dstBefore,
				QuantityAfter:           dst.Quantity,
				Notes:                   item.Notes,
				MovedById:               movedById,
				MovedByName:             movedByName,
				MovedByRole:             movedByRole,
				CreatedAt:               completedAt,
			}
			if err := tx.Create(&inMov).Error; err != nil {
				return err
			}
		}

		tr.Status = TransferStatusCompleted
		tr.CompletedById = movedById
		tr.CompletedByName = movedByName
		tr.CompletedByRole = movedByRole
		tr.CompletedAt = &completedAt
		tr.UpdatedAt = completedAt
		return tx.Omit("FromWarehouse", "ToWarehouse", "Items").Save(&tr).Error
	})
	if err != nil {
		return nil, err
	}
	return r.GetTransferById(transferId)
}

func (r *repository) DeleteTransfer(id string) error {
	return r.db.Where("id = ?", id).Delete(&WarehouseTransfer{}).Error
}
