package main

import (
	"testing"

	"github.com/vatzmehta/wifi-attendance/internal/daysoff"
	"github.com/vatzmehta/wifi-attendance/internal/policy"
)

func TestPrettySpan(t *testing.T) {
	tests := []struct {
		name  string
		start string
		end   string
		want  string
	}{
		{name: "several days", start: "2026-10-05", end: "2026-10-09", want: "Mon 05 Oct 2026 to Fri 09 Oct 2026"},
		{name: "one day", start: "2026-10-05", end: "2026-10-05", want: "Mon 05 Oct 2026"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := prettySpan(tt.start, tt.end); got != tt.want {
				t.Errorf("prettySpan(%q, %q) = %q; want %q", tt.start, tt.end, got, tt.want)
			}
		})
	}
}

func TestUnchangedNote(t *testing.T) {
	tests := []struct {
		name    string
		kind    policy.OffKind
		already int
		kept    int
		want    string
	}{
		{name: "nothing marked in the range", kind: policy.Leave, want: ""},
		{name: "leave over days already on leave", kind: policy.Leave, already: 3, want: "3 already marked as leave"},
		{name: "leave over a holiday", kind: policy.Leave, kept: 1, want: "1 already marked as holiday"},
		{name: "holiday over a leave", kind: policy.Holiday, kept: 2, want: "2 already marked as leave"},
		{
			name: "leave over both kinds", kind: policy.Leave, already: 3, kept: 1,
			want: "3 already marked as leave, 1 already marked as holiday",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := unchangedNote(tt.kind, tt.already, tt.kept); got != tt.want {
				t.Errorf("unchangedNote(%q, %d, %d) = %q; want %q", tt.kind, tt.already, tt.kept, got, tt.want)
			}
		})
	}
}

func TestRemovalSummary(t *testing.T) {
	holiday := daysoff.Entry{Date: "2026-12-25", Kind: policy.Holiday}
	leave := daysoff.Entry{Date: "2026-12-24", Kind: policy.Leave}
	tests := []struct {
		name    string
		entries []daysoff.Entry
		want    string
	}{
		{name: "one leave", entries: []daysoff.Entry{leave}, want: "1 leave"},
		{name: "several leaves", entries: []daysoff.Entry{leave, leave, leave}, want: "3 leaves"},
		{name: "one holiday", entries: []daysoff.Entry{holiday}, want: "1 holiday"},
		{name: "several holidays", entries: []daysoff.Entry{holiday, holiday}, want: "2 holidays"},
		{name: "both kinds", entries: []daysoff.Entry{leave, holiday, leave}, want: "1 holiday and 2 leaves"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removalSummary(tt.entries); got != tt.want {
				t.Errorf("removalSummary(%v) = %q; want %q", tt.entries, got, tt.want)
			}
		})
	}
}
