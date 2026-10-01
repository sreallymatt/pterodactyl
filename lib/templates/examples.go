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

func (p *Page) LoadExamples(directory string) error {
	if directory == "" {
		directory = DefaultExamplesDirectory
	}

	prefix := string(p.Entity.Kind)

	suffix := ".tf"
	if p.Entity.Kind == model.EntityKindListResource {
		suffix = ".tfquery.hcl"
	}

	if p.Entity.Kind != model.EntityKindProvider {
		directory = filepath.Join(directory, strings.TrimPrefix(p.Entity.Name, p.Provider+"_"))
	}

	files, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("reading examples directory %q: %w", directory, err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		matched, _ := filepath.Match(prefix+"*"+suffix, name)

		target := &p.Examples
		language := "terraform"

		if p.Entity.Kind == model.EntityKindResource && strings.HasPrefix(name, "import") {
			switch filepath.Ext(name) {
			case ".sh":
				matched, target, language = true, &p.ImportExamples, "shell"
			case ".tf":
				matched, target = true, &p.ImportExamples
			}
		}

		invocation := p.Entity.Kind == model.EntityKindAction && name == "invoke.sh"
		if invocation {
			matched, language = true, "shell"
		}

		if !matched {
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

		if invocation {
			p.Invocation = &example
		} else {
			*target = append(*target, example)
		}
	}

	return nil
}
