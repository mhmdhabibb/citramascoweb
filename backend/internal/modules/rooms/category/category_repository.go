package category

import (
	"gorm.io/gorm"
)

type CategoryRepositoryInterface interface {
	GetAll() ([]Category, error)
	Store(category *Category) error
	Update(id string, category *Category) error
	Delete(ud string) error
	GetById(id string) (*Category, error)
	GetBySlug(slug string) (*Category, error)
	GetReservationCountsByCategory() (map[string]int64, error)
}

type categoryRepo struct {
	db *gorm.DB
}

// NewCategoryRepository returns a GORM-backed CategoryRepositoryInterface using db.
func NewCategoryRepository(db *gorm.DB) CategoryRepositoryInterface {
	return &categoryRepo{db: db}
}

// GetAll returns all categories with their Rooms association preloaded.
func (r *categoryRepo) GetAll() ([]Category, error) {
	var categories []Category

	err := r.db.Preload("Rooms").Find(&categories).Error

	if err != nil {
		return nil, err
	}

	return categories, nil
}

// Store inserts a new category record into the database.
func (r *categoryRepo) Store(category *Category) error {

	return r.db.Create(&category).Error

}

// Update updates the category record matching id, explicitly selecting mutable
// fields so zero values such as size = 0 are persisted.
func (r *categoryRepo) Update(id string, category *Category) error {

	return r.db.Model(&Category{}).
		Where("id = ?", id).
		Select("name", "slug", "size", "updated_at").
		Updates(category).Error

}

// Delete removes the category record matching id.
func (r *categoryRepo) Delete(id string) error {

	return r.db.Where("id = ?", id).Delete(&Category{}).Error

}

// func (r *categoryRepo) SoftDelete(id string) error {
// 	return r.db.Where("id = ?", id).Updates(map[string]interface{}{"is_deleted": true, "deleted_at": time.Now()}).Error
// }

// GetById fetches a single category by id with its Rooms association preloaded.
func (r *categoryRepo) GetById(id string) (*Category, error) {
	var category *Category

	err := r.db.Preload("Rooms").Where("id = ?", id).First(&category).Error

	if err != nil {
		return nil, err
	}

	return category, nil
}

// GetBySlug fetches a single category by slug with its Rooms association preloaded.
func (r *categoryRepo) GetBySlug(slug string) (*Category, error) {
	var category *Category

	err := r.db.Preload("Rooms").Where("slug = ?", slug).First(&category).Error

	if err != nil {
		return nil, err
	}

	return category, nil
}

type categoryReservationCountRow struct {
	CategoryId       string `gorm:"column:category_id"`
	ReservationCount int64  `gorm:"column:reservation_count"`
}

// GetReservationCountsByCategory counts distinct non-cancelled, non-rejected,
// non-deleted reservations per room category across both reservation_rooms and
// legacy reservations.room_id links.
func (r *categoryRepo) GetReservationCountsByCategory() (map[string]int64, error) {
	var rows []categoryReservationCountRow
	query := `
		SELECT rm.category_id, COUNT(DISTINCT res.id) AS reservation_count
		FROM reservations res
		LEFT JOIN reservation_rooms rr ON rr.reservation_id = res.id
		JOIN rooms rm ON rm.id = COALESCE(rr.room_id, res.room_id)
		WHERE res.deleted_at IS NULL
		  AND res.status NOT IN ('cancel', 'rejected')
		GROUP BY rm.category_id
	`
	if err := r.db.Raw(query).Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.CategoryId] = row.ReservationCount
	}
	return counts, nil
}
