package render

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Options struct {
	FrameworkProvider provider.Provider
	SDKv2Provider     *schema.Provider
	ConfigPath        string
	Mode              string
	Entities          []string
	Globs             []string
	Cache             bool
}
