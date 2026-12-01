package stringutils

import (
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func ToTitle(s string) string {
	return cases.Title(language.English).String(s)
}
