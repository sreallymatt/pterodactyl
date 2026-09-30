package extract

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

// TODO: constraint resolution (e.g. ValidateFunc.StringInSlice -> PossibleValues)

func Provider(ctx context.Context, cfg *config.Config, sdkv2 *schema.Provider, framework provider.Provider) (*model.Provider, error) {
	// TODO: config err type
	missingProviderError := "`provider.type` was defined as `%s` but no provider of this type was provided"

	switch t := cfg.Provider.Type; t {
	case config.ProviderTypeSDKv2:
		if sdkv2 == nil {
			return nil, fmt.Errorf(missingProviderError, t)
		}

		return newSDKv2Extractor(cfg.Provider.Name, sdkv2).extract()
	case config.ProviderTypeFramework:
		if framework == nil {
			return nil, fmt.Errorf(missingProviderError, t)
		}

		return newFrameworkExtractor(ctx, cfg.Provider.Name, framework).extract()
	case config.ProviderTypeMux:
		if sdkv2 == nil {
			return nil, fmt.Errorf("`provider.type` was defined as `%s` but the SDKv2 provider was missing", t) // TODO: config err
		}

		if framework == nil {
			return nil, fmt.Errorf("`provider.type` was defined as `%s` but the Framework provider was missing", t) // TODO: config err
		}

		sdk, err := newSDKv2Extractor(cfg.Provider.Name, sdkv2).extract()
		if err != nil {
			return nil, err
		}

		fw, err := newFrameworkExtractor(ctx, cfg.Provider.Name, framework).extract()
		if err != nil {
			return nil, err
		}

		sdk.Merge(fw)
		return sdk, nil
	default:
		return nil, fmt.Errorf("unsupported provider type: `%s`", t)
	}
}
