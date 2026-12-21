package picture

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"remarkablepro-common/testkit"
)

// sample is a small picture with a red corner, so a decode can be checked.
func sample() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.RGBA{0xff, 0, 0, 0xff})
	return img
}

func encodedPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, sample()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// stating is a PNG whose header states w by h pixels while holding the
// sample's; the header's checksum is made good so only the size is wrong.
func stating(t *testing.T, w, h uint32) []byte {
	t.Helper()
	b := encodedPNG(t)
	// The signature (8 bytes), the chunk length (4) and type (4) come first;
	// the header's width and height follow, then its checksum.
	const ihdr = 8 + 4
	const fields = ihdr + 4
	binary.BigEndian.PutUint32(b[fields:], w)
	binary.BigEndian.PutUint32(b[fields+4:], h)
	headerLen := binary.BigEndian.Uint32(b[ihdr-4:])
	end := fields + int(headerLen)
	binary.BigEndian.PutUint32(b[end:], crc32.ChecksumIEEE(b[ihdr:end]))
	return b
}

// onePixelWebP is the one-pixel lossless WebP that browsers' feature checks
// decode; Go has no WebP encoder to make one with.
const onePixelWebP = "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="

func TestDecodeReadsJPEGPNGAndWebP(t *testing.T) {
	t.Parallel()
	var j bytes.Buffer
	if err := jpeg.Encode(&j, sample(), nil); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{"png": encodedPNG(t), "jpeg": j.Bytes()} {
		img, err := Decode(body)
		if err != nil || img.Bounds().Dx() != 4 || img.Bounds().Dy() != 3 {
			t.Errorf("%s gave %v, %v", name, img, err)
		}
	}
	webp, err := base64.StdEncoding.DecodeString(onePixelWebP)
	if err != nil {
		t.Fatal(err)
	}
	if img, err := Decode(webp); err != nil || img.Bounds().Dx() != 1 || img.Bounds().Dy() != 1 {
		t.Errorf("webp gave %v, %v", img, err)
	}
}

func TestDecodeRefusesWhatItCannotReadOrHold(t *testing.T) {
	t.Parallel()
	if _, err := Decode([]byte("not a picture")); err == nil {
		t.Error("text decoded as a picture")
	}
	for _, size := range [][2]uint32{{MaxSide + 1, 1}, {1, MaxSide + 1}} {
		if _, err := Decode(stating(t, size[0], size[1])); !errors.Is(err, ErrTooLarge) {
			t.Errorf("%v: %v, want ErrTooLarge", size, err)
		}
	}
	if _, err := Decode(stating(t, MaxSide, 1)); err == nil || errors.Is(err, ErrTooLarge) {
		t.Errorf("a size at the limit must be read, failing only on its pixels: %v", err)
	}
}

func TestPictureFetchesAndDecodes(t *testing.T) {
	t.Parallel()
	srv, asked := testkit.Serve(t, http.StatusOK, string(encodedPNG(t)))
	img, err := New(srv.Client()).Picture(context.Background(), srv.URL+"/pic.png")
	if err != nil || img.Bounds().Dx() != 4 || asked.Path != "/pic.png" {
		t.Fatalf("gave %v, %v; asked %v", img, err, asked)
	}
}

func TestPictureRefusesWhatGoesWrong(t *testing.T) {
	t.Parallel()
	missing, _ := testkit.Serve(t, http.StatusNotFound, "")
	if _, err := New(missing.Client()).Picture(context.Background(), missing.URL); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("404 err = %v", err)
	}
	huge, _ := testkit.Serve(t, http.StatusOK, strings.Repeat("x", MaxBytes+1))
	if _, err := New(huge.Client()).Picture(context.Background(), huge.URL); !errors.Is(err, ErrTooLarge) {
		t.Errorf("an oversized body: %v, want ErrTooLarge", err)
	}
	if _, err := New(http.DefaultClient).Picture(context.Background(), "::bad"); err == nil {
		t.Error("bad link not reported")
	}
	if _, err := New(http.DefaultClient).Picture(context.Background(), "http://127.0.0.1:1/"); err == nil {
		t.Error("unreachable server not reported")
	}
}

// An app's own limits hold where the standard ones would let a picture by.
func TestAnAppsOwnLimitsHold(t *testing.T) {
	t.Parallel()
	png := encodedPNG(t)
	srv, _ := testkit.Serve(t, http.StatusOK, string(png))
	body, err := Within(srv.Client(), Standard()).Bytes(context.Background(), srv.URL)
	if err != nil || string(body) != string(png) {
		t.Fatalf("bytes %d, %v", len(body), err)
	}
	if _, err := Within(srv.Client(), Limits{Bytes: len(png) - 1, Side: MaxSide}).Picture(context.Background(), srv.URL); !errors.Is(err, ErrTooLarge) {
		t.Errorf("over the app's byte limit: %v", err)
	}
	if _, err := (Limits{Bytes: len(png) - 1, Side: MaxSide}).Decode(png); !errors.Is(err, ErrTooLarge) {
		t.Errorf("decoding over the byte limit: %v", err)
	}
	if _, err := (Limits{Bytes: MaxBytes, Side: sample().Bounds().Dx() - 1}).Decode(png); !errors.Is(err, ErrTooLarge) {
		t.Errorf("over the app's side limit: %v", err)
	}
}
