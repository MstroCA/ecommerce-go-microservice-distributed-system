package command

type CreateUserCommand struct {
	Email       string `json:"email"        validate:"required,email"`
	Password    string `json:"password"     validate:"required,min=8,max=72"`
	FirstName   string `json:"first_name"   validate:"required,min=1,max=50"`
	LastName    string `json:"last_name"    validate:"required,min=1,max=50"`
	PhoneNumber string `json:"phone_number" validate:"omitempty"`
}

type CreateUserResult struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}
