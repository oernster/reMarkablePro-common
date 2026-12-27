// Command packcountries makes the map of the world's countries that the apps build in, from its
// published source, which it downloads unless a folder that holds it is named:
//
//	go run ./cmd/packcountries
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/rings"
)

const (
	target   = "infrastructure/countries"
	readable = 0o644
	patience = 5 * time.Minute
)

func run(ctx context.Context, from string) error {
	body, err := countries.Source.Read(ctx, from)
	if err != nil {
		return err
	}
	raw, told, err := countries.Make(rings.File{Name: countries.Source.Name, Sum: countries.Source.Sum, Body: body})
	if err != nil {
		return err
	}
	fmt.Println(told)
	return os.WriteFile(filepath.Join(target, countries.File), raw, readable)
}

func main() {
	from := flag.String("from", "", "the folder that holds the source")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	if err := run(ctx, *from); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
