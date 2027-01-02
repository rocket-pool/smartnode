package rocketpool

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v2"
)

type overrideFile struct {
	Services map[string]interface{} `yaml:"services"`
}

// Each shipped override file must target a service its template still defines,
// and its commented examples must stay valid YAML once uncommented.
func TestOverrideFilesMatchTemplates(t *testing.T) {
	overrideDir := filepath.Join("assets", "install", "override")
	templateDir := filepath.Join("assets", "install", "templates")
	// Only YAML lines (lowercase keys, list items, nested values) are uncommented; prose stays.
	uncomment := regexp.MustCompile(`(?m)^( *)# ((?:[a-z0-9_-]+:|- |  ).*)$`)

	count := 0
	err := filepath.Walk(overrideDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Ext(path) != ".yml" {
			return err
		}
		rel, _ := filepath.Rel(overrideDir, path)
		if rel == "compose.yml" {
			return nil
		}
		count++
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tmplPath := filepath.Join(templateDir, strings.TrimSuffix(rel, ".yml")+".tmpl")
		tmplBytes, err := os.ReadFile(tmplPath)
		if err != nil {
			t.Errorf("%s: no matching template %s, so it is never loaded", rel, tmplPath)
			return nil
		}
		tmpl := strings.ReplaceAll(string(tmplBytes), "\r\n", "\n")
		wantRef := "`override/" + filepath.ToSlash(rel) + "`"
		if !strings.Contains(tmpl, wantRef) {
			t.Errorf("%s: header does not point users to %s", tmplPath, wantRef)
		}

		var parsed overrideFile
		if err := yaml.Unmarshal(src, &parsed); err != nil {
			t.Errorf("%s: %v", rel, err)
			return nil
		}
		if len(parsed.Services) == 0 {
			t.Errorf("%s: defines no services", rel)
		}
		for name := range parsed.Services {
			if !strings.Contains(tmpl, "\n  "+name+":\n") {
				t.Errorf("%s: service %q is not defined in %s", rel, name, tmplPath)
			}
		}

		// Uncomment every example below the marker line, as a user would.
		text := strings.ReplaceAll(string(src), "\r\n", "\n")
		marker := strings.Index(text, "x-rp-comment")
		if marker < 0 {
			t.Errorf("%s: missing x-rp-comment marker", rel)
			return nil
		}
		examples := text[:marker] + uncomment.ReplaceAllString(text[marker:], "$1$2")
		var uncommented overrideFile
		if err := yaml.Unmarshal([]byte(examples), &uncommented); err != nil {
			t.Errorf("%s: examples are not valid YAML once uncommented: %v\n%s", rel, err, examples)
			return nil
		}
		for name := range parsed.Services {
			if service, ok := uncommented.Services[name].(map[interface{}]interface{}); !ok || len(service) < 2 {
				t.Errorf("%s: no commented examples for service %q", rel, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no override files found")
	}
}
