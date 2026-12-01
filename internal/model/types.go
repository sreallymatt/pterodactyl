package model

import (
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/stringutils"
)

const (
	TypeBoolean string = "boolean"
	TypeFloat   string = "float"
	TypeInteger string = "integer"
	TypeNumber  string = "number"
	TypeString  string = "string"

	TypeBlock  string = "block"
	TypeList   string = "list"
	TypeMap    string = "map"
	TypeObject string = "object"
	TypeSet    string = "set"

	TypeDynamic string = "dynamic"
)

func TypeName(value string) string {
	words := strings.Fields(value)
	for i, word := range words {
		if strings.EqualFold(word, "of") {
			words[i] = "of"
			continue
		}
		words[i] = stringutils.ToTitle(word)
	}

	return strings.Join(words, " ")
}
