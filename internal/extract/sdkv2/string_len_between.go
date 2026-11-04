package sdkv2

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type StringLenBetweenExtractor struct{}

var _ ValidatorExtractor = &StringLenBetweenExtractor{}

func (s StringLenBetweenExtractor) Matches(name string, typ schema.ValueType) bool {
	return matchesValidator(name, s.ValidateFuncName(), typ, schema.TypeString)
}

func (StringLenBetweenExtractor) ValidateFuncName() string {
	return "StringLenBetween"
}

func (StringLenBetweenExtractor) Extract(fn schema.SchemaValidateFunc) []model.Constraint {
	for _, value := range []string{"", strings.Repeat("x", 256)} {
		message := probe(fn, value)
		prefix := "expected length of " + probeKey + " to be in the range ("
		suffix := "), got " + value

		body, ok := validatorMessageBody(message, prefix, suffix)
		if !ok {
			continue
		}

		bounds := integerRange.FindStringSubmatch(body)
		if len(bounds) == 3 && validBounds(bounds[1], bounds[2]) {
			return []model.Constraint{{
				Type:   model.ConstraintTypeStringLengthRange,
				Values: bounds[1:],
			}}
		}
	}

	return nil
}
