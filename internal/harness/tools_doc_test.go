package harness

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	toolSection  = regexp.MustCompile("(?m)^## `([^`]+)`$")
	toolArgument = regexp.MustCompile("(?m)^\\| `([^`]+)` \\|")
)

// documentedTools returns the arguments listed in each tool section of the page.
func documentedTools(page string) map[string][]string {
	tools := make(map[string][]string)
	sections := toolSection.FindAllStringSubmatchIndex(page, -1)
	for i, section := range sections {
		end := len(page)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		arguments := []string{}
		for _, match := range toolArgument.FindAllStringSubmatch(page[section[1]:end], -1) {
			arguments = append(arguments, match[1])
		}
		tools[page[section[2]:section[3]]] = arguments
	}
	return tools
}

func TestToolsPageMatchesDefinitions(t *testing.T) {
	contents, err := os.ReadFile(filepath.Join("..", "..", "docs", "tools.md"))
	if err != nil {
		t.Fatal(err)
	}
	documented := documentedTools(strings.ReplaceAll(string(contents), "\r\n", "\n"))

	for _, definition := range ToolDefinitions() {
		name := definition.Function.Name
		arguments, ok := documented[name]
		if !ok {
			t.Errorf("docs/tools.md has no section for %s", name)
			continue
		}
		delete(documented, name)
		required := slices.Clone(definition.Function.Parameters["required"].([]string))
		slices.Sort(required)
		slices.Sort(arguments)
		if !slices.Equal(arguments, required) {
			t.Errorf("docs/tools.md lists the arguments %q for %s, but the definition requires %q", arguments, name, required)
		}
	}
	for name := range documented {
		t.Errorf("docs/tools.md describes %s, which ToolDefinitions does not define", name)
	}
}
