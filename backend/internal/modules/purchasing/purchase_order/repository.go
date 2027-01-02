package purchase_order

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	ProductUnit(productId string) (exists bool, unit string, err error)
	WarehouseExists(warehouseId string) (bool, error)
	List(filter Filter) ([]PurchaseOrder, error)
	GetById(id string) (*PurchaseOrder, error)
	CountByDate(datePrefix string) (int64, error)
	Create(po *PurchaseOrder) error
	Update(po *PurchaseOrder, replaceItems bool) error
	Delete(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ProductUnit(productId string) (bool, string, error) {
	type row struct {
		Unit string `gorm:"column:unit"`
	}
	var out row
	err := r.db.Table("products").Select("unit").Where("id = ? AND deleted_at IS NULL", productId).First(&out).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, "", nil
		}
		return false, "", err
	}
	return true, out.Unit, nil
}

func (r *repository) WarehouseExists(warehouseId string) (bool, error) {
	var count int64
	err := r.db.Table("warehouses").Where("id = ? AND deleted_at IS NULL", warehouseId).Count(&count).Error
	return count > 0, err
}

func (r *repository) List(filter Filter) ([]PurchaseOrder, error) {
	var list []PurchaseOrder
	q := r.db.Model(&PurchaseOrder{}).
		Preload("PurchaseRequest").
		Preload("Warehouse").
		Preload("ApprovalRequest").
		Preload("ApprovalRequest.Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("level ASC")
		}).
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Category")

	if prId := strings.TrimSpace(filter.PurchaseRequestId); prId != "" {
		q = q.Where("purchase_request_id = ?", prId)
	}
	if wid := strings.TrimSpace(filter.WarehouseId); wid != "" {
		q = q.Where("warehouse_id = ?", wid)
	}
	if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" && st != "all" {
		q = q.Where("LOWER(status) = ?", st)
	}
	if cur := strings.ToUpper(strings.TrimSpace(filter.Currency)); cur != "" {
		q = q.Where("UPPER(currency) = ?", cur)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(po_no) LIKE ? OR LOWER(supplier_name) LIKE ? OR LOWER(notes) LIKE ?", like, like, like)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *repository) GetById(id string) (*PurchaseOrder, error) {
	var po PurchaseOrder
	err := r.db.Preload("PurchaseRequest").
		Preload("Warehouse").
		Preload("ApprovalRequest").
		Preload("ApprovalRequest.Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("level ASC")
		}).
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Category").
		Where("id = ?", id).
		First(&po).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("purchase order not found")
		}
		return nil, err
	}
	return &po, nil
}

func (r *repository) CountByDate(datePrefix string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&PurchaseOrder{}).
		Where("po_no LIKE ?", "PO-"+datePrefix+"-%").
		Count(&count).Error
	return count, err
}

func (r *repository) Create(po *PurchaseOrder) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("PurchaseRequest", "Warehouse", "ApprovalRequest", "Items").Create(po).Error; err != nil {
			return err
		}
		for i := range po.Items {
			item := po.Items[i]
			item.PurchaseOrderId = po.Id
			if err := tx.Omit("Product").Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) Update(po *PurchaseOrder, replaceItems bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("PurchaseRequest", "Warehouse", "ApprovalRequest", "Items").Save(po).Error; err != nil {
			return err
		}
		if replaceItems {
			if err := tx.Where("purchase_order_id = ?", po.Id).Delete(&PurchaseOrderItem{}).Error; err != nil {
				return err
			}
			for i := range po.Items {
				item := po.Items[i]
				item.PurchaseOrderId = po.Id
				if err := tx.Omit("Product").Create(&item).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&PurchaseOrder{}).Error
}
