package offer

import (
	"strings"

	"gorm.io/gorm"
)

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

// populateUsedCounts calculates Used for each offer from non-cancelled, non-rejected
// reservations referencing the offer's code.
func (r *offerRepository) populateUsedCounts(offers []Offer) {
	if len(offers) == 0 {
		return
	}
	codes := make([]string, 0, len(offers))
	seen := make(map[string]bool, len(offers))
	for _, o := range offers {
		c := strings.ToLower(strings.TrimSpace(o.Code))
		if c != "" && !seen[c] {
			seen[c] = true
			codes = append(codes, c)
		}
	}
	if len(codes) == 0 {
		return
	}
	type codeCount struct {
		Code  string
		Count int64
	}
	var rows []codeCount
	err := r.db.Table("reservations").
		Select("LOWER(offer_code) AS code, COUNT(*) AS count").
		Where("deleted_at IS NULL AND offer_code IS NOT NULL AND offer_code <> ''").
		Where("LOWER(status) NOT IN ?", []string{"cancel", "cancelled", "rejected"}).
		Where("LOWER(offer_code) IN ?", codes).
		Group("LOWER(offer_code)").
		Scan(&rows).Error
	if err != nil {
		return
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Code] = row.Count
	}
	for i := range offers {
		c := strings.ToLower(strings.TrimSpace(offers[i].Code))
		if c != "" {
			offers[i].Used = counts[c]
		}
	}
}

// GetAll returns all offers whose status is "active" with computed Used counts.
func (r *offerRepository) GetAll() ([]Offer, error) {
	var offers []Offer

	err := r.db.Where("status = ?", "active").Find(&offers).Error
	if err != nil {
		return nil, err
	}
	r.populateUsedCounts(offers)

	return offers, nil
}

// GetAlls returns all offers regardless of status with computed Used counts.
func (r *offerRepository) GetAlls() ([]Offer, error) {
	var offers []Offer

	err := r.db.Find(&offers).Error
	if err != nil {
		return nil, err
	}
	r.populateUsedCounts(offers)

	return offers, nil
}

// GetById returns the offer matching id with its computed Used count, or an error if not found.
func (r *offerRepository) GetById(id string) (*Offer, error) {
	var offer Offer
	err := r.db.Where("id = ?", id).First(&offer).Error

	if err != nil {
		return nil, err
	}
	tmp := []Offer{offer}
	r.populateUsedCounts(tmp)
	offer.Used = tmp[0].Used

	return &offer, nil
}

// Create inserts a new Offer record into the database.
func (r *offerRepository) Create(offer *Offer) error {
	return r.db.Create(offer).Error
}

// Update persists all mutable fields of offer (including nil/zero values like clearing max_quota to unlimited) to the record matching id.
func (r *offerRepository) Update(id string, offer *Offer) error {
	err := r.db.Model(&Offer{}).
		Where("id = ?", id).
		Select("*").
		Omit("Id", "CreatedAt", "DeletedAt").
		Updates(offer).Error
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
