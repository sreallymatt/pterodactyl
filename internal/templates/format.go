package templates

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

// possibleValues formats fully understood SDKv2 constraints.
func possibleValues(constraints []model.Constraint) []string {
	var result []string
	for _, constraint := range constraints {
		values := constraint.Values
		start := len(result)

		switch constraint.Type {
		case model.ConstraintTypeElements:
			l := len(values)
			if l == 0 {
				continue
			}

			formatted := make([]string, len(values))
			for i, value := range values {
				if value == "" || strings.IndexFunc(value, unicode.IsControl) >= 0 {
					value = strconv.Quote(value)
				}
				formatted[i] = code(value)
			}

			switch len(formatted) {
			case 1:
				result = append(result, "The only possible value is ", formatted[0])
			default:
				result = append(result, "Possible values include "+conjunctionWithOxfordComma("and", formatted...)+".")
			}
		case model.ConstraintTypeRange:
			if len(values) == 2 {
				result = append(result, "Value must be between "+code(values[0])+" and "+code(values[1])+" inclusive.")
			}
		case model.ConstraintTypeMin:
			if len(values) == 1 {
				result = append(result, "Value must be at least "+code(values[0])+".")
			}
		case model.ConstraintTypeMax:
			if len(values) == 1 {
				result = append(result, "Value must be at most "+code(values[0])+".")
			}
		case model.ConstraintTypeStringLengthRange:
			if len(values) == 2 {
				result = append(result, "String length must be between "+code(values[0])+" and "+code(values[1])+" characters inclusive.")
			}
		}

		if constraint.Element && len(result) > start {
			result[start] = "For each element: " + result[start]
		}
	}
	return result
}

// joins elements into a comma-separated string with an oxford comma and a specified conjunction where applicable.
func conjunctionWithOxfordComma(conjunction string, elements ...string) string {
	result := ""
	switch l := len(elements); l {
	case 0:
		return result
	case 1:
		return elements[0]
	case 2:
		return strings.Join(elements, " "+conjunction+" ")
	default:
		result = strings.Join(elements[:l-1], ", ")
		result += ", " + conjunction + " " + elements[l-1]
	}
	return result
}

// Remove constraint prefixes if present
func constraintText(value string) string {
	value = strings.TrimSpace(value)

	for _, prefix := range []string{"Validation:", "Plan modifier:", "State normalisation:"} {
		if remainder, ok := strings.CutPrefix(value, prefix); ok {
			value = remainder

			break
		}
	}

	return strings.Join(strings.Fields(value), " ")
}

func lines(parts ...string) string {
	var nonempty []string
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			nonempty = append(nonempty, trimmed)
		}
	}

	return strings.Join(nonempty, "\n")
}

func tfpluginDocsType(value string) string {
	for _, collection := range []string{"List", "Set", "Map"} {
		prefix := collection + " of "
		if element, ok := strings.CutPrefix(value, prefix); ok {
			return prefix + tfpluginDocsType(strings.TrimSuffix(element, "s"))
		}
	}

	if value == "Integer" || value == "Float" {
		return "Number"
	}

	return value
}

// paragraphs joins non-empty components. Markdown including blank lines in descriptions and codeblocks is preserved.
func paragraphs(parts ...string) string {
	var nonempty []string
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			nonempty = append(nonempty, trimmed)
		}
	}

	return strings.Join(nonempty, "\n\n")
}

func singleLine(value string) bool {
	return !strings.ContainsAny(strings.TrimSpace(value), "\r\n")
}

func indent(spaces int, value string) string {
	prefix := strings.Repeat(" ", spaces)
	return prefix + strings.ReplaceAll(value, "\n", "\n"+prefix)
}

// continuation leaves the first line in place and indents subsequent Markdown lines to keep multi-line descriptions attached to their list item.
func continuation(spaces int, value string) string {
	return strings.ReplaceAll(value, "\n", "\n"+strings.Repeat(" ", spaces))
}

// appendSuffix keeps short descriptions inline and gives multiline Markdown a separate paragraph before generated suffixes.
func appendSuffix(description, suffix string) string {
	description = strings.TrimSpace(description)
	suffix = strings.TrimSpace(suffix)

	if suffix == "" {
		return description
	}

	if description == "" {
		return suffix
	}

	separator := " "
	if strings.ContainsAny(description, "\r\n") {
		separator = "\n\n"
	}

	return description + separator + suffix
}

// code wraps a provided value in backticks, if the value already contains backticks, it adds one and wraps the value appropriately
func code(value string) string {
	delimiter := "`"
	for strings.Contains(value, delimiter) {
		delimiter += "`"
	}

	if strings.HasPrefix(value, "`") || strings.HasSuffix(value, "`") {
		value = " " + value + " "
	}

	return delimiter + value + delimiter
}
