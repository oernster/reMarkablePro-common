package archtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// app stands for any app's own module in the planted trees.
const app = "someapp/"

// plant writes one file into a tree that holds only a version.
func plant(t *testing.T, rel, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	for at, text := range map[string]string{filepath.Join(dir, "VERSION"): "1.2.3\n", p: content} {
		if at == p || rel != "VERSION" {
			if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

func TestEveryGuardBitesOnAPlantedViolation(t *testing.T) {
	t.Parallel()
	plants := []struct {
		guard, rel, content string
	}{
		{"boundaries", "internal/domain/x.go", "package domain\nimport _ \"" + app + "internal/application\"\n"},
		{"boundaries", "internal/application/x.go", "package application\nimport _ \"" + app + "internal/infrastructure/qtfb\"\n"},
		{"boundaries", "internal/ui/x.go", "package ui\nimport _ \"" + app + "internal/infrastructure/feeds\"\n"},
		{"boundaries", "internal/domain/x.go", "package domain\nimport _ \"os\"\n"},
		{"boundaries", "internal/domain/x.go", "package domain\nimport \"time\"\nvar t = time.Now()\n"},
		{"boundaries", "internal/domain/x.go", "package domain\nimport \"time\"\nvar clock = time.Now\n"},
		{"boundaries", "internal/domain/x.go", "package domain\nimport _ \"" + Common + "application/story\"\n"},
		{"boundaries", "internal/ui/x.go", "package ui\nimport _ \"" + Common + "infrastructure/qtfb\"\n"},
		{"boundaries", "domain/news/x.go", "package news\nimport _ \"" + Common + "application/logging\"\n"},
		{"boundaries", "infrastructure/feeds/x.go", "package feeds\nimport _ \"" + Common + "testkit\"\n"},
		{"colour home", "internal/ui/paint/x.go", "package paint\nimport \"image/color\"\nvar c = color.RGBA{1, 2, 3, 4}\n"},
		{"no user data", "README.md", "Lives at AB1 " + "2XY.\n"},
		{"no user data", "x.svg", "<image href='data:image/png;base64,AAAA'/><text>AB1 " + "2XY</text>"},
		{"no user data", "cmd/x.go", "package main\n// mail someone@" + "mailhost.net\n"},
		{"line counts", "cmd/x.go", "package main\n" + strings.Repeat("\n", MaxLines)},
		{"line counts", "cmd/x.go", "package main\n" + strings.Repeat("\n", MaxLines-DangerBand/2)},
		{"versioned", "VERSION", ""},
		{"versioned", "VERSION", "next\n"},
	}
	guards := Guards(app)
	for _, p := range plants {
		if got := guards[p.guard](plant(t, p.rel, p.content)); len(got) == 0 {
			t.Errorf("%s did not catch %s:\n%s", p.guard, p.rel, p.content)
		}
	}
}

func TestTheGuardsAllowWhatTheRulePermits(t *testing.T) {
	t.Parallel()
	fine := []struct {
		rel, content string
	}{
		{"internal/domain/x.go", "package domain\nimport _ \"" + Common + "domain/news\"\n"},
		{"internal/application/x.go", "package application\nimport _ \"" + Common + "application/story\"\n"},
		{"internal/ui/x.go", "package ui\nimport _ \"" + Common + "domain/surface\"\n"},
		{"cmd/x.go", "package main\nimport _ \"" + Common + "infrastructure/qtfb\"\n"},
		{"infrastructure/feeds/x_test.go", "package feeds\nimport _ \"" + Common + "testkit\"\n"},
		{"ui/theme/x.go", "package theme\nimport \"image/color\"\nvar c = color.RGBA{1, 2, 3, 4}\n"},
		{"x.svg", "<image href='data:image/png;base64,aaaa/AB1" + "2XY+aa=='/>"},
		{"README.md", "Mail someone@" + "example.com, Sample Town.\n"},
	}
	guards := Guards(app)
	for _, f := range fine {
		dir := plant(t, f.rel, f.content)
		for name, guard := range guards {
			if got := guard(dir); len(got) != 0 {
				t.Errorf("%s refused %s: %v", name, f.rel, got)
			}
		}
	}
}

func TestWhatOpensAConnectionIsFound(t *testing.T) {
	t.Parallel()
	got := connects("fmt\nnet\nnet/http\nnet/url\nnet/netip\nsomeapp/network\ninternal/nettrace\n")
	if len(got) != 2 || got[0] != "net" || got[1] != "net/http" {
		t.Errorf("found %q", got)
	}
}
