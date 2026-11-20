package model

// SDKv2 constraints inferred from ValidateFuncs matching specific SDKv2 built-ins
type Constraint struct {
	Type    ConstraintType
	Values  []string
	Element bool
}

type ConstraintType int

const (
	ConstraintTypeElements ConstraintType = iota
	ConstraintTypeRange
	ConstraintTypeMin
	ConstraintTypeMax
	ConstraintTypeStringLengthRange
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
	default:
		return ""
	}
}
