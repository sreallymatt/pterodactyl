package sdkv2

import (
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type StringInSliceExtractor struct{}

var _ ValidatorExtractor = &StringInSliceExtractor{}

func (StringInSliceExtractor) Extract(fn schema.SchemaValidateFunc) []model.Constraint {
	for _, value := range []string{probeKey + "_value", "", "\x00"} {
		message := probe(fn, value)
		prefix := "expected " + probeKey + " to be one of ["
		suffix := "], got " + value

		body, ok := validatorMessageBody(message, prefix, suffix)
		if !ok {
			continue
		}

		values, ok := quotedStrings(body)
		if ok && len(values) > 0 {
			return []model.Constraint{{
				Type:   model.ConstraintTypeElements,
				Values: values,
			}}
		}
	}

	return nil
}

func (s StringInSliceExtractor) Matches(name string, typ schema.ValueType) bool {
	return matchesValidator(name, s.ValidateFuncName(), typ, schema.TypeString)
}

func (StringInSliceExtractor) ValidateFuncName() string {
	return "StringInSlice"
}

func quotedStrings(input string) ([]string, bool) {
	var values []string

	for input != "" {
		if input[0] != '"' {
			return nil, false
		}

		end := 1
		for end < len(input) {
			if input[end] == '\\' {
				end += 2
				continue
			}
			if input[end] == '"' {
				break
			}
			end++
		}
		if end >= len(input) {
			return nil, false
		}

		value, err := strconv.Unquote(input[:end+1])
		if err != nil {
			return nil, false
		}

		values = append(values, value)
		input = input[end+1:]
		if input != "" {
			if input[0] != ' ' {
				return nil, false
			}
			input = input[1:]
		}
	}

	return values, true
}
