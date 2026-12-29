// Command maydeploy tells whether a build may go on a tablet, which never gets a later version than the
// published one. The deploy scripts ask it before they copy anything:
//
//	go run ./cmd/maydeploy <the app's folder name> <its built manifest>
//
// It fails, saying why, where the build is later or the published list cannot be read.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"remarkablepro-common/application/published"
	"remarkablepro-common/infrastructure/publishedlist"
)

const (
	wanted   = 3 // the program's own name, the app and its manifest
	patience = 30 * time.Second
)

func run(ctx context.Context, id, manifest string) error {
	raw, err := os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var built struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &built); err != nil {
		return fmt.Errorf("%s: %w", manifest, err)
	}
	list, err := publishedlist.Read(ctx, http.DefaultClient, publishedlist.Address)
	if err != nil {
		return fmt.Errorf("what is published cannot be told, so nothing was copied: %w", err)
	}
	return published.Allow(list, id, built.Version)
}

func main() {
	if len(os.Args) != wanted {
		fmt.Fprintln(os.Stderr, "usage: maydeploy <app> <manifest>")
		os.Exit(1)
	}
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	if err := run(ctx, os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
