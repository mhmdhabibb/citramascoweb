package dto

type CreateRoomRequest struct {
	Name            string   `json:"name" form:"name"`
	Image           string   `json:"image" form:"-"`
	CategoryId      string   `json:"category_id" form:"category_id" binding:"required"`
	TypeId          string   `json:"type_id" form:"type_id" binding:"required"`
	WindowType      string   `json:"window_type" form:"window_type"`
	RoomRateId      *string  `json:"room_rate_id" form:"room_rate_id"`
	Price           int      `json:"price" form:"price"`
	WeekendPrice    int      `json:"weekend_price" form:"weekend_price"`
	ExtraPersonRate int      `json:"extra_person_rate" form:"extra_person_rate"`
	Capacity        int      `json:"capacity" form:"capacity"`
	AdultCapacity   int      `json:"adult_capacity" form:"adult_capacity"`
	ChildCapacity   *int     `json:"child_capacity" form:"child_capacity"`
	Size            int      `json:"size" form:"size"`
	BedTypeId       *string  `json:"bed_type_id" form:"bed_type_id"`
	Status          string   `json:"status" form:"status"`
	Description     string   `json:"description" form:"description"`
	FacilityIds     []string `json:"facility_ids" form:"facility_ids"`
	PhotoUrls       []string `json:"photo_urls" form:"photo_urls"`
	ImageBedTypeIds []string `json:"image_bed_type_ids" form:"image_bed_type_ids"`
	PhotoBedTypeIds []string `json:"photo_bed_type_ids" form:"photo_bed_type_ids"`
	IsOffer         *bool    `json:"is_offer" form:"is_offer"`
	OfferCode       *string  `json:"offer_code" form:"offer_code"`
}

type UpdateRoomRequest struct {
	Name            string   `json:"name" form:"name"`
	Image           string   `json:"image" form:"-"`
	CategoryId      string   `json:"category_id" form:"category_id"`
	TypeId          string   `json:"type_id" form:"type_id"`
	WindowType      string   `json:"window_type" form:"window_type"`
	RoomRateId      *string  `json:"room_rate_id" form:"room_rate_id"`
	Price           int      `json:"price" form:"price"`
	WeekendPrice    int      `json:"weekend_price" form:"weekend_price"`
	ExtraPersonRate int      `json:"extra_person_rate" form:"extra_person_rate"`
	Capacity        int      `json:"capacity" form:"capacity"`
	AdultCapacity   int      `json:"adult_capacity" form:"adult_capacity"`
	ChildCapacity   *int     `json:"child_capacity" form:"child_capacity"`
	Size            int      `json:"size" form:"size"`
	BedTypeId       *string  `json:"bed_type_id" form:"bed_type_id"`
	Status          string   `json:"status" form:"status"`
	Description     string   `json:"description" form:"description"`
	FacilityIds     []string `json:"facility_ids" form:"facility_ids"`
	PhotoUrls       []string `json:"photo_urls" form:"photo_urls"`
	ImageBedTypeIds []string `json:"image_bed_type_ids" form:"image_bed_type_ids"`
	PhotoBedTypeIds []string `json:"photo_bed_type_ids" form:"photo_bed_type_ids"`
	IsOffer         *bool    `json:"is_offer" form:"is_offer"`
	OfferCode       *string  `json:"offer_code" form:"offer_code"`
}

type SyncRoomFacilitiesRequest struct {
	FacilityIds []string `json:"facility_ids" binding:"required"`
}

type AddRoomPhotoRequest struct {
	BedTypeId string `json:"bed_type_id" form:"bed_type_id"`
	ImageUrl  string `json:"image_url"`
	IsPrimary bool   `json:"is_primary"`
}
