package dto

type PrimaryContactInput struct {
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	Email             string  `json:"email"`
	Phone             string  `json:"phone"`
	PhoneNumber       string  `json:"phone_number"`
	Organization      string  `json:"organization"`
	Company           string  `json:"company"`
	CompanyName       string  `json:"company_name"`
	City              string  `json:"city"`
	Address           string  `json:"address"`
	StreetAddress     string  `json:"street_address"`
	Country           string  `json:"country"`
	PostalCode        string  `json:"postal_code"`
	ZipCode           string  `json:"zip_code"`
	Postal            string  `json:"postal"`
	IdentityTypeId    *string `json:"identity_type_id"`
	IdentityTypeName  string  `json:"identity_type_name"`
	IdDocumentType    string  `json:"id_document_type"`
	IdentityTypeOther string  `json:"identity_type_other"`
	IdentityNumber    string  `json:"identity_number"`
	IdDocumentNumber  string  `json:"id_document_number"`
}

type PaymentCardInput struct {
	CardType          string `json:"card_type"`
	CardNumber        string `json:"card_number"`
	CardNumberMasked  string `json:"card_number_masked"`
	CardLast4         string `json:"card_last4"`
	PaymentCardNumber string `json:"payment_card_number"`
}

type ReservationGuestInput struct {
	GuestId        *string `json:"guest_id"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	Email          string  `json:"email"`
	Phone          string  `json:"phone"`
	IdentityTypeId *string `json:"identity_type_id"`
	IdentityNumber string  `json:"identity_number"`
	GuestCategory  string  `json:"guest_category"`
	IsPrimary      bool    `json:"is_primary"`
}

type ReservationRoomInput struct {
	Id                string                  `json:"id"`
	RoomId            string                  `json:"room_id" binding:"required"`
	RoomRateId        *string                 `json:"room_rate_id"`
	RoomUnitId        *string                 `json:"room_unit_id"`
	UnitId            *string                 `json:"unit_id"`
	RatePlan          string                  `json:"rate_plan"`
	OfferCode         *string                 `json:"offer_code"`
	Adults            int                     `json:"adults"`
	Children          int                     `json:"children"`
	Infants           int                     `json:"infants"`
	ExtraPersonCount  *int                    `json:"extra_person_count"`
	ExtraPersonCharge *float64                `json:"extra_person_charge"`
	TotalRate         *float64                `json:"total_rate"`
	Discount          float64                 `json:"discount"`
	DiscountType      string                  `json:"discount_type"` // idr | fixed | percentage
	Unallocated       bool                    `json:"unallocated"`
	KeepCurrentRate   bool                    `json:"keep_current_rate"`
	Guests            []ReservationGuestInput `json:"guests"`
}

type ReservationExtraInput struct {
	Id                string  `json:"id"`
	InclusionId       *string `json:"inclusion_id"`
	ReservationRoomId *string `json:"reservation_room_id"`
	Name              string  `json:"name"`
	Category          string  `json:"category"`
	Quantity          int     `json:"quantity"`
	UnitPrice         float64 `json:"unit_price"`
	Notes             string  `json:"notes"`
}

type CreateReservationRequest struct {
	// Legacy single-room fields (still supported for backward compatibility)
	RoomId           string  `json:"room_id" form:"room_id"`
	RoomUnitId       *string `json:"room_unit_id" form:"room_unit_id"`
	UnitId           *string `json:"unit_id" form:"unit_id"`
	RoomRateId       *string `json:"room_rate_id" form:"room_rate_id"`
	RatePlan         string  `json:"rate_plan" form:"rate_plan"`
	FullName         string  `json:"full_name" form:"full_name"`
	Email            string  `json:"email" form:"email"`
	CheckInDate      string  `json:"check_in_date" form:"check_in_date" binding:"required"`
	CheckOutDate     string  `json:"check_out_date" form:"check_out_date" binding:"required"`
	NumberOfAdult    int     `json:"number_of_adult" form:"number_of_adult"`
	NumberOfChildren *int    `json:"number_of_children" form:"number_of_children"`
	NumberOfInfant   *int    `json:"number_of_infant" form:"number_of_infant"`
	IsOffer          *bool   `json:"is_offer" form:"is_offer"`
	OfferCode        *string `json:"offer_code" form:"offer_code"`

	// Primary Contact & Directory Autofill & Address / Identification
	GuestId           *string              `json:"guest_id" form:"guest_id"`
	MemberId          *string              `json:"member_id" form:"member_id"`
	SaveGuestProfile  *bool                `json:"save_guest_profile" form:"save_guest_profile"`
	Title             string               `json:"title" form:"title"`
	FirstName         string               `json:"first_name" form:"first_name"`
	LastName          string               `json:"last_name" form:"last_name"`
	DateOfBirth       string               `json:"date_of_birth" form:"date_of_birth"`
	Nationality       string               `json:"nationality" form:"nationality"`
	Phone             string               `json:"phone" form:"phone"`
	PhoneNumber       string               `json:"phone_number" form:"phone_number"`
	Organization      string               `json:"organization" form:"organization"`
	Company           string               `json:"company" form:"company"`
	CompanyName       string               `json:"company_name" form:"company_name"`
	City              string               `json:"city" form:"city"`
	Address           string               `json:"address" form:"address"`
	StreetAddress     string               `json:"street_address" form:"street_address"`
	Country           string               `json:"country" form:"country"`
	PostalCode        string               `json:"postal_code" form:"postal_code"`
	ZipCode           string               `json:"zip_code" form:"zip_code"`
	Postal            string               `json:"postal" form:"postal"`
	IdentityTypeId    *string              `json:"identity_type_id" form:"identity_type_id"`
	IdentityTypeName  string               `json:"identity_type_name" form:"identity_type_name"`
	IdDocumentType    string               `json:"id_document_type" form:"id_document_type"`
	IdentityTypeOther string               `json:"identity_type_other" form:"identity_type_other"`
	IdentityNumber    string               `json:"identity_number" form:"identity_number"`
	IdDocumentNumber  string               `json:"id_document_number" form:"id_document_number"`
	PurposeOfStay     string               `json:"purpose_of_stay" form:"purpose_of_stay"`
	BookedBy          string               `json:"booked_by" form:"booked_by"`
	PrimaryContact    *PrimaryContactInput `json:"primary_contact"`

	// Status, Source, Payment Card & Financial Summary
	Status                string           `json:"status" form:"status"`
	BookingStatus         string           `json:"booking_status" form:"booking_status"`
	Unallocated           bool             `json:"unallocated" form:"unallocated"`
	KeepCurrentRates      *bool            `json:"keep_current_rates" form:"keep_current_rates"`
	Deposit               int              `json:"deposit" form:"deposit"`
	TotalReceived         *float64         `json:"total_received" form:"total_received"`
	DiscountAmount        *float64         `json:"discount_amount" form:"discount_amount"`
	ExtraPersonTotal      *float64         `json:"extra_person_total" form:"extra_person_total"`
	CreditCardSurcharge   *float64         `json:"credit_card_surcharge" form:"credit_card_surcharge"`
	IncludeTax            *bool            `json:"include_tax" form:"include_tax"`
	TaxRate               *float64         `json:"tax_rate" form:"tax_rate"`
	TotalRate             *float64         `json:"total_rate" form:"total_rate"`
	TransactionStatus     string           `json:"transaction_status" form:"transaction_status"`
	PaymentType           string           `json:"payment_type" form:"payment_type"`
	PaymentMethod         string           `json:"payment_method" form:"payment_method"`
	CardType              string           `json:"card_type" form:"card_type"`
	CardBrand             string           `json:"card_brand" form:"card_brand"`
	PaymentCardType       string           `json:"payment_card_type" form:"payment_card_type"`
	CardNumber            string           `json:"card_number" form:"card_number"`
	CardNumberMasked      string           `json:"card_number_masked" form:"card_number_masked"`
	CardLast4             string           `json:"card_last4" form:"card_last4"`
	PaymentCardNumber     string           `json:"payment_card_number" form:"payment_card_number"`
	PaymentCard           *PaymentCardInput `json:"payment_card"`
	ChannelId             *string          `json:"channel_id" form:"channel_id"`
	BookingSource         string           `json:"booking_source" form:"booking_source"`
	ReservationSource     string           `json:"reservation_source" form:"reservation_source"`
	Source                string           `json:"source" form:"source"`
	IsEarlyCheckin        *bool            `json:"is_early_checkin" form:"is_early_checkin"`
	EstimatedArrivalTime  *string          `json:"estimated_arrival_time" form:"estimated_arrival_time"`
	CheckInTime           *string          `json:"check_in_time" form:"check_in_time"`
	ArrivalTime           *string          `json:"arrival_time" form:"arrival_time"`
	EstimatedCheckoutTime *string          `json:"estimated_checkout_time" form:"estimated_checkout_time"`
	RoomPreferences       []string         `json:"room_preferences" form:"room_preferences"`
	SpecialRequests       string           `json:"special_requests" form:"special_requests"`
	GuestComments         string           `json:"guest_comments" form:"guest_comments"`
	Comments              string           `json:"comments" form:"comments"`
	Notes                 string           `json:"notes" form:"notes"`

	// Multi-room, Additional Guests, Inclusions/Extras, and Payments
	Rooms      []ReservationRoomInput          `json:"rooms"`
	Guests     []ReservationGuestInput         `json:"guests"`
	Extras     []ReservationExtraInput         `json:"extras"`
	Inclusions []ReservationExtraInput         `json:"inclusions"`
	Payments   []CreateReservationPaymentRequest `json:"payments"`
}

type UpdateReservationRequest struct {
	RoomId               string                  `json:"room_id" form:"room_id"`
	RoomUnitId           *string                 `json:"room_unit_id" form:"room_unit_id"`
	UnitId               *string                 `json:"unit_id" form:"unit_id"`
	RoomRateId           *string                 `json:"room_rate_id" form:"room_rate_id"`
	RatePlan             string                  `json:"rate_plan" form:"rate_plan"`
	UserId               string                  `json:"user_id" form:"user_id"`
	GuestId              *string                 `json:"guest_id" form:"guest_id"`
	MemberId             *string                 `json:"member_id" form:"member_id"`
	Title                string                  `json:"title" form:"title"`
	FirstName            string                  `json:"first_name" form:"first_name"`
	LastName             string                  `json:"last_name" form:"last_name"`
	FullName             string                  `json:"full_name" form:"full_name"`
	DateOfBirth          string                  `json:"date_of_birth" form:"date_of_birth"`
	Nationality          string                  `json:"nationality" form:"nationality"`
	Email                string                  `json:"email" form:"email"`
	Phone                string                  `json:"phone" form:"phone"`
	PhoneNumber          string                  `json:"phone_number" form:"phone_number"`
	Organization         string                  `json:"organization" form:"organization"`
	Company              string                  `json:"company" form:"company"`
	CompanyName          string                  `json:"company_name" form:"company_name"`
	City                 string                  `json:"city" form:"city"`
	Address              string                  `json:"address" form:"address"`
	StreetAddress        string                  `json:"street_address" form:"street_address"`
	Country              string                  `json:"country" form:"country"`
	PostalCode           string                  `json:"postal_code" form:"postal_code"`
	ZipCode              string                  `json:"zip_code" form:"zip_code"`
	Postal               string                  `json:"postal" form:"postal"`
	IdentityTypeId        *string                           `json:"identity_type_id" form:"identity_type_id"`
	IdentityTypeName      string                            `json:"identity_type_name" form:"identity_type_name"`
	IdDocumentType        string                            `json:"id_document_type" form:"id_document_type"`
	IdentityTypeOther     string                            `json:"identity_type_other" form:"identity_type_other"`
	IdentityNumber        string                            `json:"identity_number" form:"identity_number"`
	IdDocumentNumber      string                            `json:"id_document_number" form:"id_document_number"`
	PurposeOfStay         string                            `json:"purpose_of_stay" form:"purpose_of_stay"`
	BookedBy              string                            `json:"booked_by" form:"booked_by"`
	PrimaryContact        *PrimaryContactInput              `json:"primary_contact"`
	CheckInDate           string                            `json:"check_in_date" form:"check_in_date"`
	CheckOutDate          string                            `json:"check_out_date" form:"check_out_date"`
	KeepCurrentRates      *bool                             `json:"keep_current_rates" form:"keep_current_rates"`
	Status                string                            `json:"status" form:"status"`
	BookingStatus         string                            `json:"booking_status" form:"booking_status"`
	TransactionStatus     string                            `json:"transaction_status" form:"transaction_status"`
	PaymentType           string                            `json:"payment_type" form:"payment_type"`
	PaymentMethod         string                            `json:"payment_method" form:"payment_method"`
	CardType              string                            `json:"card_type" form:"card_type"`
	CardBrand             string                            `json:"card_brand" form:"card_brand"`
	PaymentCardType       string                            `json:"payment_card_type" form:"payment_card_type"`
	CardNumber            string                            `json:"card_number" form:"card_number"`
	CardNumberMasked      string                            `json:"card_number_masked" form:"card_number_masked"`
	CardLast4             string                            `json:"card_last4" form:"card_last4"`
	PaymentCardNumber     string                            `json:"payment_card_number" form:"payment_card_number"`
	PaymentCard           *PaymentCardInput                 `json:"payment_card"`
	NumberOfAdult         int                               `json:"number_of_adult" form:"number_of_adult"`
	NumberOfChildren      *int                              `json:"number_of_children" form:"number_of_children"`
	NumberOfInfant        *int                              `json:"number_of_infant" form:"number_of_infant"`
	IsOffer               *bool                             `json:"is_offer" form:"is_offer"`
	OfferCode             *string                           `json:"offer_code" form:"offer_code"`
	Deposit               *int                              `json:"deposit" form:"deposit"`
	TotalReceived         *float64                          `json:"total_received" form:"total_received"`
	DiscountAmount        *float64                          `json:"discount_amount" form:"discount_amount"`
	ExtraPersonTotal      *float64                          `json:"extra_person_total" form:"extra_person_total"`
	CreditCardSurcharge   *float64                          `json:"credit_card_surcharge" form:"credit_card_surcharge"`
	IncludeTax            *bool                             `json:"include_tax" form:"include_tax"`
	TaxRate               *float64                          `json:"tax_rate" form:"tax_rate"`
	TotalRate             *float64                          `json:"total_rate" form:"total_rate"`
	ChannelId             *string                           `json:"channel_id" form:"channel_id"`
	BookingSource         string                            `json:"booking_source" form:"booking_source"`
	ReservationSource     string                            `json:"reservation_source" form:"reservation_source"`
	Source                string                            `json:"source" form:"source"`
	IsEarlyCheckin        *bool                             `json:"is_early_checkin" form:"is_early_checkin"`
	EstimatedArrivalTime  *string                           `json:"estimated_arrival_time" form:"estimated_arrival_time"`
	CheckInTime           *string                           `json:"check_in_time" form:"check_in_time"`
	ArrivalTime           *string                           `json:"arrival_time" form:"arrival_time"`
	EstimatedCheckoutTime *string                           `json:"estimated_checkout_time" form:"estimated_checkout_time"`
	RoomPreferences       []string                          `json:"room_preferences" form:"room_preferences"`
	SpecialRequests       string                            `json:"special_requests" form:"special_requests"`
	GuestComments         string                            `json:"guest_comments" form:"guest_comments"`
	Comments              string                            `json:"comments" form:"comments"`
	Notes                 string                            `json:"notes" form:"notes"`
	Rooms                 []ReservationRoomInput            `json:"rooms"`
	Guests                []ReservationGuestInput           `json:"guests"`
	Extras                []ReservationExtraInput           `json:"extras"`
	Inclusions            []ReservationExtraInput           `json:"inclusions"`
	Payments              []CreateReservationPaymentRequest `json:"payments"`
}

type CheckAvailabilityRequest struct {
	CheckInDate  string `form:"check_in_date" json:"check_in_date" binding:"required"`
	CheckOutDate string `form:"check_out_date" json:"check_out_date" binding:"required"`
	RoomId       string `form:"room_id" json:"room_id"`
}

type CalculateQuoteRequest struct {
	CheckInDate         string                  `json:"check_in_date" binding:"required"`
	CheckOutDate        string                  `json:"check_out_date" binding:"required"`
	KeepCurrentRates    bool                    `json:"keep_current_rates"`
	OfferCode           *string                 `json:"offer_code"`
	DiscountAmount      float64                 `json:"discount_amount"`
	ExtraPersonTotal    *float64                `json:"extra_person_total"`
	CreditCardSurcharge float64                 `json:"credit_card_surcharge"`
	IncludeTax          *bool                   `json:"include_tax"`
	TaxRate             *float64                `json:"tax_rate"`
	TotalReceived       float64                 `json:"total_received"`
	Rooms               []ReservationRoomInput  `json:"rooms"`
	Extras              []ReservationExtraInput `json:"extras"`
	Inclusions          []ReservationExtraInput `json:"inclusions"`
	// Optional single-room fallback
	RoomId           string   `json:"room_id"`
	RoomRateId       *string  `json:"room_rate_id"`
	Adults           int      `json:"adults"`
	Children         int      `json:"children"`
	Infants          int      `json:"infants"`
	TotalRate        *float64 `json:"total_rate"`
}

type NightlyRateBreakdown struct {
	Date          string  `json:"date"`
	DayOfWeek     string  `json:"day_of_week"`
	IsWeekend     bool    `json:"is_weekend"`
	Rate          float64 `json:"rate"`
	PromoCode     string  `json:"promo_code,omitempty"`
	PromoApplied  bool    `json:"promo_applied"`
	PromoDiscount float64 `json:"promo_discount"`
	FinalRate     float64 `json:"final_rate"`
}

type RoomQuoteBreakdown struct {
	RoomId            string                 `json:"room_id"`
	RoomName          string                 `json:"room_name"`
	RoomRateId        *string                `json:"room_rate_id"`
	RateName          string                 `json:"rate_name"`
	RatePlan          string                 `json:"rate_plan"`
	NightlyRate       float64                `json:"nightly_rate"`
	WeekendRate       float64                `json:"weekend_rate"`
	WeekendRateActive bool                   `json:"weekend_rate_active"`
	TotalNight        int                    `json:"total_night"`
	TotalRate         float64                `json:"total_rate"`
	Discount          float64                `json:"discount"`
	DiscountType      string                 `json:"discount_type"`
	ExtraPersonCount  int                    `json:"extra_person_count"`
	ExtraPersonCharge float64                `json:"extra_person_charge"`
	AvailableUnits    int                    `json:"available_units"`
	NightlyBreakdown  []NightlyRateBreakdown `json:"nightly_breakdown"`
}

type QuoteResponse struct {
	CheckInDate         string                 `json:"check_in_date"`
	CheckOutDate        string                 `json:"check_out_date"`
	TotalNight          int                    `json:"total_night"`
	WeekendRateActive   bool                   `json:"weekend_rate_active"`
	Rooms               []RoomQuoteBreakdown   `json:"rooms"`
	RoomTotal           float64                `json:"room_total"`
	ExtraPersonTotal    float64                `json:"extra_person_total"`
	ExtrasTotal         float64                `json:"extras_total"`
	InclusionsTotal     float64                `json:"inclusions_total"`
	DiscountTotal       float64                `json:"discount_total"`
	CreditCardSurcharge float64                `json:"credit_card_surcharge"`
	IncludeTax          bool                   `json:"include_tax"`
	TaxRate             float64                `json:"tax_rate"`
	TaxAmount           float64                `json:"tax_amount"`
	GrandTotal          float64                `json:"grand_total"`
	TotalReceived       float64                `json:"total_received"`
	BalanceDue          float64                `json:"balance_due"`
}

type CreateReservationPaymentRequest struct {
	Amount          float64 `json:"amount" binding:"required"`
	PaymentType     string  `json:"payment_type"`
	PaymentMethodId *string `json:"payment_method_id"`
	PaymentMethod   string  `json:"payment_method"`
	CardType        string  `json:"card_type"`
	CardNumber      string  `json:"card_number"`
	ReferenceNumber string  `json:"reference_number"`
	Status          string  `json:"status"`
	PaidAt          string  `json:"paid_at"`
	Notes           string  `json:"notes"`
}

type ValidateOfferRequest struct {
	Code         string  `json:"code" form:"code" binding:"required"`
	RoomId       string  `json:"room_id" form:"room_id"`
	RoomRateId   *string `json:"room_rate_id" form:"room_rate_id"`
	CheckInDate  string  `json:"check_in_date" form:"check_in_date" binding:"required"`
	CheckOutDate string  `json:"check_out_date" form:"check_out_date" binding:"required"`
	RoomTotal    float64 `json:"room_total" form:"room_total"`
}

type ValidateOfferResponse struct {
	Valid          bool                   `json:"valid"`
	Code           string                 `json:"code"`
	Title          string                 `json:"title,omitempty"`
	DiscountType   string                 `json:"discount_type,omitempty"`
	DiscountPct    int                    `json:"discount_pct"`
	DiscountFixed  float64                `json:"discount_fixed"`
	DiscountAmount float64                `json:"discount_amount"`
	MinNights      int                    `json:"min_nights"`
	EligibleNights int                    `json:"eligible_nights"`
	TotalNights    int                    `json:"total_nights"`
	NightlyDetails []NightlyRateBreakdown `json:"nightly_details,omitempty"`
	Message        string                 `json:"message"`
}

type CreateInclusionRequest struct {
	Name        string  `json:"name" binding:"required"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Unit        string  `json:"unit"`
	IsActive    *bool   `json:"is_active"`
	SortOrder   int     `json:"sort_order"`
}

type UpdateInclusionRequest struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Price       *float64 `json:"price"`
	Unit        string   `json:"unit"`
	IsActive    *bool    `json:"is_active"`
	SortOrder   *int     `json:"sort_order"`
}

type CreateReservationLogRequest struct {
	ReservationId string  `json:"reservation_id" binding:"required"`
	Action        string  `json:"action" binding:"required"`
	IsEarly       bool    `json:"is_early"`
	Notes         string  `json:"notes"`
	HandledById   *string `json:"handled_by_id"`
}

type CreateReservationItemRequest struct {
	ReservationId string  `json:"reservation_id" binding:"required"`
	RoomUnitId    string  `json:"room_unit_id" binding:"required"`
	StayDate      string  `json:"stay_date" binding:"required"`
	RateApplied   float64 `json:"rate_applied" binding:"required"`
}

// CheckInRequest maps all fields from the CM LIVING Formulir Check-In Tamu (Guest Registration Form)
type CheckInRequest struct {
	// Section A: Guest Information
	Title             string  `json:"title"` // Mr., Mrs., Ms., Other
	FullName          string  `json:"full_name"`
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	IdentityTypeId    *string `json:"identity_type_id"`
	IdentityTypeName  string  `json:"identity_type_name"` // KTP, Paspor, SIM, Lainnya
	IdentityTypeOther string  `json:"identity_type_other"`
	IdentityNumber    string  `json:"identity_number"`
	Nationality       string  `json:"nationality"`
	DateOfBirth       string  `json:"date_of_birth"`
	Address           string  `json:"address"`
	City              string  `json:"city"`
	Country           string  `json:"country"`
	Phone             string  `json:"phone"`
	Email             string  `json:"email"`
	Organization      string  `json:"organization"`
	PurposeOfStay     string  `json:"purpose_of_stay"` // Bisnis, Liburan, Lainnya

	// Section B: Reservation Details
	RoomUnitId            *string `json:"room_unit_id"`
	EstimatedCheckoutTime *string `json:"estimated_checkout_time"`
	NumberOfAdult         *int    `json:"number_of_adult"`
	NumberOfChildren      *int    `json:"number_of_children"`
	BookedBy              string  `json:"booked_by"`
	BookingSource         string  `json:"booking_source"` // Traveloka, Website, Agoda, Corporate, Agent

	// Section D: Payment & Deposit
	PaymentMethod     string   `json:"payment_method"` // Tunai, Kartu, Transfer, Virtual account
	TransactionStatus string   `json:"transaction_status"` // paid (Lunas), down_payment (Deposit), billed_to_company
	Amount            *float64 `json:"amount"`
	Deposit           *int     `json:"deposit"`
	CardLast4         string   `json:"card_last4"`

	// Section E: Guest Requests & Preferences
	RoomPreferences []string `json:"room_preferences"` // Connecting room, High floor, Twin bed, Queen bed
	SpecialRequests string   `json:"special_requests"`

	// Section F: Acknowledgement & Signatures
	TermsAccepted   *bool  `json:"terms_accepted"`
	NoSmokingAgreed *bool  `json:"no_smoking_agreed"`
	GuestSignature  string `json:"guest_signature"`
	SignedAt        string `json:"signed_at"`
	FrontDeskName   string `json:"front_desk_name"`
}

type CheckOutRequest struct {
	CheckedOutBy string `json:"checked_out_by"`
	Notes        string `json:"notes"`
}

type CheckInRegistrationForm struct {
	// Header
	ReservationId   string `json:"reservation_id"`
	ReservationCode string `json:"reservation_code"`
	Status          string `json:"status"`

	// Section A: Guest Information
	Title             string  `json:"title"`
	FullName          string  `json:"full_name"`
	IdentityTypeId    *string `json:"identity_type_id"`
	IdentityTypeName  string  `json:"identity_type_name"`
	IdentityTypeOther string  `json:"identity_type_other"`
	IdentityNumber    string  `json:"identity_number"`
	Nationality       string  `json:"nationality"`
	DateOfBirth       string  `json:"date_of_birth"`
	Address           string  `json:"address"`
	City              string  `json:"city"`
	Country           string  `json:"country"`
	Phone             string  `json:"phone"`
	Email             string  `json:"email"`
	Organization      string  `json:"organization"`
	PurposeOfStay     string  `json:"purpose_of_stay"`

	// Section B: Reservation Details
	CheckInDateTime       string `json:"checkin_datetime"`
	CheckOutDate          string `json:"checkout_date"`
	EstimatedCheckoutTime string `json:"estimated_checkout_time"`
	RoomType              string `json:"room_type"`
	RoomNumber            string `json:"room_number"`
	Adults                int    `json:"adults"`
	Children              int    `json:"children"`
	Nights                int    `json:"nights"`
	BookedBy              string `json:"booked_by"`
	BookingSource         string `json:"booking_source"`

	// Section D: Payment & Deposit
	PaymentMethod     string  `json:"payment_method"`
	PaymentStatus     string  `json:"payment_status"`
	Amount            float64 `json:"amount"`
	Deposit           int     `json:"deposit"`
	BalanceDue        float64 `json:"balance_due"`
	CardLast4         string  `json:"card_last4"`

	// Section E: Guest Requests
	RoomPreferences []string `json:"room_preferences"`
	SpecialRequests string   `json:"special_requests"`

	// Section F: Acknowledgement & Signatures
	TermsAccepted   bool   `json:"terms_accepted"`
	NoSmokingAgreed bool   `json:"no_smoking_agreed"`
	GuestSignature  string `json:"guest_signature"`
	SignedAt        string `json:"signed_at"`
	FrontDeskName   string `json:"front_desk_name"`
	CheckedOutBy    string `json:"checked_out_by"`
}
