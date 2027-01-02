package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/channel"
	"citramascoweb-backend/internal/modules/accounting/finance"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/accounting/payment"
	"citramascoweb-backend/internal/modules/accounting/payment_method"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/internal/modules/rooms/smartlock"
	"time"

	"gorm.io/gorm"
)

type ReservationStatus string

const (
	ReservationStatusPending    ReservationStatus = "pending"
	ReservationStatusConfirmed  ReservationStatus = "confirmed"
	ReservationStatusApproved   ReservationStatus = "approved"
	ReservationStatusRejected   ReservationStatus = "rejected"
	ReservationStatusCancel     ReservationStatus = "cancel"
	ReservationStatusCheckedIn  ReservationStatus = "checked-in"
	ReservationStatusCheckedOut ReservationStatus = "checked-out"
)

type TransactionStatus string

const (
	TransactionStatusUnpaid          TransactionStatus = "unpaid"
	TransactionStatusDownPayment     TransactionStatus = "down_payment"
	TransactionStatusPaid            TransactionStatus = "paid"
	TransactionStatusBilledToCompany TransactionStatus = "billed_to_company"
	TransactionStatusRefunded        TransactionStatus = "refunded"
)

type Reservation struct {
	Id                string            `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code              string            `gorm:"type:varchar(191);index" json:"code"`
	BookingCode       string            `gorm:"type:varchar(191);index" json:"booking_code"`
	GuestId           *string           `gorm:"type:varchar(191);index" json:"guest_id"`
	Guest             *guest.Guest      `gorm:"foreignKey:GuestId;references:Id" json:"guest,omitempty"`
	MemberId          *string           `gorm:"type:varchar(191);index" json:"member_id"`
	OtaId             *string           `gorm:"type:varchar(191);index" json:"ota_id"`
	CreatedByUserId   *string           `gorm:"type:varchar(191)" json:"created_by_user_id"`

	// Primary Contact & Address / Identification
	Title             string              `gorm:"type:varchar(20)" json:"title"`
	FirstName         string              `gorm:"type:varchar(100)" json:"first_name"`
	LastName          string              `gorm:"type:varchar(100)" json:"last_name"`
	FullName          string              `json:"full_name"`
	Email             string              `json:"email"`
	Phone             string              `gorm:"type:varchar(50)" json:"phone"`
	DateOfBirth       *dto.CustomDate     `gorm:"type:date" json:"date_of_birth"`
	Nationality       string              `gorm:"type:varchar(100);default:'Indonesia'" json:"nationality"`
	Organization      string              `gorm:"type:varchar(191)" json:"organization"`
	City              string              `gorm:"type:varchar(100)" json:"city"`
	Address           string              `gorm:"type:text" json:"address"`
	Country           string              `gorm:"type:varchar(100);default:'Indonesia'" json:"country"`
	PostalCode        string              `gorm:"type:varchar(30)" json:"postal_code"`
	IdentityTypeId    *string             `gorm:"type:varchar(191)" json:"identity_type_id"`
	IdentityType      *guest.IdentityType `gorm:"foreignKey:IdentityTypeId;references:Id" json:"identity_type,omitempty"`
	IdentityTypeOther string              `gorm:"type:varchar(100)" json:"identity_type_other"`
	IdentityNumber    string              `gorm:"type:varchar(100)" json:"identity_number"`
	PurposeOfStay     string              `gorm:"type:varchar(50)" json:"purpose_of_stay"` // Bisnis, Liburan, Lainnya
	BookedBy          string              `gorm:"type:varchar(191)" json:"booked_by"`

	// Primary / Legacy Room & Unit link (synced with Rooms[0] for backward compatibility)
	RoomId     string          `gorm:"type:varchar(191)" json:"room_id"`
	Room       rooms.Room      `gorm:"foreignKey:RoomId;references:Id" json:"room"`
	RoomUnitId *string         `gorm:"type:varchar(191)" json:"room_unit_id"`
	RoomUnit   *unit.RoomUnit  `gorm:"foreignKey:RoomUnitId;references:Id" json:"room_unit"`
	RoomRateId *string         `gorm:"type:varchar(191)" json:"room_rate_id"`
	RatePlan   string          `gorm:"type:varchar(100);default:'Standard Rate'" json:"rate_plan"`

	// Channel & Source & Payment Card
	ChannelId         *string           `gorm:"type:varchar(191)" json:"channel_id"`
	Channel           *channel.Channel  `gorm:"foreignKey:ChannelId;references:Id" json:"channel"`
	BookingSource     string            `gorm:"type:varchar(100);default:'Direct / Walk-in'" json:"booking_source"`
	Status            ReservationStatus `gorm:"type:varchar(191);default:'pending'" json:"status"`
	TransactionStatus TransactionStatus `gorm:"type:varchar(191);default:'unpaid'" json:"transaction_status"`
	PaymentType       string            `gorm:"type:varchar(50)" json:"payment_type"`
	PaymentMethod     string            `gorm:"type:varchar(191);default:'bank_transfer'" json:"payment_method"`
	CardType          string            `gorm:"type:varchar(50)" json:"card_type"`
	CardNumberMasked  string            `gorm:"type:varchar(50)" json:"card_number_masked"`

	// Guest counts
	NumberOfAdult    int  `json:"number_of_adult"`
	NumberOfChildren *int `json:"number_of_children" gorm:"default:0"`
	NumberOfInfant   int  `json:"number_of_infant" gorm:"default:0"`

	// Stay Dates & Rate flags
	CheckinDate       *dto.CustomDate `json:"checkin_date"`
	CheckoutDate      *dto.CustomDate `json:"checkout_date"`
	KeepCurrentRates  bool            `gorm:"default:false" json:"keep_current_rates"`
	WeekendRateActive bool            `gorm:"default:false" json:"weekend_rate_active"`

	// Financial Summary
	Price               int     `json:"price"`
	TotalNight          int     `json:"total_night"`
	TotalPrice          int     `json:"total_price"`
	RoomTotal           float64 `gorm:"type:decimal(12,2);default:0" json:"room_total"`
	ExtraPersonTotal    float64 `gorm:"type:decimal(12,2);default:0" json:"extra_person_total"`
	ExtrasTotal         float64 `gorm:"type:decimal(12,2);default:0" json:"extras_total"`
	TotalAmount         float64 `gorm:"type:decimal(12,2);default:0" json:"total_amount"`
	DiscountAmount      float64 `gorm:"type:decimal(12,2);default:0" json:"discount_amount"`
	CreditCardSurcharge float64 `gorm:"type:decimal(12,2);default:0" json:"credit_card_surcharge"`
	IncludeTax          bool    `gorm:"default:true" json:"include_tax"`
	TaxRate             float64 `gorm:"type:decimal(5,2);default:11" json:"tax_rate"`
	TaxAmount           float64 `gorm:"type:decimal(12,2);default:0" json:"tax_amount"`
	NetAmount           float64 `gorm:"type:decimal(12,2);default:0" json:"net_amount"`
	TotalReceived       float64 `gorm:"type:decimal(12,2);default:0" json:"total_received"`
	BalanceDue          float64 `gorm:"type:decimal(12,2);default:0" json:"balance_due"`
	LeadTimeDays        int     `gorm:"default:0" json:"lead_time_days"`
	Deposit             int     `gorm:"default:0" json:"deposit"`
	IsOffer             *bool   `gorm:"type:boolean;default:false" json:"is_offer"`
	OfferCode           *string `gorm:"type:varchar(191)" json:"offer_code"`
	Notes               string  `gorm:"type:text" json:"notes"`

	// Check-in / Check-out / Cancellation & Registration Form
	IsEarlyCheckin        *bool      `gorm:"type:boolean;default:false" json:"is_early_checkin"`
	EstimatedArrivalTime  *string    `gorm:"type:varchar(50)" json:"estimated_arrival_time"`
	EstimatedCheckoutTime *string    `gorm:"type:varchar(50)" json:"estimated_checkout_time"`
	ActualCheckinAt       *time.Time `json:"actual_checkin_at"`
	ActualCheckoutAt      *time.Time `json:"actual_checkout_at"`
	RoomPreferences       string     `gorm:"type:text" json:"room_preferences"` // comma-separated: Connecting room, High floor, Twin bed, Queen bed
	SpecialRequests       string     `gorm:"type:text" json:"special_requests"`
	TermsAccepted         bool       `gorm:"default:false" json:"terms_accepted"`
	NoSmokingAgreed       bool       `gorm:"default:false" json:"no_smoking_agreed"`
	GuestSignature        string     `gorm:"type:text" json:"guest_signature"`
	RegistrationSignedAt  *time.Time `json:"registration_signed_at"`
	FrontDeskName         string     `gorm:"type:varchar(191)" json:"front_desk_name"`
	CheckedOutBy          string     `gorm:"type:varchar(191)" json:"checked_out_by"`

	CancellationDate   *time.Time `json:"cancellation_date"`
	CancellationReason *string    `gorm:"type:text" json:"cancellation_reason"`

	// Child collections
	Rooms               []ReservationRoom                `gorm:"foreignKey:ReservationId" json:"rooms,omitempty"`
	Guests              []ReservationGuest               `gorm:"foreignKey:ReservationId" json:"guests,omitempty"`
	Extras              []ReservationExtra               `gorm:"foreignKey:ReservationId" json:"extras,omitempty"`
	Inclusions          []ReservationExtra               `gorm:"-" json:"inclusions,omitempty"`
	Payments            []ReservationPayment             `gorm:"foreignKey:ReservationId" json:"payments,omitempty"`
	PaymentTransactions []payment.Payment                `gorm:"foreignKey:ReservationId" json:"payment_transactions,omitempty"`
	Transactions        []finance.GeneralJournal         `gorm:"foreignKey:ReservationId" json:"transactions,omitempty"`
	TransactionSummary  *ReservationTransactionSummary   `gorm:"-" json:"transaction_summary,omitempty"`
	AccessCredentials   []smartlock.RoomAccessCredential `gorm:"foreignKey:ReservationId" json:"access_credentials,omitempty"`
	Items               []ReservationItem                `gorm:"foreignKey:ReservationId" json:"items,omitempty"`
	Logs                []ReservationLog                 `gorm:"foreignKey:ReservationId" json:"logs,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type ReservationTransactionSummary struct {
	TransactionStatus   string  `json:"transaction_status"`
	PaymentType         string  `json:"payment_type"`
	PaymentMethod       string  `json:"payment_method"`
	CardType            string  `json:"card_type"`
	CardNumberMasked    string  `json:"card_number_masked"`
	RoomTotal           float64 `json:"room_total"`
	ExtraPersonTotal    float64 `json:"extra_person_total"`
	ExtrasTotal         float64 `json:"extras_total"`
	InclusionsTotal     float64 `json:"inclusions_total"`
	DiscountAmount      float64 `json:"discount_amount"`
	CreditCardSurcharge float64 `json:"credit_card_surcharge"`
	IncludeTax          bool    `json:"include_tax"`
	TaxRate             float64 `json:"tax_rate"`
	TaxAmount           float64 `json:"tax_amount"`
	GrandTotal          float64 `json:"grand_total"`
	TotalReceived       float64 `json:"total_received"`
	BalanceDue          float64 `json:"balance_due"`
	Deposit             int     `json:"deposit"`
}

type ReservationRoom struct {
	Id                string             `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId     string             `gorm:"type:varchar(191);index;not null" json:"reservation_id"`
	RoomId            string             `gorm:"type:varchar(191);index;not null" json:"room_id"`
	Room              *rooms.Room        `gorm:"foreignKey:RoomId;references:Id" json:"room,omitempty"`
	RoomRateId        *string            `gorm:"type:varchar(191)" json:"room_rate_id"`
	RoomRate          *rate.RoomRate     `gorm:"foreignKey:RoomRateId;references:Id" json:"room_rate,omitempty"`
	RoomUnitId        *string            `gorm:"type:varchar(191);index" json:"room_unit_id"`
	RoomUnit          *unit.RoomUnit     `gorm:"foreignKey:RoomUnitId;references:Id" json:"room_unit,omitempty"`
	RatePlan          string             `gorm:"type:varchar(100);default:'Standard Rate'" json:"rate_plan"`
	OfferCode         *string            `gorm:"type:varchar(191)" json:"offer_code"`
	NightlyRate       float64            `gorm:"type:decimal(12,2);default:0" json:"nightly_rate"`
	WeekendRateActive bool               `gorm:"default:false" json:"weekend_rate_active"`
	TotalNight        int                `gorm:"default:1" json:"total_night"`
	TotalRate         float64            `gorm:"type:decimal(12,2);default:0" json:"total_rate"`
	Discount          float64            `gorm:"type:decimal(12,2);default:0" json:"discount"`
	DiscountType      string             `gorm:"type:varchar(20);default:'idr'" json:"discount_type"`
	Adults            int                `gorm:"default:1" json:"adults"`
	Children          int                `gorm:"default:0" json:"children"`
	Infants           int                `gorm:"default:0" json:"infants"`
	ExtraPersonCount  int                `gorm:"default:0" json:"extra_person_count"`
	ExtraPersonCharge float64            `gorm:"type:decimal(12,2);default:0" json:"extra_person_charge"`
	KeepCurrentRate   bool               `gorm:"default:false" json:"keep_current_rate"`
	Guests            []ReservationGuest `gorm:"foreignKey:ReservationRoomId" json:"guests,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

func (ReservationRoom) TableName() string {
	return "reservation_rooms"
}

type ReservationGuest struct {
	Id                string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId     string    `gorm:"type:varchar(191);index;not null" json:"reservation_id"`
	ReservationRoomId *string   `gorm:"type:varchar(191);index" json:"reservation_room_id"`
	GuestId           *string   `gorm:"type:varchar(191);index" json:"guest_id"`
	FirstName         string    `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName          string    `gorm:"type:varchar(100)" json:"last_name"`
	Email             string    `gorm:"type:varchar(191)" json:"email"`
	Phone             string    `gorm:"type:varchar(50)" json:"phone"`
	IdentityTypeId    *string   `gorm:"type:varchar(191)" json:"identity_type_id"`
	IdentityNumber    string    `gorm:"type:varchar(100)" json:"identity_number"`
	GuestCategory     string    `gorm:"type:varchar(20);default:'adult'" json:"guest_category"`
	IsPrimary         bool      `gorm:"default:false" json:"is_primary"`
	CreatedAt         time.Time `json:"created_at"`
}

func (ReservationGuest) TableName() string {
	return "reservation_guests"
}

type ReservationExtra struct {
	Id                string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId     string    `gorm:"type:varchar(191);index;not null" json:"reservation_id"`
	ReservationRoomId *string   `gorm:"type:varchar(191);index" json:"reservation_room_id"`
	Name              string    `gorm:"type:varchar(191);not null" json:"name"`
	Category          string    `gorm:"type:varchar(50);default:'extra'" json:"category"`
	Quantity          int       `gorm:"default:1" json:"quantity"`
	UnitPrice         float64   `gorm:"type:decimal(12,2);default:0" json:"unit_price"`
	TotalPrice        float64   `gorm:"type:decimal(12,2);default:0" json:"total_price"`
	Notes             string    `gorm:"type:text" json:"notes"`
	CreatedAt         time.Time `json:"created_at"`
}

func (ReservationExtra) TableName() string {
	return "reservation_extras"
}

type ReservationPayment struct {
	Id               string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId    string    `gorm:"type:varchar(191);index;not null" json:"reservation_id"`
	Amount           float64   `gorm:"type:decimal(12,2);not null" json:"amount"`
	PaymentMethod    string    `gorm:"type:varchar(100)" json:"payment_method"`
	CardType         string    `gorm:"type:varchar(50)" json:"card_type"`
	CardNumberMasked string    `gorm:"type:varchar(50)" json:"card_number_masked"`
	ReferenceNumber  string    `gorm:"type:varchar(100)" json:"reference_number"`
	Status           string    `gorm:"type:varchar(50);default:'received'" json:"status"`
	PaidAt           time.Time `json:"paid_at"`
	Notes            string    `gorm:"type:text" json:"notes"`
	HandledById      *string   `gorm:"type:varchar(191)" json:"handled_by_id"`
	CreatedAt        time.Time `json:"created_at"`
}

func (ReservationPayment) TableName() string {
	return "reservation_payments"
}

type ReservationItem struct {
	Id            string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId string    `gorm:"type:varchar(191);index;not null" json:"reservation_id"`
	RoomUnitId    string    `gorm:"type:varchar(191);index;not null" json:"room_unit_id"`
	StayDate      time.Time `gorm:"type:date;not null" json:"stay_date"`
	RateApplied   float64   `gorm:"type:decimal(12,2);not null" json:"rate_applied"`
	CreatedAt     time.Time `json:"created_at"`
}

func (ReservationItem) TableName() string {
	return "reservation_items"
}

type ReservationLog struct {
	Id            string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId string    `gorm:"type:varchar(191);index" json:"reservation_id"`
	Action        string    `gorm:"type:varchar(50)" json:"action"` // "check_in" | "check_out"
	Timestamp     time.Time `json:"timestamp"`
	IsEarly       bool      `gorm:"default:false" json:"is_early"`
	Notes         string    `json:"notes"`
	HandledById   *string   `gorm:"type:varchar(191)" json:"handled_by_id"`
	CreatedAt     time.Time `json:"created_at"`
}

func (ReservationLog) TableName() string {
	return "reservation_logs"
}

type Inclusion struct {
	Id          string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Name        string         `gorm:"type:varchar(191);not null" json:"name"`
	Category    string         `gorm:"type:varchar(100);default:'general'" json:"category"`
	Description string         `gorm:"type:text" json:"description"`
	Price       float64        `gorm:"type:decimal(12,2);default:0" json:"price"`
	Unit        string         `gorm:"type:varchar(50);default:'per_stay'" json:"unit"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	SortOrder   int            `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Inclusion) TableName() string {
	return "inclusions"
}

type ReservationFormOptions struct {
	Rooms               []rooms.Room                   `json:"rooms"`
	IdentityTypes       []guest.IdentityType           `json:"identity_types"`
	PaymentMethods      []payment_method.PaymentMethod `json:"payment_methods"`
	Channels            []channel.Channel              `json:"channels"`
	Inclusions          []Inclusion                    `json:"inclusions"`
	RatePlans           []string                       `json:"rate_plans"`
	PaymentTypes        []string                       `json:"payment_types"`
	CardBrands          []string                       `json:"card_brands"`
	BookingStatuses     []string                       `json:"booking_statuses"`
	Sources             []string                       `json:"sources"`
	StandardCheckInTime string                         `json:"standard_check_in_time"`
	DefaultTaxRate      float64                        `json:"default_tax_rate"`
}
