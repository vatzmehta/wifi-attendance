package daysoff_test

import (
	"reflect"
	"testing"

	"github.com/vatzmehta/wifi-attendance/internal/daysoff"
	"github.com/vatzmehta/wifi-attendance/internal/policy"
)

// October 2026: the 1st is a Thursday, so the 3rd and 4th are a weekend.

func TestWeekdays(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want []string
	}{
		{
			name: "Monday to Friday",
			from: "2026-10-05", to: "2026-10-09",
			want: []string{"2026-10-05", "2026-10-06", "2026-10-07", "2026-10-08", "2026-10-09"},
		},
		{
			name: "range spanning a weekend skips Saturday and Sunday",
			from: "2026-10-02", to: "2026-10-05",
			want: []string{"2026-10-02", "2026-10-05"},
		},
		{
			name: "weekend only",
			from: "2026-10-03", to: "2026-10-04",
			want: nil,
		},
		{
			name: "single weekday",
			from: "2026-10-07", to: "2026-10-07",
			want: []string{"2026-10-07"},
		},
		{
			name: "range across a month boundary",
			from: "2026-09-29", to: "2026-10-02",
			want: []string{"2026-09-29", "2026-09-30", "2026-10-01", "2026-10-02"},
		},
		{
			name: "range across a year boundary",
			from: "2026-12-31", to: "2027-01-04",
			want: []string{"2026-12-31", "2027-01-01", "2027-01-04"},
		},
		{
			name: "end before start",
			from: "2026-10-09", to: "2026-10-05",
			want: nil,
		},
		{
			name: "malformed start",
			from: "05/10/2026", to: "2026-10-09",
			want: nil,
		},
		{
			name: "malformed end",
			from: "2026-10-05", to: "",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := daysoff.Weekdays(tt.from, tt.to)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Weekdays(%q, %q) = %v; want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

// December 2026: the 21st is a Monday and the 25th a Friday.

func TestRangeToMark(t *testing.T) {
	tests := []struct {
		name        string
		holidays    []string
		leaves      []string
		kind        policy.OffKind
		from        string
		to          string
		wantDates   []string
		wantAlready int
		wantKept    int
	}{
		{
			name: "nothing marked yet",
			kind: policy.Leave,
			from: "2026-12-21", to: "2026-12-25",
			wantDates: []string{"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25"},
		},
		{
			name:     "leave range keeps a holiday inside it",
			holidays: []string{"2026-12-25"},
			kind:     policy.Leave,
			from:     "2026-12-21", to: "2026-12-31",
			wantDates: []string{
				"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24",
				"2026-12-28", "2026-12-29", "2026-12-30", "2026-12-31",
			},
			wantKept: 1,
		},
		{
			name:   "holiday range keeps a leave inside it",
			leaves: []string{"2026-12-24"},
			kind:   policy.Holiday,
			from:   "2026-12-21", to: "2026-12-25",
			wantDates: []string{"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-25"},
			wantKept:  1,
		},
		{
			name:   "dates already marked as the same kind are skipped and counted as already",
			leaves: []string{"2026-12-22"},
			kind:   policy.Leave,
			from:   "2026-12-21", to: "2026-12-23",
			wantDates:   []string{"2026-12-21", "2026-12-23"},
			wantAlready: 1,
		},
		{
			name:     "a range with both kinds already inside it",
			holidays: []string{"2026-12-25"},
			leaves:   []string{"2026-12-21", "2026-12-22"},
			kind:     policy.Leave,
			from:     "2026-12-21", to: "2026-12-25",
			wantDates:   []string{"2026-12-23", "2026-12-24"},
			wantAlready: 2,
			wantKept:    1,
		},
		{
			name:   "every weekday already marked as the same kind",
			leaves: []string{"2026-12-24", "2026-12-25"},
			kind:   policy.Leave,
			from:   "2026-12-24", to: "2026-12-27",
			wantDates:   nil,
			wantAlready: 2,
		},
		{
			name:     "every weekday already marked as the other kind",
			holidays: []string{"2026-12-24", "2026-12-25"},
			kind:     policy.Leave,
			from:     "2026-12-24", to: "2026-12-27",
			wantDates: nil,
			wantKept:  2,
		},
		{
			name: "weekend only",
			kind: policy.Leave,
			from: "2026-12-26", to: "2026-12-27",
			wantDates: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &daysoff.Store{Holidays: tt.holidays, Leaves: tt.leaves}
			dates, already, kept := s.RangeToMark(tt.kind, tt.from, tt.to)
			if !reflect.DeepEqual(dates, tt.wantDates) || already != tt.wantAlready || kept != tt.wantKept {
				t.Errorf("RangeToMark(%q, %q, %q) = %v, %d, %d; want %v, %d, %d",
					tt.kind, tt.from, tt.to, dates, already, kept, tt.wantDates, tt.wantAlready, tt.wantKept)
			}
			if !reflect.DeepEqual(s.Holidays, tt.holidays) || !reflect.DeepEqual(s.Leaves, tt.leaves) {
				t.Errorf("RangeToMark changed the store: holidays %v, leaves %v", s.Holidays, s.Leaves)
			}
		})
	}
}
