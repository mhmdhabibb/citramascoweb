package member

// RegisterMemberRequest is the payload to sign up and become a member.
type RegisterMemberRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginMemberRequest is the payload for member sign-in.
type LoginMemberRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UpdateMemberProfileRequest updates editable fields on the authenticated member's profile.
type UpdateMemberProfileRequest struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

// MemberAuthResponse is returned on successful registration or login.
type MemberAuthResponse struct {
	Token  string  `json:"token"`
	Member *Member `json:"member"`
}
