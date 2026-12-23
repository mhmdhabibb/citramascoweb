package offer

import "gorm.io/gorm"

type OfferRepositoryInterface interface {
	GetAll() ([]Offer, error)
	GetAlls() ([]Offer, error)
	GetById(id string) (*Offer, error)
	Create(offer *Offer) error
	Update(id string, offer *Offer) error
	Delete(id string) error

	// OfferUsage operations
	GetOfferUsages(offerId, reservationId, guestId string) ([]OfferUsage, error)
	GetOfferUsageById(id string) (*OfferUsage, error)
	CreateOfferUsage(usage *OfferUsage) error
}

type offerRepository struct {
	db *gorm.DB
}

// NewOfferRepository creates a new OfferRepositoryInterface backed by the given GORM database.
func NewOfferRepository(db *gorm.DB) OfferRepositoryInterface {
	return &offerRepository{db: db}
}

// GetAll returns all offers whose status is "active".
func (r *offerRepository) GetAll() ([]Offer, error) {
	var offers []Offer

	err := r.db.Where("status = ?", "active").Find(&offers).Error
	if err != nil {
		return nil, err
	}

	return offers, nil
}

// GetAlls returns all offers regardless of status.
func (r *offerRepository) GetAlls() ([]Offer, error) {
	var offers []Offer

	err := r.db.Find(&offers).Error
	if err != nil {
		return nil, err
	}

	return offers, nil
}

// GetById returns the offer matching id or an error if not found.
func (r *offerRepository) GetById(id string) (*Offer, error) {
	var offer Offer
	err := r.db.Where("id = ?", id).First(&offer).Error

	if err != nil {
		return nil, err
	}

	return &offer, nil
}

// Create inserts a new Offer record into the database.
func (r *offerRepository) Create(offer *Offer) error {
	return r.db.Create(offer).Error
}

// Update applies non-zero fields of offer to the record matching id.
func (r *offerRepository) Update(id string, offer *Offer) error {
	err := r.db.Where("id = ?", id).Updates(offer).Error
	if err != nil {
		return err
	}
	return nil
}

// Delete deletes the offer record matching id.
func (r *offerRepository) Delete(id string) error {
	err := r.db.Where("id = ?", id).Delete(&Offer{}).Error
	if err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// OfferUsage CRUD
// ---------------------------------------------------------------------------

// GetOfferUsages returns offer usage records ordered by created_at desc, filtering by
// offerId, reservationId, and guestId when non-empty.
func (r *offerRepository) GetOfferUsages(offerId, reservationId, guestId string) ([]OfferUsage, error) {
	var usages []OfferUsage
	q := r.db.Order("created_at desc")
	if offerId != "" {
		q = q.Where("offer_id = ?", offerId)
	}
	if reservationId != "" {
		q = q.Where("reservation_id = ?", reservationId)
	}
	if guestId != "" {
		q = q.Where("guest_id = ?", guestId)
	}
	err := q.Find(&usages).Error
	if err != nil {
		return nil, err
	}
	return usages, nil
}

// GetOfferUsageById returns the offer usage record matching id or an error if not found.
func (r *offerRepository) GetOfferUsageById(id string) (*OfferUsage, error) {
	var usage OfferUsage
	err := r.db.Where("id = ?", id).First(&usage).Error
	if err != nil {
		return nil, err
	}
	return &usage, nil
}

// CreateOfferUsage inserts a new OfferUsage record into the database.
func (r *offerRepository) CreateOfferUsage(usage *OfferUsage) error {
	return r.db.Create(usage).Error
}
