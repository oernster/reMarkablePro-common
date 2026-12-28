// Package boardsettings writes InkBoard's settings file for its other writers: the keys that say
// where the dashboard is and a whole new file. InkBoard reads the file itself.
package boardsettings

import (
	"encoding/json"
	"maps"

	"remarkablepro-common/domain/place"
)

// What a new file starts with, until its reader changes it.
const (
	Headlines         = 6
	RefreshMinutes    = 15
	LowBatteryPercent = 20
)

// Keys are the keys of the file that say where the dashboard is.
func Keys(p place.Place) map[string]any {
	return map[string]any{
		"latitude": p.Latitude, "longitude": p.Longitude, "placeName": p.Name,
		"timeZone": p.Zone, "warnings": p.Warnings.String(), "warningRegion": p.Region,
	}
}

// New is a whole new file for a dashboard at p.
func New(p place.Place) ([]byte, error) {
	file := map[string]any{
		"headlineCount": Headlines, "refreshMinutes": RefreshMinutes, "lowBatteryPercent": LowBatteryPercent,
	}
	maps.Copy(file, Keys(p))
	out, err := json.MarshalIndent(file, "", "  ")
	return append(out, '\n'), err
}
