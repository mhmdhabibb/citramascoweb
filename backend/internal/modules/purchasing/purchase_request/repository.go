package purchase_request

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	ProductUnit(productId string) (exists bool, unit string, err error)
	WarehouseExists(warehouseId string) (bool, error)
	List(filter Filter) ([]PurchaseRequest, error)
	GetById(id string) (*PurchaseRequest, error)
	CountByDate(datePrefix string) (int64, error)
	Create(pr *PurchaseRequest) error
	Update(pr *PurchaseRequest, replaceItems bool) error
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

func (r *repository) List(filter Filter) ([]PurchaseRequest, error) {
	var list []PurchaseRequest
	q := r.db.Model(&PurchaseRequest{}).
		Preload("Warehouse").
		Preload("ApprovalRequest").
		Preload("ApprovalRequest.Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("level ASC")
		}).
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Category")

	if wid := strings.TrimSpace(filter.WarehouseId); wid != "" {
		q = q.Where("warehouse_id = ?", wid)
	}
	if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" && st != "all" {
		q = q.Where("LOWER(status) = ?", st)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(pr_no) LIKE ? OR LOWER(notes) LIKE ? OR LOWER(requested_by_name) LIKE ?", like, like, like)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *repository) GetById(id string) (*PurchaseRequest, error) {
	var pr PurchaseRequest
	err := r.db.Preload("Warehouse").
		Preload("ApprovalRequest").
		Preload("ApprovalRequest.Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("level ASC")
		}).
		Preload("Items").
		Preload("Items.Product").
		Preload("Items.Product.Category").
		Where("id = ?", id).
		First(&pr).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("purchase request not found")
		}
		return nil, err
	}
	return &pr, nil
}

func (r *repository) CountByDate(datePrefix string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&PurchaseRequest{}).
		Where("pr_no LIKE ?", "PR-"+datePrefix+"-%").
		Count(&count).Error
	return count, err
}

func (r *repository) Create(pr *PurchaseRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Warehouse", "ApprovalRequest", "Items").Create(pr).Error; err != nil {
			return err
		}
		for i := range pr.Items {
			item := pr.Items[i]
			item.PurchaseRequestId = pr.Id
			if err := tx.Omit("Product").Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) Update(pr *PurchaseRequest, replaceItems bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Warehouse", "ApprovalRequest", "Items").Save(pr).Error; err != nil {
			return err
		}
		if replaceItems {
			if err := tx.Where("purchase_request_id = ?", pr.Id).Delete(&PurchaseRequestItem{}).Error; err != nil {
				return err
			}
			for i := range pr.Items {
				item := pr.Items[i]
				item.PurchaseRequestId = pr.Id
				if err := tx.Omit("Product").Create(&item).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&PurchaseRequest{}).Error
}
