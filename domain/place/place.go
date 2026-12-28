// Package place holds where a dashboard is: the place itself, which weather warnings its
// country gives and the Met Office region a UK place lies in.
package place

import (
	"fmt"
	"strings"
)

// Provider is where the dashboard's warnings come from. The
// zero value is the Met Office, so a settings file written before the
// choice existed keeps its warnings.
type Provider int

const (
	MetOffice Provider = iota
	NWS
	None
)

// providerNames are the settings file's words for each provider, in order.
var providerNames = []string{"metoffice", "nws", "none"}

// String is the provider's word in the settings file.
func (p Provider) String() string { return providerNames[p] }

// ParseProvider reads a settings file's word for a provider; false
// when it names none of them.
func ParseProvider(word string) (Provider, bool) {
	for i, n := range providerNames {
		if n == word {
			return Provider(i), true
		}
	}
	return MetOffice, false
}

// Countries whose warnings the dashboard can show, as ISO 3166 alpha-2 codes.
const (
	CountryUK = "gb"
	CountryUS = "us"
)

// ProviderFor is the warnings for a place in country, an ISO 3166 alpha-2
// code in either case: the Met Office in the UK, the National
// Weather Service in the US, none elsewhere.
func ProviderFor(country string) Provider {
	switch strings.ToLower(country) {
	case CountryUK:
		return MetOffice
	case CountryUS:
		return NWS
	}
	return None
}

// metOfficeRegions maps postcodes.io's English regions and its countries
// with one Met Office region to the region's code, as measured on
// 2026-12-21 against the Met Office's list of regional feeds.
var metOfficeRegions = map[string]string{
	"London":                   "se",
	"South East":               "se",
	"East of England":          "ee",
	"East Midlands":            "em",
	"West Midlands":            "wm",
	"North East":               "ne",
	"North West":               "nw",
	"Yorkshire and The Humber": "yh",
	"South West":               "sw",
	"Wales":                    "wl",
	"Northern Ireland":         "ni",
}

// ScottishRegions are the Met Office's warnings regions in Scotland, code
// then name, from its list of regional feeds as read on 2026-12-21; offered
// when a Scottish council area is not in scottishCouncils, so -region can
// name one by hand.
var ScottishRegions = [][2]string{
	{"dg", "SW Scotland, Lothian Borders"},
	{"gr", "Grampian"},
	{"he", "Highlands & Eilean Siar"},
	{"os", "Orkney & Shetland"},
	{"st", "Strathclyde"},
	{"ta", "Central, Tayside & Fife"},
}

// scotland is postcodes.io's country word for a place in Scotland, whose
// Met Office region follows from its council area.
const scotland = "Scotland"

// scottishCouncils maps each of Scotland's 32 council areas, as postcodes.io
// names them, to the Met Office region holding it. Read on
// 2026-12-21 from the Met Office itself: the items of its six Scottish
// regional warning feeds, each naming the council areas a warning covers
// (archived copies, 2019 to 2026); also the region lists on its warnings page
// during Storm Éowyn (archived 23 January 2025). The two agree. The Met
// Office writes five of them differently: Aberdeen, Edinburgh, Dundee,
// Glasgow and Midlothian Council.
var scottishCouncils = map[string]string{
	"Dumfries and Galloway": "dg", "East Lothian": "dg", "City of Edinburgh": "dg",
	"Midlothian": "dg", "Scottish Borders": "dg", "West Lothian": "dg",
	"Aberdeen City": "gr", "Aberdeenshire": "gr", "Moray": "gr",
	"Highland": "he", "Na h-Eileanan Siar": "he",
	"Orkney Islands": "os", "Shetland Islands": "os",
	"Argyll and Bute": "st", "East Ayrshire": "st", "East Dunbartonshire": "st",
	"East Renfrewshire": "st", "Glasgow City": "st", "Inverclyde": "st",
	"North Ayrshire": "st", "North Lanarkshire": "st", "Renfrewshire": "st",
	"South Ayrshire": "st", "South Lanarkshire": "st", "West Dunbartonshire": "st",
	"Angus": "ta", "Clackmannanshire": "ta", "Dundee City": "ta", "Falkirk": "ta",
	"Fife": "ta", "Perth and Kinross": "ta", "Stirling": "ta",
}

// MetOfficeRegion is the Met Office warnings region for a UK place from
// postcodes.io's country, English region and council area: an
// English region or a country with one region maps directly; a Scottish
// place maps by its council area. False when none follows, as for a
// Scottish council area the table does not hold.
func MetOfficeRegion(country, region, council string) (string, bool) {
	if code, ok := metOfficeRegions[region]; ok {
		return code, true
	}
	if country == scotland {
		code, ok := scottishCouncils[council]
		return code, ok
	}
	code, ok := metOfficeRegions[country]
	return code, ok
}

// MaxName is the most characters a place's name may have on the screen.
const MaxName = 40

// Place is where the dashboard is: what the place lookup writes into the
// settings file. Region is the Met Office region, set only when
// Warnings is the Met Office.
type Place struct {
	Latitude  float64
	Longitude float64
	Name      string
	Zone      string
	Warnings  Provider
	Region    string
}

// Coordinates words where a place lies, to about ten metres.
func Coordinates(latitude, longitude float64) string {
	return fmt.Sprintf("%.4f, %.4f", latitude, longitude)
}

// IsRegionCode is whether code has the form of a Met Office region code:
// lower-case letters, at least one.
func IsRegionCode(code string) bool {
	if code == "" {
		return false
	}
	for _, r := range code {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}
