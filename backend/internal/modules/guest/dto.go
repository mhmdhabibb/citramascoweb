package guest

type CreateIdentityTypeRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateIdentityTypeRequest struct {
	Name string `json:"name" binding:"required"`
}

type CreateGuestRequest struct {
	Title          string  `json:"title"`
	FirstName      string  `json:"first_name" binding:"required"`
	LastName       string  `json:"last_name"`
	IdentityTypeId    *string `json:"identity_type_id"`
	IdentityTypeOther string  `json:"identity_type_other"`
	IdentityNumber    string  `json:"identity_number"`
	IdentityImage     string  `json:"identity_image"`
	DateOfBirth       string  `json:"date_of_birth"`
	Email          string  `json:"email"`
	Phone          string  `json:"phone"`
	Organization   string  `json:"organization"`
	City           string  `json:"city"`
	Country        string  `json:"country"`
	PostalCode     string  `json:"postal_code"`
	Nationality    string  `json:"nationality"`
	Address        string  `json:"address"`
	GuestType      string  `json:"guest_type"`
}

type UpdateGuestRequest struct {
	Title          string  `json:"title"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	IdentityTypeId    *string `json:"identity_type_id"`
	IdentityTypeOther string  `json:"identity_type_other"`
	IdentityNumber    string  `json:"identity_number"`
	IdentityImage     string  `json:"identity_image"`
	DateOfBirth       string  `json:"date_of_birth"`
	Email          string  `json:"email"`
	Phone          string  `json:"phone"`
	Organization   string  `json:"organization"`
	City           string  `json:"city"`
	Country        string  `json:"country"`
	PostalCode     string  `json:"postal_code"`
	Nationality    string  `json:"nationality"`
	Address        string  `json:"address"`
	GuestType      string  `json:"guest_type"`
}
