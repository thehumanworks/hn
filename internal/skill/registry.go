package skill

import (
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
)

//go:embed *.md
var files embed.FS

// Meta describes an embedded agent skill module.
type Meta struct {
	Name     string `json:"name"`
	Summary  string `json:"summary"`
	Filename string `json:"filename"`
}

var descLine = regexp.MustCompile(`(?m)^description:\s*>-\s*\n\s*(.+)`)
var descInline = regexp.MustCompile(`(?m)^description:\s*["']?([^"'\n]+)`)
var nameField = regexp.MustCompile(`(?m)^name:\s*(\S+)`)

// List returns all embedded skills sorted by name.
func List() ([]Meta, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}

	var out []Meta
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := files.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		meta := parseMeta(e.Name(), data)
		out = append(out, meta)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Get returns the raw markdown for a skill by name (e.g. hn-show) or filename stem.
func Get(name string) ([]byte, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("skill name required")
	}
	if !strings.HasSuffix(name, ".md") {
		name += ".md"
	}

	data, err := files.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("skill %q not found (run 'hn skills list')", strings.TrimSuffix(name, ".md"))
	}
	return data, nil
}

func parseMeta(filename string, data []byte) Meta {
	text := string(data)
	name := strings.TrimSuffix(filename, ".md")
	if m := nameField.FindStringSubmatch(text); len(m) == 2 {
		name = m[1]
	}

	summary := firstDescriptionLine(text)
	if summary == "" {
		summary = firstHeadingLine(text)
	}

	return Meta{
		Name:     name,
		Summary:  summary,
		Filename: filename,
	}
}

func firstDescriptionLine(text string) string {
	if m := descLine.FindStringSubmatch(text); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	if m := descInline.FindStringSubmatch(text); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func firstHeadingLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return ""
}
