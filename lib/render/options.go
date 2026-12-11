package render

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Options struct {
	SDKv2Provider     *schema.Provider
	FrameworkProvider provider.Provider

	ConfigPath string
	Mode       string
	Cache      bool

	Entities []string
	Globs    []string
}
