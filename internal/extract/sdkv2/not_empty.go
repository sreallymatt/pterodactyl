package sdkv2

import (
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type (
	StringIsNotEmptyExtractor struct{}
	NoZeroValuesExtractor     struct{}
)

var (
	_ ValidatorExtractor = StringIsNotEmptyExtractor{}
	_ ValidatorExtractor = NoZeroValuesExtractor{}
)

func (StringIsNotEmptyExtractor) Extract(message string, value any) (model.Constraint, bool) {
	if v, ok := value.(string); !ok || v != "" {
		return model.Constraint{}, false
	}

	body, ok := parseMessage(message, "expected ", " to not be an empty string", gotSuffix(value))
	if !ok || body != "" {
		return model.Constraint{}, false
	}

	return notEmpty(""), true
}

func (StringIsNotEmptyExtractor) ValidateFuncName() string {
	return "StringIsNotEmpty"
}

func (NoZeroValuesExtractor) Extract(message string, value any) (model.Constraint, bool) {
	var phrase, zero string

	switch v := value.(type) {
	case string:
		if v != "" {
			return model.Constraint{}, false
		}

		phrase = " must not be empty"
		zero = ""
	case int:
		if v != 0 {
			return model.Constraint{}, false
		}

		phrase = " must not be zero"
		zero = "0"
	default:
		return model.Constraint{}, false
	}

	body, ok := parseMessage(message, "", phrase, gotSuffix(value))
	if !ok || body != "" {
		return model.Constraint{}, false
	}

	return notEmpty(zero), true
}

func (NoZeroValuesExtractor) ValidateFuncName() string {
	return "NoZeroValues"
}

func notEmpty(zero string) model.Constraint {
	return model.Constraint{
		Type:   model.ConstraintTypeNotEmpty,
		Values: []string{zero},
	}
}
