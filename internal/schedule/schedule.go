// Package schedule provides types for scheduling.
package schedule

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/aghhttp"
	"github.com/AdguardTeam/golibs/errors"
	"github.com/AdguardTeam/golibs/timeutil"
	yaml "go.yaml.in/yaml/v4"
)

// Weekly is a schedule for one week.  Each day of the week may have zero or
// more non-overlapping time ranges.
type Weekly struct {
	// location is used to calculate the offsets of the day ranges.
	location *time.Location

	// days are the day ranges of this schedule.  The indexes of this array are
	// the [time.Weekday] values.  Ranges within a day are sorted by start and
	// must not overlap.
	days [7][]dayRange
}

// EmptyWeekly creates empty weekly schedule with local time zone.
func EmptyWeekly() (w *Weekly) {
	return &Weekly{
		location: time.Local,
	}
}

// FullWeekly creates full weekly schedule with local time zone.
//
// TODO(s.chzhen):  Consider moving into tests.
func FullWeekly() (w *Weekly) {
	return &Weekly{
		location: time.Local,
		days: [7][]dayRange{
			time.Sunday:    fullDayRange(),
			time.Monday:    fullDayRange(),
			time.Tuesday:   fullDayRange(),
			time.Wednesday: fullDayRange(),
			time.Thursday:  fullDayRange(),
			time.Friday:    fullDayRange(),
			time.Saturday:  fullDayRange(),
		},
	}
}

// fullDayRange returns a fresh full-day range slice.
func fullDayRange() (rs []dayRange) {
	return []dayRange{{start: 0, end: maxDayRange}}
}

// Clone returns a deep copy of a weekly.
func (w *Weekly) Clone() (c *Weekly) {
	if w == nil {
		return nil
	}

	// NOTE:  Do not use time.LoadLocation, because the results will be
	// different on time zone database update.
	c = &Weekly{
		location: w.location,
	}
	for i := range w.days {
		c.days[i] = slices.Clone(w.days[i])
	}

	return c
}

// Contains returns true if t is within any of the ranges for its weekday in
// the schedule's time zone.
func (w *Weekly) Contains(t time.Time) (ok bool) {
	t = t.In(w.location)
	wd := t.Weekday()

	// Calculate the offset of the day range.
	//
	// NOTE: Do not use [time.Truncate] since it requires UTC time zone.
	y, m, d := t.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, w.location)
	offset := t.Sub(day)

	for _, dr := range w.days[wd] {
		if dr.contains(offset) {
			return true
		}
	}

	return false
}

// type check
var _ json.Unmarshaler = (*Weekly)(nil)

// UnmarshalJSON implements the [json.Unmarshaler] interface for *Weekly.
func (w *Weekly) UnmarshalJSON(data []byte) (err error) {
	conf := &weeklyConfigJSON{}
	err = json.Unmarshal(data, conf)
	if err != nil {
		return err
	}

	weekly, err := newWeekly(conf.TimeZone, [7][]dayRange{
		time.Sunday:    conf.Sunday.toDayRanges(),
		time.Monday:    conf.Monday.toDayRanges(),
		time.Tuesday:   conf.Tuesday.toDayRanges(),
		time.Wednesday: conf.Wednesday.toDayRanges(),
		time.Thursday:  conf.Thursday.toDayRanges(),
		time.Friday:    conf.Friday.toDayRanges(),
		time.Saturday:  conf.Saturday.toDayRanges(),
	})
	if err != nil {
		return err
	}

	*w = *weekly

	return nil
}

// type check
var _ yaml.Unmarshaler = (*Weekly)(nil)

// UnmarshalYAML implements the [yaml.Unmarshaler] interface for *Weekly.
func (w *Weekly) UnmarshalYAML(value *yaml.Node) (err error) {
	conf := &weeklyConfigYAML{}

	err = value.Decode(conf)
	if err != nil {
		// Don't wrap the error since it's informative enough as is.
		return err
	}

	weekly, err := newWeekly(conf.TimeZone, [7][]dayRange{
		time.Sunday:    conf.Sunday.toDayRanges(),
		time.Monday:    conf.Monday.toDayRanges(),
		time.Tuesday:   conf.Tuesday.toDayRanges(),
		time.Wednesday: conf.Wednesday.toDayRanges(),
		time.Thursday:  conf.Thursday.toDayRanges(),
		time.Friday:    conf.Friday.toDayRanges(),
		time.Saturday:  conf.Saturday.toDayRanges(),
	})
	if err != nil {
		// Don't wrap the error since it's informative enough as is.
		return err
	}

	*w = *weekly

	return nil
}

// weeklyConfigYAML is the YAML configuration structure of Weekly.
type weeklyConfigYAML struct {
	// TimeZone is the local time zone.
	TimeZone string `yaml:"time_zone"`

	// Days of the week.

	Sunday    dayRangesYAML `yaml:"sun,omitempty"`
	Monday    dayRangesYAML `yaml:"mon,omitempty"`
	Tuesday   dayRangesYAML `yaml:"tue,omitempty"`
	Wednesday dayRangesYAML `yaml:"wed,omitempty"`
	Thursday  dayRangesYAML `yaml:"thu,omitempty"`
	Friday    dayRangesYAML `yaml:"fri,omitempty"`
	Saturday  dayRangesYAML `yaml:"sat,omitempty"`
}

// dayConfigYAML is the YAML configuration structure of dayRange.
type dayConfigYAML struct {
	Start timeutil.Duration `yaml:"start"`
	End   timeutil.Duration `yaml:"end"`
}

// dayRangesYAML accepts either a single mapping (legacy single-range form) or
// a sequence of mappings.
type dayRangesYAML []dayConfigYAML

// type check
var _ yaml.Unmarshaler = (*dayRangesYAML)(nil)

// UnmarshalYAML implements the [yaml.Unmarshaler] interface for *dayRangesYAML.
func (d *dayRangesYAML) UnmarshalYAML(value *yaml.Node) (err error) {
	switch value.Kind {
	case yaml.SequenceNode:
		var arr []dayConfigYAML
		if err = value.Decode(&arr); err != nil {
			return err
		}

		*d = arr
	case yaml.MappingNode:
		var obj dayConfigYAML
		if err = value.Decode(&obj); err != nil {
			return err
		}

		if (obj == dayConfigYAML{}) {
			*d = nil
		} else {
			*d = []dayConfigYAML{obj}
		}
	default:
		*d = nil
	}

	return nil
}

// toDayRanges converts YAML day ranges to their internal form.
func (d dayRangesYAML) toDayRanges() (rs []dayRange) {
	rs = make([]dayRange, 0, len(d))
	for _, conf := range d {
		r := dayRange{
			start: time.Duration(conf.Start),
			end:   time.Duration(conf.End),
		}
		if r != (dayRange{}) {
			rs = append(rs, r)
		}
	}

	return rs
}

// maxDayRange is the maximum value for day range end.
const maxDayRange = 24 * time.Hour

// validate returns the day range rounding errors, if any.  It is kept as a
// single-range entry point used by tests and validateDayRanges.
func (w *Weekly) validate(r dayRange) (err error) {
	defer func() { err = errors.Annotate(err, "bad day range: %w") }()

	err = r.validate()
	if err != nil {
		// Don't wrap the error since it's informative enough as is.
		return err
	}

	start := r.start.Truncate(time.Minute)
	end := r.end.Truncate(time.Minute)

	switch {
	case start != r.start:
		return fmt.Errorf("start %s isn't rounded to minutes", r.start)
	case end != r.end:
		return fmt.Errorf("end %s isn't rounded to minutes", r.end)
	default:
		return nil
	}
}

// validateDayRanges validates each range in rs, returns a sorted copy, and
// ensures no two ranges overlap.  Empty input returns a nil slice.
func (w *Weekly) validateDayRanges(rs []dayRange) (sorted []dayRange, err error) {
	if len(rs) == 0 {
		return nil, nil
	}

	sorted = slices.Clone(rs)
	slices.SortFunc(sorted, func(a, b dayRange) int {
		return cmp.Compare(a.start, b.start)
	})

	for i, r := range sorted {
		if err = w.validate(r); err != nil {
			return nil, err
		}

		if i > 0 && sorted[i-1].end > r.start {
			return nil, fmt.Errorf(
				"bad day range: range %s-%s overlaps with %s-%s",
				sorted[i-1].start, sorted[i-1].end, r.start, r.end,
			)
		}
	}

	return sorted, nil
}

// newWeekly returns a weekly schedule with validated, sorted day ranges.
func newWeekly(locationName string, days [7][]dayRange) (w *Weekly, err error) {
	w = &Weekly{}
	w.location, err = time.LoadLocation(locationName)
	if err != nil {
		return nil, err
	}

	for i, rs := range days {
		var sorted []dayRange
		sorted, err = w.validateDayRanges(rs)
		if err != nil {
			return nil, fmt.Errorf("weekday %s: %w", time.Weekday(i), err)
		}

		w.days[i] = sorted
	}

	return w, nil
}

// type check
var _ json.Marshaler = (*Weekly)(nil)

// MarshalJSON implements the [json.Marshaler] interface for *Weekly.
func (w *Weekly) MarshalJSON() (data []byte, err error) {
	c := &weeklyConfigJSON{
		TimeZone:  w.location.String(),
		Sunday:    toDayRangesJSON(w.days[time.Sunday]),
		Monday:    toDayRangesJSON(w.days[time.Monday]),
		Tuesday:   toDayRangesJSON(w.days[time.Tuesday]),
		Wednesday: toDayRangesJSON(w.days[time.Wednesday]),
		Thursday:  toDayRangesJSON(w.days[time.Thursday]),
		Friday:    toDayRangesJSON(w.days[time.Friday]),
		Saturday:  toDayRangesJSON(w.days[time.Saturday]),
	}

	return json.Marshal(c)
}

// type check
var _ yaml.Marshaler = (*Weekly)(nil)

// MarshalYAML implements the [yaml.Marshaler] interface for *Weekly.
func (w *Weekly) MarshalYAML() (v any, err error) {
	return weeklyConfigYAML{
		TimeZone:  w.location.String(),
		Sunday:    toDayRangesYAML(w.days[time.Sunday]),
		Monday:    toDayRangesYAML(w.days[time.Monday]),
		Tuesday:   toDayRangesYAML(w.days[time.Tuesday]),
		Wednesday: toDayRangesYAML(w.days[time.Wednesday]),
		Thursday:  toDayRangesYAML(w.days[time.Thursday]),
		Friday:    toDayRangesYAML(w.days[time.Friday]),
		Saturday:  toDayRangesYAML(w.days[time.Saturday]),
	}, nil
}

// dayRange represents a single interval within a day.  The interval begins at
// start and ends before end.  That is, it contains a time point T if start <=
// T < end.
type dayRange struct {
	// start is an offset from the beginning of the day.  It must be greater
	// than or equal to zero and less than 24h.
	start time.Duration

	// end is an offset from the beginning of the day.  It must be greater than
	// or equal to zero and less than or equal to 24h.
	end time.Duration
}

// validate returns the day range validation errors, if any.
func (r dayRange) validate() (err error) {
	switch {
	case r == dayRange{}:
		return nil
	case r.start < 0:
		return fmt.Errorf("start %s is negative", r.start)
	case r.end < 0:
		return fmt.Errorf("end %s is negative", r.end)
	case r.start >= r.end:
		return fmt.Errorf("start %s is greater or equal to end %s", r.start, r.end)
	case r.start >= maxDayRange:
		return fmt.Errorf("start %s is greater or equal to %s", r.start, maxDayRange)
	case r.end > maxDayRange:
		return fmt.Errorf("end %s is greater than %s", r.end, maxDayRange)
	default:
		return nil
	}
}

// contains returns true if start <= offset < end, where offset is the time
// duration from the beginning of the day.
func (r *dayRange) contains(offset time.Duration) (ok bool) {
	return r.start <= offset && offset < r.end
}

// toDayRangesJSON converts a slice of day ranges to its JSON form.  It returns
// nil if rs is empty.
func toDayRangesJSON(rs []dayRange) (j dayRangesJSON) {
	if len(rs) == 0 {
		return nil
	}

	j = make(dayRangesJSON, len(rs))
	for i, r := range rs {
		j[i] = dayConfigJSON{
			Start: aghhttp.JSONDuration(r.start),
			End:   aghhttp.JSONDuration(r.end),
		}
	}

	return j
}

// toDayRangesYAML converts a slice of day ranges to its YAML form.  It returns
// nil if rs is empty.
func toDayRangesYAML(rs []dayRange) (y dayRangesYAML) {
	if len(rs) == 0 {
		return nil
	}

	y = make(dayRangesYAML, len(rs))
	for i, r := range rs {
		y[i] = dayConfigYAML{
			Start: timeutil.Duration(r.start),
			End:   timeutil.Duration(r.end),
		}
	}

	return y
}

// weeklyConfigJSON is the JSON configuration structure of Weekly.
type weeklyConfigJSON struct {
	// Days of the week.

	Sunday    dayRangesJSON `json:"sun,omitempty"`
	Monday    dayRangesJSON `json:"mon,omitempty"`
	Tuesday   dayRangesJSON `json:"tue,omitempty"`
	Wednesday dayRangesJSON `json:"wed,omitempty"`
	Thursday  dayRangesJSON `json:"thu,omitempty"`
	Friday    dayRangesJSON `json:"fri,omitempty"`
	Saturday  dayRangesJSON `json:"sat,omitempty"`

	// TimeZone is the local time zone.
	TimeZone string `json:"time_zone"`
}

// dayConfigJSON is the JSON configuration structure of dayRange.
type dayConfigJSON struct {
	Start aghhttp.JSONDuration `json:"start"`
	End   aghhttp.JSONDuration `json:"end"`
}

// dayRangesJSON accepts either a single object (legacy single-range form) or
// an array of objects.
type dayRangesJSON []dayConfigJSON

// type check
var _ json.Unmarshaler = (*dayRangesJSON)(nil)

// UnmarshalJSON implements the [json.Unmarshaler] interface for *dayRangesJSON.
func (d *dayRangesJSON) UnmarshalJSON(data []byte) (err error) {
	s := bytes.TrimSpace(data)
	if len(s) == 0 || bytes.Equal(s, []byte("null")) {
		*d = nil

		return nil
	}

	if s[0] == '[' {
		var arr []dayConfigJSON
		if err = json.Unmarshal(data, &arr); err != nil {
			return err
		}

		*d = arr

		return nil
	}

	var obj dayConfigJSON
	if err = json.Unmarshal(data, &obj); err != nil {
		return err
	}

	if (obj == dayConfigJSON{}) {
		*d = nil
	} else {
		*d = []dayConfigJSON{obj}
	}

	return nil
}

// toDayRanges converts JSON day ranges to their internal form.
func (d dayRangesJSON) toDayRanges() (rs []dayRange) {
	rs = make([]dayRange, 0, len(d))
	for _, conf := range d {
		r := dayRange{
			start: time.Duration(conf.Start),
			end:   time.Duration(conf.End),
		}
		if r != (dayRange{}) {
			rs = append(rs, r)
		}
	}

	return rs
}
