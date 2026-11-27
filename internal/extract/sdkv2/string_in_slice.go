package sdkv2

import (
	"strconv"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

type StringInSliceExtractor struct{}

var _ ValidatorExtractor = StringInSliceExtractor{}

func (StringInSliceExtractor) Extract(message string, value any) (model.Constraint, bool) {
	if _, ok := value.(string); !ok {
		return model.Constraint{}, false
	}

	body, ok := parseMessage(message, "expected ", " to be one of [", "]"+gotSuffix(value))
	if !ok {
		return model.Constraint{}, false
	}

	values, ok := quotedStrings(body)
	if !ok || len(values) == 0 {
		return model.Constraint{}, false
	}

	return model.Constraint{
		Type:   model.ConstraintTypeElements,
		Values: values,
	}, true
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
