// Package archtest holds the structural guards every reMarkable Paper Pro app
// and this module run over their own trees, so the architecture's invariants
// have one statement. Each guard is a function over a source tree; the
// package's tests run every guard on a tree with a planted violation, so a
// guard that cannot fail is caught once, here.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Common is this module's import path prefix; every app checks its imports
// of the shared code as well as of its own.
const Common = "remarkablepro-common/"

// Layer names, outermost last. A file's layer is the first of these in its
// path once a leading "internal/" is set aside.
const (
	domain         = "domain"
	application    = "application"
	infrastructure = "infrastructure"
	ui             = "ui"
	cmd            = "cmd"
)

var layers = []string{domain, application, infrastructure, ui, cmd}

// allowed says which layers each layer may import, in any of the checked
// modules (the dependency rule: ui and infrastructure point inwards, the
// domain points nowhere but at itself).
var allowed = map[string][]string{
	domain:         {domain},
	application:    {domain, application},
	infrastructure: {domain, application, infrastructure},
	ui:             {domain, application, ui},
	cmd:            {application, infrastructure, ui},
}

// layerOf names the layer of a slash path relative to a module root; empty
// for anything outside the layers, such as the test kit or this package.
func layerOf(rel string) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(rel, "internal/"), "/")
	for _, l := range layers {
		if first == l {
			return l
		}
	}
	return ""
}

// goFiles lists the Go files under dir, keyed by slash path relative to dir.
func goFiles(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	return out, err
}

// forbiddenInDomain keeps the domain pure: no I/O, no clock, no concurrency,
// no randomness.
var forbiddenInDomain = []string{"os", "io", "net", "net/http", "log", "math/rand", "sync", "path", "path/filepath", "syscall"}

var wallClock = regexp.MustCompile(`\btime\.(Now|Since|Until|Sleep|After|Tick)\b`)

// Boundaries returns a guard holding the dependency rule over imports of the
// given module prefixes, plus the domain's purity. An import of something in
// those modules outside the layers (the test kit) is allowed from a test file
// only.
func Boundaries(modules ...string) func(dir string) []string {
	return func(dir string) []string {
		files, err := goFiles(dir)
		if err != nil {
			return []string{err.Error()}
		}
		var bad []string
		fset := token.NewFileSet()
		for rel, src := range files {
			layer := layerOf(rel)
			if layer == "" {
				continue
			}
			f, err := parser.ParseFile(fset, rel, src, parser.ImportsOnly)
			if err != nil {
				bad = append(bad, rel+": "+err.Error())
				continue
			}
			for _, imp := range f.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				if target, ok := within(path, modules); ok && !permitted(layer, target, rel) {
					bad = append(bad, rel+" imports "+path)
				}
				if layer == domain && contains(forbiddenInDomain, path) {
					bad = append(bad, rel+" imports "+path+" into the domain")
				}
			}
			if layer == domain && wallClock.MatchString(src) {
				bad = append(bad, rel+" reads the wall clock")
			}
		}
		return bad
	}
}

// within reports the part of path after one of the module prefixes.
func within(path string, modules []string) (string, bool) {
	for _, m := range modules {
		if strings.HasPrefix(path, m) {
			return strings.TrimPrefix(path, m), true
		}
	}
	return "", false
}

func permitted(layer, target, rel string) bool {
	targetLayer := layerOf(target)
	if targetLayer == "" {
		return strings.HasSuffix(rel, "_test.go")
	}
	return contains(allowed[layer], targetLayer)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// colourLiteral is a colour written out; colours live only in a theme
// package, so each app keeps one palette.
var colourLiteral = regexp.MustCompile(`color\.(RGBA|NRGBA)\{`)

const themeDir = "ui/theme/"

// ColourHome refuses a colour defined outside a ui/theme package.
func ColourHome(dir string) []string {
	files, err := goFiles(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var bad []string
	for rel, src := range files {
		if strings.HasSuffix(rel, "_test.go") || strings.Contains(rel, themeDir) {
			continue
		}
		if colourLiteral.MatchString(src) {
			bad = append(bad, rel+" defines a colour outside "+themeDir)
		}
	}
	return bad
}

// userData catches someone's real data: a UK postcode or an email address in
// any source or document. Stand-ins say "Sample Town".
var userData = []*regexp.Regexp{
	regexp.MustCompile(`\b[A-Z]{1,2}[0-9][0-9A-Z]? ?[0-9][ABD-HJLNP-UW-Z]{2}\b`),
	regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[a-z]{2,}`),
}

// embedded is a picture within a file, as a drawing holds one: letters and
// figures that spell nothing but can look like a postcode.
var embedded = regexp.MustCompile(`data:image/[a-z+]+;base64,[A-Za-z0-9+/=]+`)

// standIn marks the reserved example domain (RFC 2606), which is never
// anyone's real address.
const standIn = "@example."

var checkedExtensions = []string{".go", ".md", ".json", ".ps1", ".svg"}

// NoUserData refuses a postcode or an email address in any checked file.
func NoUserData(dir string) []string {
	var bad []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "fonts" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !contains(checkedExtensions, filepath.Ext(p)) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		words := embedded.ReplaceAllString(string(b), "")
		for _, re := range userData {
			for _, m := range re.FindAllString(words, -1) {
				if strings.Contains(m, standIn) {
					continue
				}
				rel, _ := filepath.Rel(dir, p)
				bad = append(bad, filepath.ToSlash(rel)+" holds "+m)
			}
		}
		return nil
	})
	if err != nil {
		bad = append(bad, err.Error())
	}
	return bad
}

// The 400-line cap and its danger band: a file within a twentieth of the cap
// is refused too, so it is cut well down rather than shaved.
const (
	MaxLines   = 400
	DangerBand = MaxLines / 20
)

// LineCounts refuses a Go file over the cap or inside the danger band.
func LineCounts(dir string) []string {
	files, err := goFiles(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var bad []string
	for rel, src := range files {
		n := strings.Count(src, "\n")
		if n > MaxLines || n > MaxLines-DangerBand && n < MaxLines {
			bad = append(bad, rel+" has "+strconv.Itoa(n)+" lines")
		}
	}
	return bad
}

// released is the shape of a version, which is all a VERSION file holds.
var released = regexp.MustCompile(`^\d+\.\d+\.\d+\n$`)

// Versioned refuses a tree whose VERSION file is missing or holds no version.
func Versioned(dir string) []string {
	text, err := os.ReadFile(filepath.Join(dir, "VERSION"))
	if err != nil {
		return []string{err.Error()}
	}
	if !released.MatchString(strings.ReplaceAll(string(text), "\r\n", "\n")) {
		return []string{"VERSION holds " + strconv.Quote(string(text)) + ", not a version"}
	}
	return nil
}

// Guards are every guard for a tree whose own module is module.
func Guards(module string) map[string]func(string) []string {
	return map[string]func(string) []string{
		"boundaries":   Boundaries(module, Common),
		"colour home":  ColourHome,
		"no user data": NoUserData,
		"line counts":  LineCounts,
		"versioned":    Versioned,
	}
}

// Check runs every guard over the tree at dir and reports each problem.
func Check(t *testing.T, dir, module string) {
	t.Helper()
	for name, guard := range Guards(module) {
		for _, problem := range guard(dir) {
			t.Errorf("%s: %s", name, problem)
		}
	}
}

// Offline fails a test where a command, built for the tablet, holds any package that opens a connection. A
// command can reach no network without one.
func Offline(t *testing.T, dir, command string) {
	t.Helper()
	list := exec.Command("go", "list", "-deps", command)
	list.Dir = dir
	list.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	out, err := list.Output()
	if err != nil {
		t.Fatalf("what %s is built from: %v", command, err)
	}
	for _, p := range connects(string(out)) {
		t.Errorf("%s holds %s, which can open a connection", command, p)
	}
}

// connects are the packages of a list that can open a connection.
func connects(list string) (out []string) {
	for _, p := range strings.Fields(list) {
		if p == "net" || strings.HasPrefix(p, "net/") && p != "net/url" && p != "net/netip" {
			out = append(out, p)
		}
	}
	return out
}
