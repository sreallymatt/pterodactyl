package templates

import "strings"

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
