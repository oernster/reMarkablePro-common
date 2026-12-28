package sources

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/wikipedia"
)

const (
	// built is the folder of what is built into an app, kept that of what its sources answered and
	// credits the file that says who made what.
	built   = "internal/infrastructure/packed/data"
	kept    = "build/sources"
	credits = "SOURCES.md"
	// patience is how long everything may take.
	patience = 2 * time.Hour
	readable = 0o644
	// megabyte is a million bytes.
	megabyte = 1e6
)

// rules are the pace each site is asked at.
var rules = pace.Rules{Gap: 1500 * time.Millisecond, Limit: time.Minute, Patience: 5 * time.Minute, Rest: time.Minute}

// originals are the limits of what is fetched.
var originals = picture.Limits{Bytes: 48 << 20, Side: 10240}

// Holding is what holds the data built into an app to its sources. Folder is where its photographs
// go, Credits the file that names their makers.
type Holding struct {
	Wiki            Pages
	From            Bytes
	Folder, Credits string
}

// Command is a whole command that holds an app's data to its sources: it does the parts that of
// answers. It names itself to the sites it asks as agent; every answer is kept, so a second run asks
// for nothing.
func Command(agent string, of func(Holding) ([]Part, error)) {
	only := flag.String("only", "", "do one part alone")
	still := flag.Bool("kept", false, "ask no site: a source that is not in "+kept+" is a failure")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	parts, err := of(asking(Clients{Folder: kept, Still: *still, Paced: pace.New(http.DefaultTransport, rules, pace.SystemClock{}, agent)}))
	if err == nil {
		err = Run(ctx, parts, *only, func(told string) { fmt.Println(told) })
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func asking(by Clients) Holding {
	return Holding{
		Wiki: Wiki{Client: by.For(wikipedia.Kind), API: wikipedia.API}, From: Asked{Client: by.For(""), Most: originals.Bytes},
		Folder: built, Credits: credits,
	}
}

// Articles holds every sentence of Wikipedia to its article's revision.
func (h Holding) Articles(ctx context.Context, of map[string]passage.Passage) (string, error) {
	return fmt.Sprintf("%d sentences stand in their articles as they were read", Sentences(of)), Check(ctx, h.Wiki, of)
}

// Reading is how the pages of an app's sources are read. Its zero value reads each at its address.
type Reading struct {
	// Refuse are the sites whose pages answer no program or give it no words.
	Refuse []string
	// At is where the words of an address are, where that is another.
	At func(address string) (string, error)
	// Misread says that the text at an address has letters misread, as that of a scanned book.
	Misread func(address string) bool
}

// Pages holds every sentence of any other page to it. Told apart are those it cannot hold: of a page
// that answers no program, of a file whose words cannot be read here and of one with letters
// misread. They are for an eye to read.
func (h Holding) Pages(ctx context.Context, of map[string]cited.Words, by Reading) (string, error) {
	stand, byEye := 0, 0
	var faults error
	for _, key := range slices.Sorted(maps.Keys(of)) {
		address, sentences := of[key].From.Address, of[key].Sentences
		plain, err := h.words(ctx, address, by)
		if errors.Is(err, ErrNoWords) {
			byEye += len(sentences)
			continue
		}
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			continue
		}
		for _, s := range sentences {
			switch {
			case Stands(plain, s):
				stand++
			case by.Misread != nil && by.Misread(address):
				byEye++
			default:
				faults = errors.Join(faults, fmt.Errorf("%s: %w: %s: %q", key, ErrSource, address, s))
			}
		}
	}
	return fmt.Sprintf("%d sentences stand in their pages; %d are for an eye to read", stand, byEye), faults
}

// words are those of the page at an address.
func (h Holding) words(ctx context.Context, address string, by Reading) (string, error) {
	if slices.ContainsFunc(by.Refuse, func(site string) bool { return strings.Contains(address, site) }) {
		return "", ErrNoWords
	}
	if by.At != nil {
		at, err := by.At(address)
		if err != nil {
			return "", err
		}
		address = at
	}
	body, err := h.From.Bytes(ctx, address)
	if err != nil {
		return "", err
	}
	return Plain(body)
}

// Photographs makes the two pictures of each thing that has one in the folder in and takes away
// those of nothing.
func (h Holding) Photographs(ctx context.Context, within func(image.Image, image.Point) image.Image, in string, of []Shot) (string, error) {
	size, err := Shoot(ctx, h.From, originals, within, filepath.Join(h.Folder, in), of)
	return fmt.Sprintf("%d photographs made, %.1f MB", len(of), float64(size)/megabyte), err
}

// WriteCredits writes who made what.
func (h Holding) WriteCredits(text string) (string, error) {
	return fmt.Sprintf("%s written, %d bytes", h.Credits, len(text)), os.WriteFile(h.Credits, []byte(text), readable)
}
