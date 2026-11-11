package strava

import "time"

// SummaryActivity represents an activity returned by the athlete activities API.
// Field names and units follow Strava: distances are meters, times are seconds,
// and speeds are meters per second. Optional scalar values use pointers so that
// missing or null values are distinguishable from zero and false.
// Missing and null values both decode to nil and are omitted when marshaled.
// Unknown JSON fields are ignored; this type is not a lossless JSON container.
// See https://developers.strava.com/docs/reference/#api-models-SummaryActivity.
type SummaryActivity struct {
	ID                 *int64       `json:"id,omitempty"`
	ResourceState      *int         `json:"resource_state,omitempty"`
	ExternalID         *string      `json:"external_id,omitempty"`
	UploadID           *int64       `json:"upload_id,omitempty"`
	UploadIDStr        *string      `json:"upload_id_str,omitempty"`
	Athlete            *MetaAthlete `json:"athlete,omitempty"`
	Name               *string      `json:"name,omitempty"`
	Distance           *float64     `json:"distance,omitempty"`
	MovingTime         *int         `json:"moving_time,omitempty"`
	ElapsedTime        *int         `json:"elapsed_time,omitempty"`
	TotalElevationGain *float64     `json:"total_elevation_gain,omitempty"`
	ElevHigh           *float64     `json:"elev_high,omitempty"`
	ElevLow            *float64     `json:"elev_low,omitempty"`
	// Deprecated: use SportType to distinguish specific sports.
	Type      *ActivityType `json:"type,omitempty"`
	SportType *SportType    `json:"sport_type,omitempty"`
	StartDate *time.Time    `json:"start_date,omitempty"`
	// StartDateLocal preserves Strava's local wall-clock representation.
	// Its Z suffix must not be interpreted as the activity's actual UTC instant.
	// Use StartDate for comparisons between instants.
	StartDateLocal       *string      `json:"start_date_local,omitempty"`
	Timezone             *string      `json:"timezone,omitempty"`
	StartLatLng          LatLng       `json:"start_latlng,omitempty"`
	EndLatLng            LatLng       `json:"end_latlng,omitempty"`
	AchievementCount     *int         `json:"achievement_count,omitempty"`
	KudosCount           *int         `json:"kudos_count,omitempty"`
	CommentCount         *int         `json:"comment_count,omitempty"`
	AthleteCount         *int         `json:"athlete_count,omitempty"`
	PhotoCount           *int         `json:"photo_count,omitempty"`
	TotalPhotoCount      *int         `json:"total_photo_count,omitempty"`
	Map                  *PolylineMap `json:"map,omitempty"`
	DeviceName           *string      `json:"device_name,omitempty"`
	Trainer              *bool        `json:"trainer,omitempty"`
	Commute              *bool        `json:"commute,omitempty"`
	Tags                 []string     `json:"tags,omitempty"`
	Manual               *bool        `json:"manual,omitempty"`
	Private              *bool        `json:"private,omitempty"`
	Flagged              *bool        `json:"flagged,omitempty"`
	WorkoutType          *int         `json:"workout_type,omitempty"`
	AverageSpeed         *float64     `json:"average_speed,omitempty"`
	MaxSpeed             *float64     `json:"max_speed,omitempty"`
	HasKudoed            *bool        `json:"has_kudoed,omitempty"`
	HideFromHome         *bool        `json:"hide_from_home,omitempty"`
	GearID               *string      `json:"gear_id,omitempty"`
	Kilojoules           *float64     `json:"kilojoules,omitempty"`
	AverageWatts         *float64     `json:"average_watts,omitempty"`
	DeviceWatts          *bool        `json:"device_watts,omitempty"`
	MaxWatts             *int         `json:"max_watts,omitempty"`
	WeightedAverageWatts *int         `json:"weighted_average_watts,omitempty"`

	// These fields also appear in the official activity-list response examples.
	UTCOffset        *float64 `json:"utc_offset,omitempty"`
	LocationCity     *string  `json:"location_city,omitempty"`
	LocationState    *string  `json:"location_state,omitempty"`
	LocationCountry  *string  `json:"location_country,omitempty"`
	FromAcceptedTag  *bool    `json:"from_accepted_tag,omitempty"`
	AverageCadence   *float64 `json:"average_cadence,omitempty"`
	HasHeartrate     *bool    `json:"has_heartrate,omitempty"`
	AverageHeartrate *float64 `json:"average_heartrate,omitempty"`
	MaxHeartrate     *float64 `json:"max_heartrate,omitempty"`
	PRCount          *int     `json:"pr_count,omitempty"`
	SufferScore      *float64 `json:"suffer_score,omitempty"`
}

// SportType identifies a sport. Unknown future API values remain valid strings.
type SportType string

// ActivityType is Strava's legacy activity classification.
//
// Deprecated: prefer SportType when selecting or classifying activities.
type ActivityType string

// MetaAthlete identifies the athlete associated with an activity.
type MetaAthlete struct {
	ID            *int64 `json:"id,omitempty"`
	ResourceState *int   `json:"resource_state,omitempty"`
}

// PolylineMap contains encoded route geometry returned by Strava.
type PolylineMap struct {
	ID              *string `json:"id,omitempty"`
	Polyline        *string `json:"polyline,omitempty"`
	SummaryPolyline *string `json:"summary_polyline,omitempty"`
	ResourceState   *int    `json:"resource_state,omitempty"`
}

// LatLng contains latitude followed by longitude, in degrees.
// A slice preserves empty coordinate arrays without inventing a (0, 0) location.
// A populated API coordinate contains exactly two elements.
type LatLng []float64
