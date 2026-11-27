package sdkv2

import (
	"strconv"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

type IntInSliceExtractor struct{}

var _ ValidatorExtractor = IntInSliceExtractor{}

func (IntInSliceExtractor) Extract(message string, value any) (model.Constraint, bool) {
	if _, ok := value.(int); !ok {
		return model.Constraint{}, false
	}

	body, ok := parseMessage(message, "expected ", " to be one of [", "]"+gotSuffix(value))
	if !ok {
		return model.Constraint{}, false
	}

	values := strings.Fields(body)
	if len(values) == 0 {
		return model.Constraint{}, false
	}

	for _, item := range values {
		if _, err := strconv.Atoi(item); err != nil {
			return model.Constraint{}, false
		}
	}

	return model.Constraint{
		Type:   model.ConstraintTypeElements,
		Values: values,
	}, true
}

func (IntInSliceExtractor) ValidateFuncName() string {
	return "IntInSlice"
}
