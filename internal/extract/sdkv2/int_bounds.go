package sdkv2

import (
	"strconv"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

type (
	IntBetweenExtractor struct{}
	IntAtLeastExtractor struct{}
	IntAtMostExtractor  struct{}
)

var (
	_ ValidatorExtractor = IntBetweenExtractor{}
	_ ValidatorExtractor = IntAtLeastExtractor{}
	_ ValidatorExtractor = IntAtMostExtractor{}
)

func (IntBetweenExtractor) Extract(message string, value any) (model.Constraint, bool) {
	if _, ok := value.(int); !ok {
		return model.Constraint{}, false
	}

	return extractRange(message, "expected ", ")"+gotSuffix(value), model.ConstraintTypeRange)
}

func (IntBetweenExtractor) ValidateFuncName() string {
	return "IntBetween"
}

func (IntAtLeastExtractor) Extract(message string, value any) (model.Constraint, bool) {
	return extractIntBound(message, value, " to be at least (", model.ConstraintTypeMin)
}

func (IntAtLeastExtractor) ValidateFuncName() string {
	return "IntAtLeast"
}

func (IntAtMostExtractor) Extract(message string, value any) (model.Constraint, bool) {
	return extractIntBound(message, value, " to be at most (", model.ConstraintTypeMax)
}

func (IntAtMostExtractor) ValidateFuncName() string {
	return "IntAtMost"
}

func extractRange(message, prefix, suffix string, constraintType model.ConstraintType) (model.Constraint, bool) {
	body, ok := parseMessage(message, prefix, " to be in the range (", suffix)
	if !ok {
		return model.Constraint{}, false
	}

	bounds := integerRange.FindStringSubmatch(body)
	if len(bounds) != 3 || !validBounds(bounds[1], bounds[2]) {
		return model.Constraint{}, false
	}

	return model.Constraint{
		Type:   constraintType,
		Values: bounds[1:],
	}, true
}

func extractIntBound(message string, value any, phrase string, constraintType model.ConstraintType) (model.Constraint, bool) {
	if _, ok := value.(int); !ok {
		return model.Constraint{}, false
	}

	body, ok := parseMessage(message, "expected ", phrase, ")"+gotSuffix(value))
	if !ok || !integerValue.MatchString(body) {
		return model.Constraint{}, false
	}

	if _, err := strconv.Atoi(body); err != nil {
		return model.Constraint{}, false
	}

	return model.Constraint{
		Type:   constraintType,
		Values: []string{body},
	}, true
}
