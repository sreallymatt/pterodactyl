package sdkv2

import (
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type (
	IntBetweenExtractor struct{}
	IntAtLeastExtractor struct{}
	IntAtMostExtractor  struct{}
)

var integerValue = regexp.MustCompile(`^-?[0-9]+$`)

var (
	_ ValidatorExtractor = &IntBetweenExtractor{}
	_ ValidatorExtractor = &IntAtLeastExtractor{}
	_ ValidatorExtractor = &IntAtMostExtractor{}
)

func (i IntBetweenExtractor) Matches(name string, typ schema.ValueType) bool {
	return matchesValidator(name, i.ValidateFuncName(), typ, schema.TypeInt)
}

func (i IntBetweenExtractor) Extract(fn schema.SchemaValidateFunc) []model.Constraint {
	return extractIntegerConstraint(fn, i.ValidateFuncName())
}

func (IntBetweenExtractor) ValidateFuncName() string {
	return "IntBetween"
}

func (i IntAtLeastExtractor) Matches(name string, typ schema.ValueType) bool {
	return matchesValidator(name, i.ValidateFuncName(), typ, schema.TypeInt)
}

func (i IntAtLeastExtractor) Extract(fn schema.SchemaValidateFunc) []model.Constraint {
	return extractIntegerConstraint(fn, i.ValidateFuncName())
}

func (IntAtLeastExtractor) ValidateFuncName() string {
	return "IntAtLeast"
}

func (i IntAtMostExtractor) Matches(name string, typ schema.ValueType) bool {
	return matchesValidator(name, i.ValidateFuncName(), typ, schema.TypeInt)
}

func (i IntAtMostExtractor) Extract(fn schema.SchemaValidateFunc) []model.Constraint {
	return extractIntegerConstraint(fn, i.ValidateFuncName())
}

func (IntAtMostExtractor) ValidateFuncName() string {
	return "IntAtMost"
}

func extractIntegerConstraint(fn schema.SchemaValidateFunc, name string) []model.Constraint {
	for _, value := range []int{math.MinInt, math.MaxInt} {
		message := probe(fn, value)
		prefix := "expected " + probeKey + " to be "
		suffix := fmt.Sprintf(", got %d", value)

		body, ok := validatorMessageBody(message, prefix, suffix)
		if !ok {
			continue
		}

		if constraint := integerConstraint(name, body); constraint != nil {
			return []model.Constraint{*constraint}
		}
	}

	return nil
}

func integerConstraint(name, body string) *model.Constraint {
	switch name {
	case "IntBetween":
		value, ok := validatorMessageBody(body, "in the range (", ")")
		if !ok {
			return nil
		}

		bounds := integerRange.FindStringSubmatch(value)
		if len(bounds) == 3 && validBounds(bounds[1], bounds[2]) {
			return &model.Constraint{
				Type:   model.ConstraintTypeRange,
				Values: bounds[1:],
			}
		}
	case "IntAtLeast", "IntAtMost":
		prefix := "at least ("
		constraintType := model.ConstraintTypeMin
		if name == "IntAtMost" {
			prefix = "at most ("
			constraintType = model.ConstraintTypeMax
		}

		value, ok := validatorMessageBody(body, prefix, ")")
		if !ok || !integerValue.MatchString(value) {
			return nil
		}
		if _, err := strconv.Atoi(value); err != nil {
			return nil
		}

		return &model.Constraint{
			Type:   constraintType,
			Values: []string{value},
		}
	}

	return nil
}
