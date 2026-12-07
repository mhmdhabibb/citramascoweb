package payment_method

type CreatePaymentMethodRequest struct {
	Code           string  `json:"code" binding:"required"`
	Name           string  `json:"name" binding:"required"`
	Category       string  `json:"category"`
	SurchargeType  string  `json:"surcharge_type"`
	SurchargeValue float64 `json:"surcharge_value"`
	AccountCode    string  `json:"account_code"`
	Description    string  `json:"description"`
	Icon           string  `json:"icon"`
	IsActive       *bool   `json:"is_active"`
	RequiresRef    *bool   `json:"requires_ref"`
	SortOrder      *int    `json:"sort_order"`
}

type UpdatePaymentMethodRequest struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Category       string   `json:"category"`
	SurchargeType  string   `json:"surcharge_type"`
	SurchargeValue *float64 `json:"surcharge_value"`
	AccountCode    string   `json:"account_code"`
	Description    *string  `json:"description"`
	Icon           *string  `json:"icon"`
	IsActive       *bool    `json:"is_active"`
	RequiresRef    *bool    `json:"requires_ref"`
	SortOrder      *int     `json:"sort_order"`
}

type UpdatePaymentMethodStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}
