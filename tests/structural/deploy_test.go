package structural

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Before a deploy script reaches for the tablet it asks what is published, so no tablet gets a later
// version than that.
func TestADeployAsksWhatIsPublishedFirst(t *testing.T) {
	t.Parallel()
	asks, reaches := regexp.MustCompile(`(?m)^go -C .* run \./cmd/maydeploy `), regexp.MustCompile(`(?m)^\s*(ssh|scp) `)
	for _, name := range []string{"deploy-app.ps1", "deploy-app.sh"} {
		script, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		ask, reach := asks.FindIndex(script), reaches.FindIndex(script)
		if ask == nil || reach == nil || ask[0] > reach[0] {
			t.Errorf("%s: asks at %v, reaches the tablet at %v", name, ask, reach)
		}
	}
}
