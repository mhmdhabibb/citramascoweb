package types

import (
	"gorm.io/gorm"
)

type TypeRepositoryInterface interface {
	GetAll() ([]Types, error)
	GetById(id string) (*Types, error)
	Create(types *Types) error
	Update(id string, types *Types) error
	Delete(id string) error
	Search(query string) ([]Types, error)

	// BedType operations
	GetAllBedTypes() ([]BedType, error)
	GetBedTypeById(id string) (*BedType, error)
	GetBedTypeBySlug(slug string) (*BedType, error)
	CreateBedType(bedType *BedType) error
	UpdateBedType(id string, bedType *BedType) error
	DeleteBedType(id string) error
}

type typeRepository struct {
	db *gorm.DB
}

// NewTypeRepository returns a GORM-backed TypeRepositoryInterface using db.
func NewTypeRepository(db *gorm.DB) TypeRepositoryInterface {
	return &typeRepository{db: db}
}

// GetAll returns all room types with their Rooms association preloaded.
func (r *typeRepository) GetAll() ([]Types, error) {
	var types []Types

	err := r.db.Preload("Rooms").Find(&types).Error

	if err != nil {
		return nil, err
	}

	return types, nil
}

// GetById fetches a single room type by id with its Rooms association preloaded.
func (r *typeRepository) GetById(id string) (*Types, error) {
	var types Types

	err := r.db.Preload("Rooms").First(&types, "id = ?", id).Error

	if err != nil {
		return nil, err
	}

	return &types, nil
}

// Create inserts a new room type record into the database.
func (r *typeRepository) Create(types *Types) error {
	return r.db.Create(&types).Error
}

// Update updates the room type record matching id with non-zero fields from types.
func (r *typeRepository) Update(id string, types *Types) error {
	return r.db.Model(Types{}).Where("id = ?", id).Updates(&types).Error
}

// Delete removes the room type record matching id.
func (r *typeRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Types{}).Error
}

// Search returns room types matching query via LIKE with Rooms preloaded.
func (r *typeRepository) Search(query string) ([]Types, error) {
	var types []Types
	err := r.db.Preload("Rooms").Where("name LIKE ?", "%"+query+"%").Find(&types).Error
	if err != nil {
		return nil, err
	}
	return types, nil
}

// ---------------------------------------------------------------------------
// BedType CRUD
// ---------------------------------------------------------------------------

// GetAllBedTypes returns all bed types ordered by name ascending.
func (r *typeRepository) GetAllBedTypes() ([]BedType, error) {
	var bedTypes []BedType
	err := r.db.Order("name asc").Find(&bedTypes).Error
	if err != nil {
		return nil, err
	}
	return bedTypes, nil
}

// GetBedTypeById fetches a single bed type record matching id.
func (r *typeRepository) GetBedTypeById(id string) (*BedType, error) {
	var bt BedType
	err := r.db.First(&bt, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &bt, nil
}

// GetBedTypeBySlug fetches a single bed type record matching slug.
func (r *typeRepository) GetBedTypeBySlug(slug string) (*BedType, error) {
	var bt BedType
	err := r.db.First(&bt, "slug = ?", slug).Error
	if err != nil {
		return nil, err
	}
	return &bt, nil
}

// CreateBedType inserts a new bed type record into the database.
func (r *typeRepository) CreateBedType(bedType *BedType) error {
	return r.db.Create(bedType).Error
}

// UpdateBedType updates the bed type record matching id with non-zero fields.
func (r *typeRepository) UpdateBedType(id string, bedType *BedType) error {
	return r.db.Model(&BedType{}).Where("id = ?", id).Updates(bedType).Error
}

// DeleteBedType removes the bed type record matching id.
func (r *typeRepository) DeleteBedType(id string) error {
	return r.db.Where("id = ?", id).Delete(&BedType{}).Error
}
