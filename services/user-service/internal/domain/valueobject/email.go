package valueobject

import (
	"fmt"
	"net/mail"
	"strings"
)

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return Email{}, fmt.Errorf("email cannot be empty")
	}
	if _, err := mail.ParseAddress(value); err != nil {
		return Email{}, fmt.Errorf("invalid email address: %s", value)
	}
	return Email{value: value}, nil
}

func (e Email) String() string    { return e.value }
func (e Email) IsZero() bool      { return e.value == "" }
func (e Email) Equals(o Email) bool { return e.value == o.value }

func (e Email) MarshalJSON() ([]byte, error) {
	return []byte(`"` + e.value + `"`), nil
}

func (e *Email) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	v, err := NewEmail(s)
	if err != nil {
		return err
	}
	*e = v
	return nil
}
