package discover

import "github.com/sreallymatt/pterodactyl/internal/config"

const (
	frameworkServerPackage   = "github.com/hashicorp/terraform-plugin-framework/providerserver"
	frameworkProviderPackage = "github.com/hashicorp/terraform-plugin-framework/provider"
	sdkPluginPackage         = "github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
	sdkSchemaPackage         = "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Run attempts to discover constructors from SDK/Framework registrations reachable from main.
func Run(dir, providerType string) *config.IntegrationConfig {
	s := newSource(dir)
	if s == nil {
		return nil
	}

	main := s.function(s.module, "main")
	if main == nil {
		return nil
	}

	sdkExpressions, frameworkExpressions := s.registrations(main)

	result := &config.IntegrationConfig{}

	var sdkExpression expression
	var sdkAmbiguous, frameworkAmbiguous bool

	for _, e := range sdkExpressions {
		factory := s.factory(e, false, expression{})
		if factory == nil {
			continue
		}
		if result.SDKv2 != nil && !sameFactory(result.SDKv2, factory) {
			sdkAmbiguous = true
		}
		result.SDKv2, sdkExpression = factory, e
	}

	if sdkAmbiguous {
		result.SDKv2, sdkExpression = nil, expression{}
	}

	for _, e := range frameworkExpressions {
		factory := s.factory(e, true, sdkExpression)
		if factory == nil {
			continue
		}
		if result.Framework != nil && !sameFactory(result.Framework, factory) {
			frameworkAmbiguous = true
		}
		result.Framework = factory
	}

	if frameworkAmbiguous {
		result.Framework = nil
	}

	switch providerType {
	case config.ProviderTypeSDKv2:
		result.Framework = nil
	case config.ProviderTypeFramework:
		result.SDKv2 = nil
		if result.Framework != nil && len(result.Framework.Arguments) != 0 {
			result.Framework = nil // SDK dependency requires mux.
		}
	case config.ProviderTypeMux:
	default:
		return nil
	}

	if result.SDKv2 == nil && result.Framework == nil {
		return nil
	}

	return result
}
