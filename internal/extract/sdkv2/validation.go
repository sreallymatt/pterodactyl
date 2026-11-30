package sdkv2

import (
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

const probeKey = "pterodactyl_validator_probe"

var extractors = map[schema.ValueType][]ValidatorExtractor{
	schema.TypeInt: {
		IntBetweenExtractor{},
		IntAtLeastExtractor{},
		IntAtMostExtractor{},
		IntInSliceExtractor{},
		NoZeroValuesExtractor{},
	},
	schema.TypeString: {
		StringInSliceExtractor{},
		StringLenBetweenExtractor{},
		StringIsNotEmptyExtractor{},
		NoZeroValuesExtractor{},
	},
}

type ValidatorExtractor interface {
	Extract(message string, value any) (model.Constraint, bool)
	ValidateFuncName() string // TODO unused for now, consider removing, possible usage = short-circuit on specific known unsupported ValidateFuncs?
}

type probeResult struct {
	value       any
	constraints []model.Constraint
	errors      int
}

func extractConstraints(fn schema.SchemaValidateFunc, diagFn schema.SchemaValidateDiagFunc, typ schema.ValueType) (result []model.Constraint) { //nolint:staticcheck // most providers still use this deprecated func, so need to extract constraints from it
	defer func() {
		if recover() != nil {
			result = nil
		}
	}()

	p := newProber(fn, diagFn)
	exts := extractors[typ]
	if p == nil || len(exts) == 0 {
		return nil
	}

	results, ok := runProbes(p, typ, exts)
	if !ok {
		return nil
	}

	constraints := collect(results)
	if len(constraints) == 0 || !consistent(results, constraints) {
		return nil
	}

	if !verify(p, typ, exts, constraints) {
		return nil
	}

	return pruneNotEmpty(constraints, typ)
}

func runProbes(p prober, typ schema.ValueType, exts []ValidatorExtractor) ([]probeResult, bool) {
	values := probeValues(typ)
	results := make([]probeResult, 0, len(values)+len(probeLengths))

	for _, value := range values {
		result, ok := probeOnce(p, value, exts)
		if !ok {
			return nil, false
		}

		results = append(results, result)
	}

	if typ != schema.TypeString {
		return results, true
	}

	for _, value := range probeLengths {
		result, ok := probeOnce(p, value, exts)
		if !ok {
			return nil, false
		}

		results = append(results, result)
		if result.errors > 0 {
			break
		}
	}

	return results, true
}

func probeOnce(p prober, value any, exts []ValidatorExtractor) (probeResult, bool) {
	result := probeResult{
		value: value,
	}

	for _, candidates := range p(value) {
		constraint, ok := classify(candidates, value, exts)
		if !ok {
			return probeResult{}, false
		}
		result.constraints = append(result.constraints, constraint)
		result.errors++
	}

	return result, true
}

func classify(candidates []string, value any, exts []ValidatorExtractor) (model.Constraint, bool) {
	for _, message := range candidates {
		for _, e := range exts {
			if constraint, ok := e.Extract(message, value); ok {
				return constraint, true
			}
		}
	}

	return model.Constraint{}, false
}

func collect(results []probeResult) []model.Constraint {
	var constraints []model.Constraint

	for _, result := range results {
		for _, constraint := range result.constraints {
			if !slices.ContainsFunc(constraints, equalConstraint(constraint)) {
				constraints = append(constraints, constraint)
			}
		}
	}

	return constraints
}

func equalConstraint(a model.Constraint) func(model.Constraint) bool {
	return func(b model.Constraint) bool {
		return a.Type == b.Type && a.Element == b.Element && slices.Equal(a.Values, b.Values)
	}
}

func consistent(results []probeResult, constraints []model.Constraint) bool {
	for _, result := range results {
		if !reportsBroken(result, constraints) {
			return false
		}
	}

	return true
}

func reportsBroken(result probeResult, constraints []model.Constraint) bool {
	for _, reported := range result.constraints {
		if !slices.ContainsFunc(constraints, equalConstraint(reported)) {
			return false
		}
	}

	for _, constraint := range constraints {
		broken := !satisfies(constraint, result.value)
		reported := slices.ContainsFunc(result.constraints, equalConstraint(constraint))

		if broken != reported {
			return false
		}
	}

	return true
}

func verify(p prober, typ schema.ValueType, exts []ValidatorExtractor, constraints []model.Constraint) bool {
	for _, constraint := range constraints {
		value, ok := validValue(constraint, typ)
		if !ok {
			return false
		}

		result, ok := probeOnce(p, value, exts)
		if !ok || !reportsBroken(result, constraints) {
			return false
		}
	}

	return true
}

func validValue(constraint model.Constraint, typ schema.ValueType) (any, bool) {
	if len(constraint.Values) == 0 {
		return nil, false
	}

	switch constraint.Type {
	case model.ConstraintTypeElements, model.ConstraintTypeRange, model.ConstraintTypeMin, model.ConstraintTypeMax:
		return parseValue(constraint.Values[0], typ)
	case model.ConstraintTypeStringLengthRange:
		length, err := strconv.Atoi(constraint.Values[0])
		if err != nil || length < 0 || length > maxProbeLength {
			return nil, false
		}

		return strings.Repeat("x", length), true
	case model.ConstraintTypeNotEmpty:
		switch typ {
		case schema.TypeString:
			return "x", true
		case schema.TypeInt:
			return 1, true
		}
	}

	return nil, false
}

func satisfies(constraint model.Constraint, value any) bool {
	switch constraint.Type {
	case model.ConstraintTypeElements:
		formatted, ok := formatValue(value)

		return ok && slices.Contains(constraint.Values, formatted)
	case model.ConstraintTypeNotEmpty:
		formatted, ok := formatValue(value)

		return ok && len(constraint.Values) == 1 && formatted != constraint.Values[0]
	case model.ConstraintTypeStringLengthRange:
		v, ok := value.(string)
		bounds, valid := intValues(constraint.Values, 2)

		return ok && valid && len(v) >= bounds[0] && len(v) <= bounds[1]
	case model.ConstraintTypeRange:
		v, ok := value.(int)
		bounds, valid := intValues(constraint.Values, 2)

		return ok && valid && v >= bounds[0] && v <= bounds[1]
	case model.ConstraintTypeMin:
		v, ok := value.(int)
		bounds, valid := intValues(constraint.Values, 1)

		return ok && valid && v >= bounds[0]
	case model.ConstraintTypeMax:
		v, ok := value.(int)
		bounds, valid := intValues(constraint.Values, 1)

		return ok && valid && v <= bounds[0]
	default:
		return false
	}
}

func pruneNotEmpty(constraints []model.Constraint, typ schema.ValueType) []model.Constraint {
	result := make([]model.Constraint, 0, len(constraints))

	for _, constraint := range constraints {
		if !impliedNotEmpty(constraint, constraints, typ) {
			result = append(result, constraint)
		}
	}

	return result
}

func impliedNotEmpty(constraint model.Constraint, constraints []model.Constraint, typ schema.ValueType) bool {
	if constraint.Type != model.ConstraintTypeNotEmpty || len(constraint.Values) != 1 {
		return false
	}

	zero, ok := parseValue(constraint.Values[0], typ)
	if !ok {
		return false
	}

	for _, other := range constraints {
		if other.Type != model.ConstraintTypeNotEmpty && !satisfies(other, zero) {
			return true
		}
	}

	return false
}

func parseValue(value string, typ schema.ValueType) (any, bool) {
	switch typ {
	case schema.TypeString:
		return value, true
	case schema.TypeInt:
		v, err := strconv.Atoi(value)

		return v, err == nil
	default:
		return nil, false
	}
}

func intValues(values []string, count int) ([]int, bool) {
	if len(values) != count {
		return nil, false
	}

	result := make([]int, count)
	for i, value := range values {
		v, err := strconv.Atoi(value)
		if err != nil {
			return nil, false
		}

		result[i] = v
	}

	return result, true
}
