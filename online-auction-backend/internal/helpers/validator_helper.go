// internal/helpers/validator_helper.go
package helpers

import (
	"github.com/go-playground/validator/v10"
)

// Validate pointer to struct
var Validate *validator.Validate

func init() {
	Validate = validator.New()
}
