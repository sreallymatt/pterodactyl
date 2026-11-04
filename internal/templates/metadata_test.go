package templates

import (
	"testing"

	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

func TestEntryMetadata(t *testing.T) {
	cases := []struct {
		name       string
		appearance string
		attribute  model.Attribute
		reference  string
		pluginDocs string
	}{
		{"required sensitive", AppearanceInput, model.Attribute{Type: "String", Required: true, Sensitive: true}, "(Required, Sensitive) ", "(String, Sensitive)"},
		{"optional all flags", AppearanceInput, model.Attribute{Type: "String", Optional: true, Sensitive: true, WriteOnly: true, Deprecated: "deprecated"}, "(Optional, Sensitive, Write-only) ", "(String, Sensitive, Write-only, Deprecated)"},
		{"output sensitive write-only", AppearanceOutput, model.Attribute{Type: "String", Optional: true, Sensitive: true, WriteOnly: true}, "(Sensitive, Write-only) ", "(String, Sensitive, Write-only)"},
		{"output unmarked", AppearanceOutput, model.Attribute{Type: "String"}, "", "(String)"},
	}
	for _, format := range []string{config.FormatReference, config.FormatTFPluginDocs, config.FormatTFPluginDocsEnhanced} {
		t.Run(format, func(t *testing.T) {
			engine, err := New(config.TemplatesConfig{Format: format})
			if err != nil {
				t.Fatal(err)
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					entry := &Entry{Schema: &tc.attribute, Appearance: tc.appearance, Entity: &model.Entity{}}
					got, err := engine.Render("entry/metadata", entry)
					if err != nil {
						t.Fatal(err)
					}
					want := tc.pluginDocs
					if format == config.FormatReference {
						want = tc.reference
					}
					if got != want {
						t.Errorf("metadata = %q, want %q", got, want)
					}
				})
			}
		})
	}
}
