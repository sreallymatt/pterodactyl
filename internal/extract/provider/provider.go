package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/extract/framework"
	"github.com/sreallymatt/pterodactyl/internal/extract/sdkv2"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

func Extract(ctx context.Context, cfg *config.Config, providerSDKv2 *schema.Provider, providerFramework provider.Provider) (*model.Provider, error) {
	// TODO: config err type
	missingProviderError := "`provider.type` was defined as `%s` but no provider of this type was provided"

	switch t := cfg.Provider.Type; t {
	case config.ProviderTypeSDKv2:
		if providerSDKv2 == nil {
			return nil, fmt.Errorf(missingProviderError, t)
		}

		return sdkv2.NewExtractor(cfg, providerSDKv2).Extract()
	case config.ProviderTypeFramework:
		if providerFramework == nil {
			return nil, fmt.Errorf(missingProviderError, t)
		}

		return framework.NewExtractor(ctx, cfg.Provider.Name, providerFramework).Extract()
	case config.ProviderTypeMux:
		if providerSDKv2 == nil {
			return nil, fmt.Errorf("`provider.type` was defined as `%s` but the SDKv2 provider was missing", t) // TODO: config err
		}

		if providerFramework == nil {
			return nil, fmt.Errorf("`provider.type` was defined as `%s` but the Framework provider was missing", t) // TODO: config err
		}

		sdk, err := sdkv2.NewExtractor(cfg, providerSDKv2).Extract()
		if err != nil {
			return nil, err
		}

		fw, err := framework.NewExtractor(ctx, cfg.Provider.Name, providerFramework).Extract()
		if err != nil {
			return nil, err
		}

		sdk.Merge(fw)
		return sdk, nil
	default:
		return nil, fmt.Errorf("unsupported provider type: `%s`", t)
	}
}
