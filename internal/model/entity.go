package model

// TODO: better name?
// Entity represents a Terraform Provider element (child?), e.g. `resource`/`datasource`/`list resource`/`action`/etc but also the top-level `provider` as a whole

type Entity struct {
	Attributes        *Attributes
	Import            *Import
	Kind              EntityKind
	Name              string
	Description       string
	Subcategory       string
	TimeoutsAttribute string
	Timeouts          []Timeout
}
