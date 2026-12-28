package sources

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"
)

// shelf answers an address with what it holds.
type shelf map[string][]byte

// Bytes answers the interface of that name.
func (s shelf) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s[link]; ok {
		return body, nil
	}
	return nil, errors.New("nothing is at " + link)
}

// drawn is a picture of a size.
func drawn(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, 0, color.White)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// shrunk is a stand-in for the scaling, which has tests of its own.
func shrunk(_ image.Image, room image.Point) image.Image {
	return image.NewRGBA(image.Rectangle{Max: room})
}

// A photograph is made in two sizes of the copy named by its sum, never made
// larger; one that has changed or may not be passed on is refused.
func TestAPhotographIsMadeOfItsCopy(t *testing.T) {
	t.Parallel()
	const link, small = "https://example.com/a.png", "https://example.com/small.png"
	from := shelf{link: drawn(t, 1200, 600), small: drawn(t, 300, 200), "https://example.com/words": []byte("words")}
	good := func(link string) cited.Picture {
		return cited.Picture{File: "A.png", Maker: "Somebody", Licence: "CC BY 4.0", LicenceAddress: "https://creativecommons.org/licenses/by/4.0/",
			Copy: link, Sum: pinned.Sum(from[link])}
	}
	limits := picture.Limits{Bytes: 1 << 20, Side: 2000}
	for at, want := range map[string][2]image.Point{link: {WholeRoom, SmallRoom}, small: {{X: 300, Y: 200}, {X: 300, Y: 200}}} {
		whole, list, err := Photograph(context.Background(), from, limits, shrunk, Shot{Picture: good(at)})
		if err != nil {
			t.Fatal(err)
		}
		for i, raw := range [][]byte{whole, list} {
			if got, kind, err := image.DecodeConfig(bytes.NewReader(raw)); err != nil || kind != "jpeg" || got.Width != want[i].X || got.Height != want[i].Y {
				t.Errorf("%s is made %dx%d, %s, %v", at, got.Width, got.Height, kind, err)
			}
		}
	}
	room := image.Pt(1000, 1000)
	closer, _, err := Photograph(context.Background(), from, limits, shrunk, Shot{Picture: good(link), Room: room})
	if got, _, bad := image.DecodeConfig(bytes.NewReader(closer)); err != nil || bad != nil || got.Width != room.X || got.Height != room.Y {
		t.Errorf("one to be looked at closely is made %dx%d, %v, %v", got.Width, got.Height, err, bad)
	}
	part := func(r image.Rectangle) ([]byte, error) {
		whole, _, err := Photograph(context.Background(), from, limits, shrunk, Shot{Picture: good(link), Part: r})
		return whole, err
	}
	head, err := part(image.Rect(100, 50, 300, 350))
	if got, _, bad := image.DecodeConfig(bytes.NewReader(head)); err != nil || bad != nil || got.Width != 200 || got.Height != 300 {
		t.Errorf("a part is made %dx%d, %v, %v", got.Width, got.Height, err, bad)
	}
	if _, err := part(image.Rect(1100, 0, 1300, 100)); !errors.Is(err, ErrSource) {
		t.Errorf("a part that is not there answers %v", err)
	}
	for name, plant := range map[string]func(*cited.Picture){
		"another sum":               func(p *cited.Picture) { p.Sum = pinned.Sum([]byte("another")) },
		"no sum":                    func(p *cited.Picture) { p.Sum = "" },
		"no free licence":           func(p *cited.Picture) { p.Licence = "CC BY-NC 4.0" },
		"another's licence page":    func(p *cited.Picture) { p.LicenceAddress = "https://creativecommons.org/licenses/by-sa/4.0/" },
		"no maker":                  func(p *cited.Picture) { p.Maker = "" },
		"a maker as Commons has it": func(p *cited.Picture) { p.Maker = "No machine-readable author provided. Ann assumed" },
		"a maker by a page's name":  func(p *cited.Picture) { p.Maker = "User:Ann" },
		"no copy":                   func(p *cited.Picture) { p.Copy = "https://example.com/none" },
		"no picture":                func(p *cited.Picture) { p.Copy, p.Sum = "https://example.com/words", pinned.Sum([]byte("words")) },
	} {
		bad := good(link)
		plant(&bad)
		if _, _, err := Photograph(context.Background(), from, limits, shrunk, Shot{Picture: bad}); err == nil {
			t.Errorf("a photograph with %s is made", name)
		}
	}
}

// TestWhatIsSeenThroughStandsOnWhite holds a see-through picture that is not made smaller to
// white: it once came out black.
func TestWhatIsSeenThroughStandsOnWhite(t *testing.T) {
	t.Parallel()
	const link = "https://example.com/clear.png"
	var clear bytes.Buffer
	if err := png.Encode(&clear, image.NewNRGBA(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}
	of := cited.Picture{File: "Clear.png", Maker: "Somebody", Licence: "Public domain", Copy: link, Sum: pinned.Sum(clear.Bytes())}
	whole, _, err := Photograph(context.Background(), shelf{link: clear.Bytes()}, picture.Limits{Bytes: 1 << 20, Side: 100}, shrunk, Shot{Picture: of})
	if err != nil {
		t.Fatal(err)
	}
	made, err := jpeg.Decode(bytes.NewReader(whole))
	if err != nil {
		t.Fatal(err)
	}
	if got := color.GrayModel.Convert(made.At(20, 15)); got != (color.Gray{Y: 255}) {
		t.Errorf("what shows nothing is made %v", got)
	}
}

// Each photograph has its two files; those of nothing go. One that cannot be made leaves the
// folder as it was and is named.
func TestTheFilesOfThePhotographs(t *testing.T) {
	t.Parallel()
	const link = "https://example.com/a.png"
	from := shelf{link: drawn(t, 1200, 600)}
	good := Shot{Key: "clock", Picture: cited.Picture{File: "A.png", Maker: "Somebody", Licence: "Public domain", Copy: link, Sum: pinned.Sum(from[link])}}
	folder := filepath.Join(t.TempDir(), "photographs")
	limits := picture.Limits{Bytes: 1 << 20, Side: 2000}
	names := func() (out []string) {
		there, err := os.ReadDir(folder)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range there {
			out = append(out, f.Name())
		}
		return out
	}
	stale := func() {
		if err := os.WriteFile(filepath.Join(folder, "gone.jpg"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		size, err := Shoot(context.Background(), from, limits, shrunk, folder, []Shot{good})
		if of := names(); err != nil || size == 0 || len(of) != 2 || of[0] != "clock-small.jpg" || of[1] != "clock.jpg" {
			t.Errorf("%d bytes in %v, %v", size, of, err)
		}
		stale()
	}
	bad := good
	bad.Key, bad.Sum = "watch", ""
	if _, err := Shoot(context.Background(), from, limits, shrunk, folder, []Shot{good, bad}); !errors.Is(err, pinned.ErrChanged) || len(names()) != 3 {
		t.Errorf("%v with %v there", err, names())
	}
}
