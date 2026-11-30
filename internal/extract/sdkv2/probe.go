package sdkv2

import (
	"math"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type prober func(value any) [][]string

const maxProbeLength = 65537

var (
	probeInts = []any{
		0,
		math.MinInt,
		math.MaxInt,
	}

	probeStrings = []any{
		"",
		probeKey,
	}

	probeLengths = []any{
		strings.Repeat("x", 257),
		strings.Repeat("x", 4097),
		strings.Repeat("x", 65537),
	}
)

func probeValues(typ schema.ValueType) []any {
	switch typ {
	case schema.TypeInt:
		return probeInts
	case schema.TypeString:
		return probeStrings
	default:
		return nil
	}
}

func newProber(fn schema.SchemaValidateFunc, diagFn schema.SchemaValidateDiagFunc) prober { //nolint:staticcheck // most providers still use this deprecated func, so need to extract constraints from it
	switch {
	case fn != nil:
		return validateFuncProber(fn)
	case diagFn != nil:
		return validateDiagFuncProber(diagFn)
	default:
		return nil
	}
}

func validateFuncProber(fn schema.SchemaValidateFunc) prober { //nolint:staticcheck // most providers still use this deprecated func, so need to extract constraints from it
	return func(value any) [][]string {
		_, errs := fn(value, probeKey)

		messages := make([][]string, 0, len(errs))
		for _, err := range errs {
			if err == nil {
				messages = append(messages, nil)
				continue
			}

			messages = append(messages, []string{err.Error()})
		}

		return messages
	}
}

func validateDiagFuncProber(fn schema.SchemaValidateDiagFunc) prober {
	path := cty.GetAttrPath(probeKey)

	return func(value any) [][]string {
		diags := fn(value, path)

		messages := make([][]string, 0, len(diags))
		for _, d := range diags {
			if d.Severity != diag.Error {
				continue
			}

			messages = append(messages, diagnosticMessages(d))
		}

		return messages
	}
}

func diagnosticMessages(d diag.Diagnostic) []string {
	switch {
	case d.Summary != "" && d.Detail != "":
		return []string{
			d.Summary,
			d.Detail,
			d.Summary + ": " + d.Detail,
		}
	case d.Summary != "":
		return []string{d.Summary}
	case d.Detail != "":
		return []string{d.Detail}
	default:
		return nil
	}
}
