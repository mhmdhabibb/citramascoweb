package rate

import "gorm.io/gorm"

type RateRepositoryInterface interface {
	GetAll() ([]RoomRate, error)
	GetById(id string) (*RoomRate, error)
	Create(rate *RoomRate) error
	Update(rate *RoomRate, id string) error
	Delete(id string) error
	GetByStatus(status bool) ([]RoomRate, error)
}

type roomRateRepo struct {
	db *gorm.DB
}

// NewRateRepository returns a GORM-backed RateRepositoryInterface using db.
func NewRateRepository(db *gorm.DB) RateRepositoryInterface {
	return &roomRateRepo{db: db}
}

// GetAll returns all room rate records with Category and Type preloaded as a non-nil slice.
func (r *roomRateRepo) GetAll() ([]RoomRate, error) {
	roomrates := make([]RoomRate, 0)
	err := r.db.Preload("Category").Preload("Type").Find(&roomrates).Error
	if err != nil {
		return nil, err
	}
	return roomrates, nil
}

// GetById fetches a single room rate matching id with Category and Type preloaded.
func (r *roomRateRepo) GetById(id string) (*RoomRate, error) {

	var roomrates RoomRate

	err := r.db.Preload("Category").Preload("Type").First(&roomrates, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &roomrates, nil
}
// GetByStatus returns all room rates whose is_active column matches status with Category and Type preloaded.
func (r *roomRateRepo) GetByStatus(status bool) ([]RoomRate, error) {

	var roomrates []RoomRate

	err := r.db.Preload("Category").Preload("Type").Find(&roomrates, "is_active = ?", status).Error

	if err != nil {
		return nil, err
	}

	return roomrates, nil
}
// Create inserts a new room rate record into the database.
func (r *roomRateRepo) Create(rate *RoomRate) error {

	return r.db.Create(&rate).Error

}
// Update explicitly updates editable columns of the room rate matching id.
func (r *roomRateRepo) Update(rate *RoomRate, id string) error {
	return r.db.Model(RoomRate{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":                rate.Name,
		"category_id":         rate.CategoryId,
		"type_id":             rate.TypeId,
		"window_type":         rate.WindowType,
		"base_rate":           rate.BaseRate,
		"weekend_rate":        rate.WeekendRate,
		"min_prediction_rate": rate.MinPredictionRate,
		"max_prediction_rate": rate.MaxPredictionRate,
		"is_active":           rate.IsActive,
		"updated_at":          rate.UpdatedAt,
	}).Error

}
// Delete removes the room rate record matching id.
func (r *roomRateRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&RoomRate{}).Error

}
