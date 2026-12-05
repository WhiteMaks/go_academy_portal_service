package model

import (
	"errors"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func RegisterSpecializationBindingValidatorsFromGin() error {
	engine, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return errors.New("binding validator engine is not *validator.Validate")
	}
	return RegisterSpecializationBindingValidators(engine)
}

func RegisterSpecializationBindingValidators(v *validator.Validate) error {
	if err := v.RegisterValidation("specialization_name_max", validateSpecializationNameMax); err != nil {
		return err
	}
	if err := v.RegisterValidation("specializations_search_q_max", validateSpecializationsSearchQMax); err != nil {
		return err
	}
	return v.RegisterValidation("specializations_page_limit", validateSpecializationsPageLimit)
}

func validateSpecializationNameMax(fl validator.FieldLevel) bool {
	s, ok := validatorStringField(fl)
	if !ok {
		return false
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	return utf8.RuneCountInString(s) <= SpecializationNameMaxLen
}

func validateSpecializationsSearchQMax(fl validator.FieldLevel) bool {
	s, ok := validatorStringField(fl)
	if !ok {
		return false
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	return utf8.RuneCountInString(s) <= SpecializationsSearchQMaxLen
}

func validateSpecializationsPageLimit(fl validator.FieldLevel) bool {
	if fl.Field().Kind() != reflect.Int {
		return false
	}
	v := fl.Field().Int()
	if v == 0 {
		return true
	}
	if v < 0 {
		return false
	}
	return v <= int64(SpecializationsListMaxLimit)
}

func ValidateSpecializationCreateFieldLengths(req PostSpecializationV1Request) error {
	if runeLen(strings.TrimSpace(req.Name)) > SpecializationNameMaxLen {
		return errors.New("specialization field too long")
	}
	return nil
}

func ValidateGetSpecializationsV1Query(query GetSpecializationsV1Query) error {
	if runeLen(strings.TrimSpace(query.Q)) > SpecializationsSearchQMaxLen {
		return errors.New("search query too long")
	}
	if query.Limit < 0 || query.Limit > SpecializationsListMaxLimit {
		return errors.New("invalid limit")
	}
	if query.Offset < 0 {
		return errors.New("invalid offset")
	}
	return nil
}
