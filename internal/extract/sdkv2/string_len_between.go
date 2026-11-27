package sdkv2

import (
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type StringLenBetweenExtractor struct{}

var _ ValidatorExtractor = StringLenBetweenExtractor{}

func (StringLenBetweenExtractor) Extract(message string, value any) (model.Constraint, bool) {
	if _, ok := value.(string); !ok {
		return model.Constraint{}, false
	}

	return extractRange(message, "expected length of ", ")"+gotSuffix(value), model.ConstraintTypeStringLengthRange)
}

func (StringLenBetweenExtractor) ValidateFuncName() string {
	return "StringLenBetween"
}
