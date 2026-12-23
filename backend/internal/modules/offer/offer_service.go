package offer

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"time"

	"github.com/google/uuid"
)

type offerService struct {
	repo OfferRepositoryInterface
}

// NewOfferService creates a new offerService backed by the provided OfferRepositoryInterface.
func NewOfferService(repo OfferRepositoryInterface) *offerService {
	return &offerService{repo: repo}
}

// GetAll returns all active offers from the repository.
func (s *offerService) GetAll() ([]Offer, error) {

	offers, err := s.repo.GetAll()

	if err != nil {
		return nil, err
	}

	return offers, nil

}
// GetAlls returns all offers regardless of status from the repository.
func (s *offerService) GetAlls() ([]Offer, error) {

	offers, err := s.repo.GetAlls()

	if err != nil {
		return nil, err
	}

	return offers, nil

}

// GetById returns the offer with matching id, or "Offer Not Found!" on repository error.
func (s *offerService) GetById(id string) (*Offer, error) {
	offer, err := s.repo.GetById(id)
	if err != nil {
		return nil, errors.New("Offer Not Found!")
	}

	return offer, nil
}

// Create validates req.Title and valid_start/valid_end dates, computes the discounted price
// when Price is provided, defaults status to draft, generates a UUID, and persists the offer.
func (s *offerService) Create(req *dto.CreateOfferRequest) error {

	if req.Title == "" {
		return errors.New("Offer is required!")
	}

	var image string
	if req.Image != nil {
		image = *req.Image
	}

	var discounted *int
	if req.Price != nil {
		priceVal := *req.Price
		discountVal := 0
		if req.Discount != nil {
			discountVal = *req.Discount
		}
		calculated := priceVal - (priceVal * discountVal / 100)
		discounted = &calculated
	}

	validStart, err := dto.ParseCustomDate(req.ValidStart)
	if err != nil {
		return errors.New("Invalid valid_start date format")
	}

	validEnd, err := dto.ParseCustomDate(req.ValidEnd)
	if err != nil {
		return errors.New("Invalid valid_end date format")
	}

	statusVal := OfferStatusDraft
	if req.Status != nil && *req.Status != "" {
		statusVal = OfferStatus(*req.Status)
	}

	var subtitle string
	if req.SubTitle != nil {
		subtitle = *req.SubTitle
	}

	offer := &Offer{
		Id:          uuid.New().String(),
		Title:       req.Title,
		SubTitle:    subtitle,
		Price:       req.Price,
		Discount:    req.Discount,
		Code:        req.Code,
		ValidStart:  validStart,
		ValidEnd:    validEnd,
		MaxQuota:    req.MaxQuota,
		Description: req.Description,
		Discounted:  discounted,
		Image:       image,
		Status:      statusVal,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = s.repo.Create(offer)

	if err != nil {
		return errors.New("Error when inserting the offer data")
	}

	return nil

}

// Update loads the existing offer by id, parses valid_start/valid_end dates, recalculates
// Discounted price, optionally updates image and status, and saves the changes.
func (s *offerService) Update(id string, req *dto.UpdateOfferRequest) error {

	offer, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("Offer Not Found!")
	}

	validStart, err := dto.ParseCustomDate(req.ValidStart)
	if err != nil {
		return errors.New("Invalid valid_start date format")
	}

	validEnd, err := dto.ParseCustomDate(req.ValidEnd)
	if err != nil {
		return errors.New("Invalid valid_end date format")
	}

	offer.Title = req.Title
	offer.Discount = req.Discount
	if req.SubTitle != nil {
		offer.SubTitle = *req.SubTitle
	}
	offer.Price = req.Price
	offer.Description = req.Description
	offer.ValidStart = validStart
	offer.ValidEnd = validEnd
	offer.MaxQuota = req.MaxQuota
	offer.Code = req.Code

	if offer.Price != nil {
		priceVal := *offer.Price
		discountVal := 0
		if offer.Discount != nil {
			discountVal = *offer.Discount
		}
		calculated := priceVal - (priceVal * discountVal / 100)
		offer.Discounted = &calculated
	} else {
		offer.Discounted = nil
	}

	if req.Image != nil {
		offer.Image = *req.Image
	}
	if req.Status != nil {
		offer.Status = OfferStatus(*req.Status)
	}
	offer.UpdatedAt = time.Now()

	return s.repo.Update(id, offer)
}

// Delete verifies the offer exists before removing it via the repository.
func (s *offerService) Delete(id string) error {

	_, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("Offer Not Found!")
	}

	err = s.repo.Delete(id)
	if err != nil {
		return errors.New("Error when deleting the offer data")
	}

	return nil
}

// ---------------------------------------------------------------------------
// OfferUsage Service Methods
// ---------------------------------------------------------------------------

// GetOfferUsages returns offer usage records optionally filtered by offerId, reservationId, and guestId.
func (s *offerService) GetOfferUsages(offerId, reservationId, guestId string) ([]OfferUsage, error) {
	return s.repo.GetOfferUsages(offerId, reservationId, guestId)
}

// GetOfferUsageById returns the offer usage record with matching id, or an error if not found.
func (s *offerService) GetOfferUsageById(id string) (*OfferUsage, error) {
	usage, err := s.repo.GetOfferUsageById(id)
	if err != nil {
		return nil, errors.New("Offer usage not found")
	}
	return usage, nil
}

// CreateOfferUsage validates that offer_id and reservation_id are non-empty, generates a UUID,
// persists a new OfferUsage record, and returns it.
func (s *offerService) CreateOfferUsage(req *dto.CreateOfferUsageRequest) (*OfferUsage, error) {
	if req.OfferId == "" || req.ReservationId == "" {
		return nil, errors.New("offer_id and reservation_id are required")
	}

	usage := &OfferUsage{
		Id:              uuid.New().String(),
		ReservationId:   req.ReservationId,
		GuestId:         req.GuestId,
		OfferId:         req.OfferId,
		DiscountApplied: req.DiscountApplied,
		CreatedAt:       time.Now(),
	}

	if err := s.repo.CreateOfferUsage(usage); err != nil {
		return nil, err
	}

	return usage, nil
}

