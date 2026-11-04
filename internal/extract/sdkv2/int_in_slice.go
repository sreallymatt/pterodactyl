package sdkv2

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type IntInSliceExtractor struct{}

var _ ValidatorExtractor = &IntInSliceExtractor{}

func (i IntInSliceExtractor) Matches(name string, typ schema.ValueType) bool {
	return matchesValidator(name, i.ValidateFuncName(), typ, schema.TypeInt)
}

func (IntInSliceExtractor) ValidateFuncName() string {
	return "IntInSlice"
}

func (IntInSliceExtractor) Extract(fn schema.SchemaValidateFunc) []model.Constraint {
	for _, value := range []int{0, math.MinInt, math.MaxInt} {
		message := probe(fn, value)
		prefix := "expected " + probeKey + " to be one of ["
		suffix := fmt.Sprintf("], got %d", value)

		body, ok := validatorMessageBody(message, prefix, suffix)
		if !ok {
			continue
		}

		values := strings.Fields(body)
		if len(values) == 0 {
			return nil
		}
		for _, item := range values {
			if _, err := strconv.Atoi(item); err != nil {
				return nil
			}
		}

		return []model.Constraint{{
			Type:   model.ConstraintTypeElements,
			Values: values,
		}}
	}

	return nil
}
