package place

import "testing"

func TestProvidersReadAndWriteTheirWords(t *testing.T) {
	t.Parallel()
	for _, p := range []Provider{MetOffice, NWS, None} {
		if got, ok := ParseProvider(p.String()); !ok || got != p {
			t.Errorf("%q read back as %v, %v", p.String(), got, ok)
		}
	}
	if _, ok := ParseProvider("bbc"); ok {
		t.Error(`"bbc" read as a provider`)
	}
}

func TestProviderForFollowsTheCountry(t *testing.T) {
	t.Parallel()
	for country, want := range map[string]Provider{"gb": MetOffice, "GB": MetOffice, "us": NWS, "de": None, "": None} {
		if got := ProviderFor(country); got != want {
			t.Errorf("%q: %v, want %v", country, got, want)
		}
	}
}

// TestMetOfficeRegionReadsRegionThenCountry uses the answers measured from
// postcodes.io on 2026-12-21.
func TestMetOfficeRegionReadsRegionThenCountry(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		country, region, council, want string
		ok                             bool
	}{
		{"England", "London", "Westminster", "se", true},
		{"England", "Yorkshire and The Humber", "Leeds", "yh", true},
		{"England", "London", "Highland", "se", true},
		{"Wales", "", "Cardiff", "wl", true},
		{"Northern Ireland", "", "Belfast", "ni", true},
		{"Scotland", "", "Glasgow City", "st", true},
		{"Scotland", "", "City of Edinburgh", "dg", true},
		{"Scotland", "", "Na h-Eileanan Siar", "he", true},
		{"Scotland", "", "Aberdeen City", "gr", true},
		{"Scotland", "", "", "", false},
		{"Scotland", "", "Glasgow", "", false},
	} {
		if got, ok := MetOfficeRegion(c.country, c.region, c.council); got != c.want || ok != c.ok {
			t.Errorf("%s, %q, %q: %q %v", c.country, c.region, c.council, got, ok)
		}
	}
}

// TestEveryScottishCouncilHasARegionOnOffer checks the table: all
// 32 council areas, each in a region the refusal offers, every region held.
func TestEveryScottishCouncilHasARegionOnOffer(t *testing.T) {
	t.Parallel()
	const councils = 32
	if len(scottishCouncils) != councils {
		t.Errorf("%d council areas, want %d", len(scottishCouncils), councils)
	}
	held := map[string]bool{}
	for council, code := range scottishCouncils {
		held[code] = true
		if !IsRegionCode(code) {
			t.Errorf("%s: %q is not a region code", council, code)
		}
	}
	for _, r := range ScottishRegions {
		if !held[r[0]] {
			t.Errorf("no council area in %s", r[1])
		}
	}
	if len(held) != len(ScottishRegions) {
		t.Errorf("councils in %d regions, %d offered", len(held), len(ScottishRegions))
	}
}

func TestARegionCodeIsLowerCaseLetters(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]bool{"se": true, "": false, "SE": false, "s1": false} {
		if got := IsRegionCode(code); got != want {
			t.Errorf("%q: %v, want %v", code, got, want)
		}
	}
}

func TestCoordinatesAreWordedToFourDecimals(t *testing.T) {
	t.Parallel()
	if got := Coordinates(48.85, -2.351234); got != "48.8500, -2.3512" {
		t.Error(got)
	}
}
