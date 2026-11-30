package model

// Constraint - SDKv2 constraints parsed from the error messages ValidateFuncs and ValidateDiagFuncs
type Constraint struct {
	Values  []string
	Type    ConstraintType
	Element bool
}

type ConstraintType int

const (
	ConstraintTypeElements ConstraintType = iota
	ConstraintTypeRange
	ConstraintTypeMin
	ConstraintTypeMax
	ConstraintTypeStringLengthRange
	ConstraintTypeNotEmpty
)

func (t ConstraintType) String() string {
	switch t {
	case ConstraintTypeElements:
		return "elements"
	case ConstraintTypeRange:
		return "range"
	case ConstraintTypeMin:
		return "min"
	case ConstraintTypeMax:
		return "max"
	case ConstraintTypeStringLengthRange:
		return "string-length-range"
	case ConstraintTypeNotEmpty:
		return "not-empty"
	default:
		return ""
	}
}
