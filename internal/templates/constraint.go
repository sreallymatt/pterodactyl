package templates

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

type Constraint struct {
	Entry   *Entry
	Type    string
	Values  []string
	Element bool
}

func (e *Entry) Constraints() []*Constraint {
	constraints := make([]*Constraint, 0, len(e.Schema.PossibleValues))
	for _, constraint := range e.Schema.PossibleValues {
		if !validConstraint(constraint) {
			continue
		}

		values := make([]string, len(constraint.Values))
		for i, value := range constraint.Values {
			if value == "" || strings.IndexFunc(value, unicode.IsControl) >= 0 {
				value = strconv.Quote(value)
			}

			values[i] = value
		}

		constraints = append(constraints, &Constraint{
			Entry:   e,
			Type:    constraint.Type.String(),
			Values:  values,
			Element: constraint.Element,
		})
	}

	return constraints
}

func validConstraint(constraint model.Constraint) bool {
	switch constraint.Type {
	case model.ConstraintTypeElements:
		return len(constraint.Values) > 0
	case model.ConstraintTypeRange, model.ConstraintTypeStringLengthRange:
		return len(constraint.Values) == 2
	case model.ConstraintTypeMin, model.ConstraintTypeMax, model.ConstraintTypeNotEmpty:
		return len(constraint.Values) == 1
	default:
		return false
	}
}
