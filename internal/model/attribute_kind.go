package model

// NodeKind distinguishes between regular attributes (including nested) and blocks
type NodeKind string

const (
	NodeKindAttribute NodeKind = "attribute"
	NodeKindBlock     NodeKind = "block"
)
