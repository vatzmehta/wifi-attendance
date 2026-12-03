package config_test

import (
	"testing"

	"github.com/vatzmehta/wifi-attendance/internal/config"
)

func TestParseDateRange(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantFrom string
		wantTo   string
		wantRng  bool
		wantErr  bool
	}{
		{name: "single date", input: "05/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-05"},
		{name: "single date with spaces around", input: "  05/10/2026  ", wantFrom: "2026-10-05", wantTo: "2026-10-05"},
		{name: "range with spaced hyphen", input: "05/10/2026 - 09/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-09", wantRng: true},
		{name: "range with bare hyphen", input: "05/10/2026-09/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-09", wantRng: true},
		{name: "range with en dash", input: "05/10/2026 – 09/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-09", wantRng: true},
		{name: "range with em dash", input: "05/10/2026 — 09/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-09", wantRng: true},
		{name: "range with to", input: "05/10/2026 to 09/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-09", wantRng: true},
		{name: "range with upper-case TO", input: "05/10/2026 TO 09/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-09", wantRng: true},
		{name: "range across a month boundary", input: "28/09/2026 - 02/10/2026", wantFrom: "2026-09-28", wantTo: "2026-10-02", wantRng: true},
		{name: "range across a year boundary", input: "28/12/2026 - 08/01/2027", wantFrom: "2026-12-28", wantTo: "2027-01-08", wantRng: true},
		{name: "range of one day", input: "05/10/2026 - 05/10/2026", wantFrom: "2026-10-05", wantTo: "2026-10-05", wantRng: true},

		{name: "end before start", input: "09/10/2026 - 05/10/2026", wantErr: true},
		{name: "empty", input: "", wantErr: true},
		{name: "day out of range", input: "32/10/2026", wantErr: true},
		{name: "day without leading zero", input: "5/10/2026", wantErr: true},
		{name: "two-digit year", input: "05/10/26", wantErr: true},
		{name: "ISO format", input: "2026-10-05", wantErr: true},
		{name: "missing end date", input: "05/10/2026 -", wantErr: true},
		{name: "missing start date", input: "- 09/10/2026", wantErr: true},
		{name: "bad end date", input: "05/10/2026 - 31/11/2026", wantErr: true},
		{name: "three dates", input: "05/10/2026 - 07/10/2026 - 09/10/2026", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, isRange, err := config.ParseDateRange(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseDateRange(%q) = %q, %q, %t, nil; want an error", tt.input, from, to, isRange)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseDateRange(%q) returned error: %v", tt.input, err)
			}
			if from != tt.wantFrom || to != tt.wantTo || isRange != tt.wantRng {
				t.Errorf("ParseDateRange(%q) = %q, %q, %t; want %q, %q, %t",
					tt.input, from, to, isRange, tt.wantFrom, tt.wantTo, tt.wantRng)
			}
		})
	}
}
