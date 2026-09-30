package model

import "time"

const (
	TimeoutCreate  = "create"
	TimeoutRead    = "read"
	TimeoutUpdate  = "update"
	TimeoutDelete  = "delete"
	TimeoutDefault = "default"
)

type Timeout struct {
	// Nil means supported, but no default could be extracted from the schema.
	Default   *time.Duration
	Operation string
}
