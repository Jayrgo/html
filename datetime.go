package html

// DateTimeLocalFormat is the Go reference layout for local date-time values
// as accepted by HTML datetime-local inputs (e.g. 2026-11-10T18:30).
const DateTimeLocalFormat string = "2006-01-02T15:04"

// DateTimeFormat is the Go reference layout for machine-readable instants
// in the datetime attribute of <time> elements, requiring a UTC offset
// (e.g. 2026-11-10T18:30:00+01:00).
const DateTimeFormat string = "2006-01-02T15:04:05Z07:00"
