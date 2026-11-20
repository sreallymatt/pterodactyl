package model

// NodeKind distinguishes between regular attributes, blocks, and function parameters (variadic and regular)
type NodeKind string

const (
	NodeKindAttribute         NodeKind = "attribute"
	NodeKindBlock             NodeKind = "block"
	NodeKindParameter         NodeKind = "parameter"
	NodeKindVariadicParameter NodeKind = "variadic-parameter"
)
