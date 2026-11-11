package strava

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSummaryActivityDecode(t *testing.T) {
	// Synthetic values exercise precision, absent data, and API wire units.
	input := `{
		"id":9007199254740993,
		"distance":5000.5,
		"moving_time":1800,
		"sport_type":"FutureSport",
		"private":false,
		"workout_type":null,
		"total_elevation_gain":0,
		"tags":["Recovery"],
		"start_date":"2026-11-11T22:00:00Z",
		"start_date_local":"2026-11-12T07:00:00Z",
		"start_latlng":[],
		"end_latlng":null,
		"athlete":{"id":123,"resource_state":1},
		"map":{"id":"a1","summary_polyline":null},
		"average_heartrate":140.5,"future_field":123
	}`
	var activity SummaryActivity
	if err := json.Unmarshal([]byte(input), &activity); err != nil {
		t.Fatal(err)
	}
	if activity.ID == nil || *activity.ID != 9007199254740993 {
		t.Fatalf("activity ID lost integer precision: %v", activity.ID)
	}
	if activity.Distance == nil || *activity.Distance != 5000.5 ||
		activity.MovingTime == nil || *activity.MovingTime != 1800 {
		t.Fatal("distance or time was not decoded in API units")
	}
	if activity.SportType == nil || *activity.SportType != "FutureSport" {
		t.Fatal("unknown sport type was not preserved")
	}
	if activity.Private == nil || *activity.Private ||
		activity.TotalElevationGain == nil || *activity.TotalElevationGain != 0 {
		t.Fatal("explicit false or zero was treated as missing")
	}
	if activity.WorkoutType != nil || activity.MaxSpeed != nil {
		t.Fatal("null or missing value should decode to nil")
	}
	wantTime := time.Date(2026, time.November, 11, 22, 0, 0, 0, time.UTC)
	if activity.StartDate == nil || !activity.StartDate.Equal(wantTime) ||
		activity.StartDateLocal == nil || *activity.StartDateLocal != "2026-11-12T07:00:00Z" {
		t.Fatal("UTC instant or local wall-clock representation changed")
	}
	if activity.StartLatLng == nil || len(activity.StartLatLng) != 0 || activity.EndLatLng != nil {
		t.Fatal("empty or null coordinates should not become a zero coordinate")
	}
	if activity.Athlete == nil || activity.Athlete.ID == nil || *activity.Athlete.ID != 123 ||
		activity.Map == nil || activity.Map.SummaryPolyline != nil {
		t.Fatal("nested response was not decoded correctly")
	}
	if activity.AverageHeartrate == nil || *activity.AverageHeartrate != 140.5 {
		t.Fatal("response-example field was not decoded")
	}
	encoded, err := json.Marshal(activity)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["private"]) != "false" || string(fields["total_elevation_gain"]) != "0" ||
		string(fields["id"]) != "9007199254740993" {
		t.Fatalf("marshaling lost explicit values: %s", encoded)
	}
	if _, present := fields["workout_type"]; present {
		t.Fatal("nil field should be omitted when marshaled")
	}
}
