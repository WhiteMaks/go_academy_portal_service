package util

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// RegisterBindingValidators registers project-specific gin binding rules.
func RegisterBindingValidators() error {
	engine, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("binding validator engine is not *validator.Validate")
	}
	return engine.RegisterValidation("e164", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		switch field.Kind() {
		case reflect.String:
			return IsPhoneE164(field.String())
		case reflect.Ptr:
			if field.IsNil() {
				return true
			}
			if field.Elem().Kind() != reflect.String {
				return false
			}
			raw := strings.TrimSpace(field.Elem().String())
			if raw == "" {
				return true
			}
			return IsPhoneE164(raw)
		default:
			return false
		}
	})
}
