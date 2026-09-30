package model

import "fmt"

// Default represents a schema defined default
// if static, a string representation of the value is returned
// TODO: handle dynamic for DefaultFunc SDKv2 implementations
type Default struct {
	Value   string
	Dynamic bool
}

func NewDefault(value any) *Default {
	return newDefault(value, false)
}

func newDefault(value any, dynamic bool) *Default {
	return &Default{
		Value:   fmt.Sprintf("%v", value),
		Dynamic: dynamic,
	}
}
