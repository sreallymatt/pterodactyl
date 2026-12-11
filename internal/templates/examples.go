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
	Path         string
	Language     string
	Introduction string
	Content      string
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

	// co-located examples are searched in precdence order entity, then service.
	for _, colocated := range p.Colocated {
		found, err := p.loadExamples(filepath.Join(colocated, directory))
		if err != nil || found {
			return err
		}
	}

	if p.Entity.Kind != model.EntityKindProvider {
		directory = filepath.Join(directory, strings.TrimPrefix(p.Entity.Name, p.Provider+"_"))
	}

	_, err := p.loadExamples(directory)

	return err
}

func (p *Page) loadExamples(directory string) (bool, error) {
	prefix := string(p.Entity.Kind)

	suffix := ".tf"
	if p.Entity.Kind == model.EntityKindListResource {
		suffix = ".tfquery.hcl"
	}

	files, err := os.ReadDir(directory)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("reading examples directory `%s`: %w", directory, err)
	}

	found := false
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
			return false, fmt.Errorf("reading example `%s`: %w", path, err)
		}

		// Parse introductions from example files, expects `#>` to be the first characters in a file.
		// Each subsequent line starting with `#>` is considered part of the intro.
		var introduction strings.Builder
		content := strings.TrimSpace(string(contents))
		for {
			line, ok := strings.CutPrefix(content, "#>")
			if !ok {
				break
			}

			line, content, _ = strings.Cut(line, "\n")
			introduction.WriteString(strings.TrimSpace(line) + "\n")
		}

		if content == "" {
			return false, fmt.Errorf("no file content in `%s`", path)
		}

		example := Example{
			Path:         path,
			Language:     language,
			Introduction: introduction.String(),
			Content:      content,
		}

		if invocation {
			p.Invocation = &example
		} else {
			*target = append(*target, example)
		}

		found = true
	}

	return found, nil
}
