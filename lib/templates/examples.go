package templates

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const DefaultExamplesDirectory = ".pterodactyl/examples"

type Example struct {
	Path     string
	Language string
	Content  string
}

func (e Example) Markdown() string {
	fence := "```"
	for strings.Contains(e.Content, fence) {
		fence += "`"
	}

	return fence + e.Language + "\n" + e.Content + "\n" + fence
}

func (p *Page) LoadExamples(root string) error {
	if root == "" {
		root = DefaultExamplesDirectory
	}

	var directory, prefix string
	suffix := ".tf"

	switch p.Entity.Kind {
	case model.EntityKindProvider:
		directory, prefix = "provider", "provider"
	case model.EntityKindResource:
		directory, prefix = "resources", "resource"
	case model.EntityKindDataSource:
		directory, prefix = "data-sources", "data-source"
	case model.EntityKindEphemeralResource:
		directory, prefix = "ephemeral-resources", "ephemeral-resource"
	case model.EntityKindListResource:
		directory, prefix, suffix = "list-resources", "list-resource", ".tfquery.hcl"
	case model.EntityKindFunction:
		directory, prefix = "functions", "function"
	case model.EntityKindAction:
		directory, prefix = "actions", "action"
	// case model.EntityKindStateStore: TODO: implement state-stores
	//	directory, prefix = "state-stores", "state-store"
	default:
		return nil
	}

	directory = filepath.Join(root, directory)
	if p.Entity.Kind != model.EntityKindProvider {
		directory = filepath.Join(directory, p.Entity.Name)
	}

	files, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("reading examples directory %q: %w", directory, err)
	}

	for _, file := range files {
		name := file.Name()
		matched, _ := filepath.Match(prefix+"*"+suffix, name)

		var target *Example
		language := "terraform"

		if p.Entity.Kind == model.EntityKindResource {
			switch name {
			case "import.sh":
				target, language = p.ImportCommand, "shell"
			case "import-by-string-id.tf":
				target = p.ImportIDConfig
			case "import-by-identity.tf":
				target = p.ImportIdentityConfig
			}
		}

		if p.Entity.Kind == model.EntityKindAction && name == "invoke.sh" {
			target, language = p.Invocation, "shell"
		}

		if !matched && target == nil {
			continue
		}

		path := filepath.Join(directory, name)
		contents, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return fmt.Errorf("reading example %q: %w", path, err)
		}

		content := strings.TrimSpace(string(contents))
		if content == "" {
			return fmt.Errorf("no file content in %q", path)
		}

		example := Example{
			Path:     path,
			Language: language,
			Content:  content,
		}

		if target != nil {
			*target = example
		} else {
			p.Examples = append(p.Examples, example)
		}
	}

	return nil
}
