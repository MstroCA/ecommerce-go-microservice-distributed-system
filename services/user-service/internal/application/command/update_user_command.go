package command

type UpdateUserCommand struct {
	UserID      string `json:"user_id"      validate:"required,uuid4"`
	FirstName   string `json:"first_name"   validate:"required,min=1,max=50"`
	LastName    string `json:"last_name"    validate:"required,min=1,max=50"`
	PhoneNumber string `json:"phone_number"`
}

type ChangePasswordCommand struct {
	UserID      string `json:"user_id"      validate:"required"`
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72"`
}
