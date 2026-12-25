package dialect

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var reFigureName = regexp.MustCompile("`([a-z0-9]+(?:-[a-z0-9]+)*)`")

// TestContractNamesEveryFigure checks that the shortcode rule of
// docs/contracts.md C11 lists each figure name the lint accepts, and no
// other: a page author reads the names there.
func TestContractNamesEveryFigure(t *testing.T) {
	want := Figures()
	b, err := os.ReadFile("../../docs/contracts.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(b), "\n## C11. ")
	if !ok {
		t.Fatal("docs/contracts.md has no section C11")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	_, rule, ok := strings.Cut(section, "\n- Shortcodes, ")
	if !ok {
		t.Fatal("C11 has no shortcode rule")
	}
	rule, _, _ = strings.Cut(rule, "\n- ")
	found := reFigureName.FindAllStringSubmatch(rule, -1)
	got := make([]string, 0, len(found))
	for _, m := range found {
		got = append(got, m[1])
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("C11's shortcode rule names the figures\n%q, want\n%q", got, want)
	}
}
