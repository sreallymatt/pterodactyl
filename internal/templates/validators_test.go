package templates

import (
	"strings"
	"testing"

	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

func TestValidatorConstraintsInTemplates(t *testing.T) {
	entity := &model.Entity{
		Name: "example_widget", Kind: model.EntityKindResource,
		Attributes: &model.Attributes{Items: []*model.Attribute{
			{Name: "mode", Description: "Choose a mode.\n\nMore details.", Required: true, PossibleValues: []model.Constraint{{Type: model.ConstraintTypeElements, Values: []string{"standard", "pre`mium", "", "one\ntwo"}}}},
			{Name: "port", Description: "A port.", Optional: true, PossibleValues: []model.Constraint{{Type: model.ConstraintTypeRange, Values: []string{"1", "10"}, Element: true}}},
		}},
	}
	for _, format := range []string{config.FormatReference, config.FormatTFPluginDocsEnhanced} {
		t.Run(format, func(t *testing.T) {
			engine, err := New(config.TemplatesConfig{Format: format})
			if err != nil {
				t.Fatal(err)
			}
			output, err := engine.Render(TemplatePage, NewPage("example", config.RegistryFormatDocs, entity))
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Possible values include `standard`, ``pre`mium``, `\"\"`, `\"one\\ntwo\"`.", "For each element: Value must be between `1` and `10` inclusive."} {
				if !strings.Contains(output, want) {
					t.Errorf("missing %q in:\n%s", want, output)
				}
			}
		})
	}
}
