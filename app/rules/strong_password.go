package rules

import (
	"unicode"

	"github.com/goravel/framework/contracts/validation"
)

type StrongPassword struct {
}

// Signature The name of the rule.
func (receiver *StrongPassword) Signature() string {
	return "strong_password"
}

// Passes Determine if the validation rule passes.
func (receiver *StrongPassword) Passes(data validation.Data, val any, options ...any) bool {
	password, ok := val.(string)
	if !ok {
		return false
	}

	var hasUpper, hasLower, hasNumber bool

	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasNumber = true
		}
	}

	return hasUpper && hasLower && hasNumber
}

// Message Get the validation error message.
func (receiver *StrongPassword) Message() string {
	return "Password must contain at least one uppercase letter, one lowercase letter, and one number"
}
