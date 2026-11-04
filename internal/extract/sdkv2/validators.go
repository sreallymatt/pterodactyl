package sdkv2

import (
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

const probeKey = "pterodactyl_validator_probe"

var integerRange = regexp.MustCompile(`^(-?[0-9]+) - (-?[0-9]+)$`)

func extractors() validatorRegistry {
	return validatorRegistry{
		"IntBetween":       IntBetweenExtractor{},
		"IntAtLeast":       IntAtLeastExtractor{},
		"IntAtMost":        IntAtMostExtractor{},
		"IntInSlice":       IntInSliceExtractor{},
		"StringInSlice":    StringInSliceExtractor{},
		"StringLenBetween": StringLenBetweenExtractor{},
	}
}

// TODO: support SchemaValidateDiagFunc?
type ValidatorExtractor interface {
	Extract(fn schema.SchemaValidateFunc) []model.Constraint
	Matches(name string, typ schema.ValueType) bool
	ValidateFuncName() string
}

type validatorRegistry map[string]ValidatorExtractor

func (r validatorRegistry) Extract(fn schema.SchemaValidateFunc, typ schema.ValueType) []model.Constraint {
	if fn == nil {
		return nil
	}

	function := runtime.FuncForPC(reflect.ValueOf(fn).Pointer())
	if function == nil {
		return nil
	}

	symbol := function.Name()
	return runValidatorExtractor(r[validatorName(symbol)], symbol, fn, typ)
}

func validatorName(symbol string) string {
	if index := strings.LastIndex(symbol, ".func"); index >= 0 {
		suffix := symbol[index+len(".func"):]
		if suffix != "" && strings.Trim(suffix, "0123456789") == "" {
			symbol = symbol[:index]
		}
	}

	if index := strings.LastIndex(symbol, "."); index >= 0 {
		return symbol[index+1:]
	}

	return ""
}

// Recover from panics in either matching or extraction.
func runValidatorExtractor(handler ValidatorExtractor, symbol string, fn schema.SchemaValidateFunc, typ schema.ValueType) (result []model.Constraint) {
	defer func() {
		if recover() != nil {
			result = nil
		}
	}()

	if handler != nil && handler.Matches(symbol, typ) {
		return handler.Extract(fn)
	}

	return nil
}

func matchesValidator(symbol, name string, typ, expected schema.ValueType) bool {
	if typ != expected || validatorName(symbol) != name {
		return false
	}

	index := strings.LastIndex(symbol, ".func")
	if index < 0 {
		return false
	}

	suffix := symbol[index+len(".func"):]
	return suffix != "" && strings.Trim(suffix, "0123456789") == ""
}

func extractValidator(fn schema.SchemaValidateFunc, typ schema.ValueType) []model.Constraint {
	return extractors().Extract(fn, typ)
}

func probe(fn schema.SchemaValidateFunc, value any) string {
	warnings, errs := fn(value, probeKey)
	if len(warnings) != 0 || len(errs) != 1 || errs[0] == nil {
		return ""
	}

	return errs[0].Error()
}

func validatorMessageBody(message, prefix, suffix string) (string, bool) {
	body, ok := strings.CutPrefix(message, prefix)
	if !ok {
		return "", false
	}

	return strings.CutSuffix(body, suffix)
}

func validBounds(minimum, maximum string) bool {
	minValue, errMin := strconv.Atoi(minimum)
	maxValue, errMax := strconv.Atoi(maximum)

	return errMin == nil && errMax == nil && minValue <= maxValue
}
