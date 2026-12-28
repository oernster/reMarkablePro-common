package boardsettings

import (
	"encoding/json"
	"reflect"
	"testing"

	"remarkablepro-common/domain/place"
)

// InkBoard's own tests load a file made here with the reader it uses on the tablet.
func TestANewFileHoldsThePlaceAndWhatItStartsWith(t *testing.T) {
	t.Parallel()
	raw, err := New(place.Place{Latitude: 51.5, Longitude: -0.14, Name: "Westminster", Zone: "Europe/London", Warnings: place.MetOffice, Region: "se"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"latitude": 51.5, "longitude": -0.14, "placeName": "Westminster", "timeZone": "Europe/London",
		"warnings": "metoffice", "warningRegion": "se",
		"headlineCount": 6.0, "refreshMinutes": 15.0, "lowBatteryPercent": 20.0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v\nwant %v", got, want)
	}
}
