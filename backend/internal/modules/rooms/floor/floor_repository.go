package floor

import (
	"gorm.io/gorm"
)

type FloorRepositoryInterface interface {
	GetAll() ([]Floor, error)
	GetById(id string) (*Floor, error)
	Create(floor *Floor) error
	Update(floor *Floor, id string) error
	Delete(id string) error
}

type floorRepository struct {
	db *gorm.DB
}

// NewFloorRepository returns a GORM-backed FloorRepositoryInterface using db.
func NewFloorRepository(db *gorm.DB) FloorRepositoryInterface {
	return &floorRepository{db: db}
}

// GetAll returns all floors ordered by floor_number ascending.
func (r *floorRepository) GetAll() ([]Floor, error) {
	var floors []Floor
	err := r.db.Order("floor_number asc").Find(&floors).Error
	if err != nil {
		return nil, err
	}
	return floors, nil
}

// GetById fetches a single floor record matching id.
func (r *floorRepository) GetById(id string) (*Floor, error) {
	var floor Floor
	err := r.db.Where("id = ?", id).First(&floor).Error
	if err != nil {
		return nil, err
	}
	return &floor, nil
}

// Create inserts a new floor record into the database.
func (r *floorRepository) Create(floor *Floor) error {
	return r.db.Create(floor).Error
}

// Update updates the floor record matching id with non-zero fields from floor.
func (r *floorRepository) Update(floor *Floor, id string) error {
	return r.db.Model(&Floor{}).Where("id = ?", id).Updates(floor).Error
}

// Delete removes the floor record matching id.
func (r *floorRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Floor{}).Error
}
