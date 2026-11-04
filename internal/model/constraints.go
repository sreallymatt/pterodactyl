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
