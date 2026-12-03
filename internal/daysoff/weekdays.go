package daysoff

import "time"

const isoDate = "2006-01-02"

// Weekdays returns the Mon–Fri dates from from to to (ISO strings, inclusive), in order.
// Returns nil if either date is malformed or to is before from.
func Weekdays(from, to string) []string {
	start, err := time.Parse(isoDate, from)
	if err != nil {
		return nil
	}
	end, err := time.Parse(isoDate, to)
	if err != nil {
		return nil
	}
	var days []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			days = append(days, d.Format(isoDate))
		}
	}
	return days
}
