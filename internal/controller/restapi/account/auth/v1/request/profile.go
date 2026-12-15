package request

type CreateProfileRequest struct {
	FirstName string `json:"first_name" binding:"required,max=100"`
	LastName  string `json:"last_name" binding:"required,max=100"`
	Bio       string `json:"bio" binding:"omitempty,max=500"`
}

type UpdateProfileRequest struct {
	FirstName *string `json:"first_name,omitempty" binding:"omitempty,max=100"`
	LastName  *string `json:"last_name,omitempty" binding:"omitempty,max=100"`
	Bio       *string `json:"bio,omitempty" binding:"omitempty,max=500"`
}
