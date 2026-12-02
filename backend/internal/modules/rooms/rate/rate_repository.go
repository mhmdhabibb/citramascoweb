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

func NewRateRepository(db *gorm.DB) RateRepositoryInterface {
	return &roomRateRepo{db: db}
}

func (r *roomRateRepo) GetAll() ([]RoomRate, error) {
	roomrates := make([]RoomRate, 0)
	err := r.db.Find(&roomrates).Error
	if err != nil {
		return nil, err
	}
	return roomrates, nil
}

func (r *roomRateRepo) GetById(id string) (*RoomRate, error) {

	var roomrates RoomRate

	err := r.db.First(&roomrates, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &roomrates, nil
}
func (r *roomRateRepo) GetByStatus(status bool) ([]RoomRate, error) {

	var roomrates []RoomRate

	err := r.db.Find(&roomrates, "is_active = ?", status).Error

	if err != nil {
		return nil, err
	}

	return roomrates, nil
}
func (r *roomRateRepo) Create(rate *RoomRate) error {

	return r.db.Create(&rate).Error

}
func (r *roomRateRepo) Update(rate *RoomRate, id string) error {
	return r.db.Model(RoomRate{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":                rate.Name,
		"base_rate":           rate.BaseRate,
		"weekend_rate":        rate.WeekendRate,
		"min_prediction_rate": rate.MinPredictionRate,
		"max_prediction_rate": rate.MaxPredictionRate,
		"is_active":           rate.IsActive,
		"updated_at":          rate.UpdatedAt,
	}).Error

}
func (r *roomRateRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&RoomRate{}).Error

}
