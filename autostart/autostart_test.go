// Package autostart tests start.sh, which starts xovi on the tablet after a
// restart, against stand-ins for systemctl and xovi's own scripts.
package autostart

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// systemctl answers from files in the folder $FAKE names; a file "crash"
// makes the interface count a restart once xovi has started.
const systemctl = `#!/bin/bash
echo "systemctl $*" >> "$FAKE/calls"
case "$*" in
*MainPID*) echo 7 ;;
*NRestarts*) if [ -f "$FAKE/crash" ] && [ -f "$FAKE/started" ]; then echo 1; else echo 0; fi ;;
*ActiveState*) echo active ;;
esac
`

const (
	version = "9.9.9"
	pid     = "7"
	tries   = "3"
)

// bash finds the shell: on Windows the one Git brings, since the first on the
// path there may be another system's.
func bash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return "bash"
	}
	out, err := exec.Command("git", "--exec-path").Output()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(strings.TrimSpace(string(out)), "..", "..", "..", "usr", "bin", "bash.exe")
}

// tablet is a folder standing in for one; run starts the script in it.
type tablet struct {
	t   *testing.T
	dir string
}

func newTablet(t *testing.T) tablet {
	t.Helper()
	b := tablet{t: t, dir: t.TempDir()}
	b.put("bin/systemctl", systemctl)
	b.put("start", "#!/bin/bash\ntouch \"$FAKE/started\"\necho start >> \"$FAKE/calls\"\n")
	b.put("stock", "#!/bin/bash\necho stock >> \"$FAKE/calls\"\n")
	b.put("version", version+"\n")
	b.put("release", "NAME=\"Sample\"\nIMG_VERSION=\""+version+"\"\n")
	b.put(pid+"/maps", "/usr/bin/xochitl\n")
	b.put(pid+"/stat", "7 (xochitl) S 1 1 1 0 -1 0 0 0 0 0 50 20 0 0\n")
	return b
}

func (b tablet) put(name, body string) {
	b.t.Helper()
	path := filepath.Join(b.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		b.t.Fatal(err)
	}
}

func (b tablet) read(name string) string {
	body, _ := os.ReadFile(filepath.Join(b.dir, name))
	return strings.TrimSpace(string(body))
}

// run answers what the script said and which of xovi's scripts it ran.
func (b tablet) run() (said, ran string) {
	b.t.Helper()
	at := filepath.ToSlash(b.dir)
	cmd := exec.Command(bash(b.t), "-c", `export PATH="$(cd "$FAKE" && pwd)/bin:/usr/bin:/bin:$PATH"; . ./start.sh`)
	cmd.Env = append(os.Environ(), "FAKE="+at, "XOVI="+at, "STATE="+at, "PROC="+at, "RELEASE="+at+"/release", "POLL=0", "TICK=0", "WATCH=3", "HELD=2")
	out, _ := cmd.CombinedOutput()
	var scripts []string
	for _, line := range strings.Fields(b.read("calls")) {
		if line == "start" || line == "stock" {
			scripts = append(scripts, line)
		}
	}
	return string(out), strings.Join(scripts, " ")
}

func TestXoviIsStartedAfterARestart(t *testing.T) {
	t.Parallel()
	b := newTablet(t)
	if said, ran := b.run(); ran != "start" || !strings.Contains(said, "xovi started") {
		t.Fatalf("ran %q, said %q", ran, said)
	}
	if left := b.read("unfinished"); left != "" {
		t.Errorf("a finished start is still counted: %q", left)
	}
}

func TestACrashPutsTheStockInterfaceBack(t *testing.T) {
	t.Parallel()
	b := newTablet(t)
	b.put("crash", "")
	if said, ran := b.run(); ran != "start stock" || !strings.Contains(said, "crashed") {
		t.Fatalf("ran %q, said %q", ran, said)
	}
	if left := b.read("unfinished"); left != "" {
		t.Errorf("the next restart would count this one: %q", left)
	}
}

func TestNothingIsStartedWhenItShouldNotBe(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ file, body, says string }{
		"already running":      {pid + "/maps", "", "already running"},
		"other software":       {"release", "IMG_VERSION=\"10.0\"\n", "10.0"},
		"starts never finish":  {"unfinished", tries, "leaving this one stock"},
		"no version was noted": {"version", "", "install the autostart again"},
	} {
		b := newTablet(t)
		if c.file == pid+"/maps" {
			c.body = filepath.ToSlash(b.dir) + "/xovi.so\n"
		}
		b.put(c.file, c.body)
		if said, ran := b.run(); ran != "" || !strings.Contains(said, c.says) {
			t.Errorf("%s: ran %q, said %q", name, ran, said)
		}
	}
}

// The restart after the one left stock tries again, so the tablet is never
// left without AppLoad for good.
func TestItTriesAgainAfterARestartLeftStock(t *testing.T) {
	t.Parallel()
	b := newTablet(t)
	b.put("unfinished", tries)
	b.run()
	if said, ran := b.run(); ran != "start" {
		t.Fatalf("ran %q, said %q", ran, said)
	}
}

// A start cut short, as by the tablet going down, is counted.
func TestAStartCutShortIsCounted(t *testing.T) {
	t.Parallel()
	b := newTablet(t)
	b.put("start", "#!/bin/bash\ncp \"$FAKE/unfinished\" \"$FAKE/seen\"\n")
	b.put("unfinished", "1")
	b.run()
	if seen := b.read("seen"); seen != "2" {
		t.Fatalf("counted %q while starting, want 2", seen)
	}
}
