package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Config holds app configuration persisted to disk.
type Config struct {
	OfficeSSID    string `json:"office_ssid"`
	OfficeGateway string `json:"office_gateway"`
}

// ErrNotConfigured is returned when no config file exists yet.
var ErrNotConfigured = errors.New("wifi-attendance: no office SSID configured")

// Load reads config from ~/Library/Application Support/wifi-attendance/config.json.
func Load() (*Config, error) {
	dir, err := appSupportDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "config.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotConfigured
	}
	if err != nil {
		return nil, fmt.Errorf("config: read: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: parse: %w", err)
	}
	if cfg.OfficeSSID == "" {
		return nil, ErrNotConfigured
	}
	return &cfg, nil
}

// Save writes config atomically to disk.
func Save(c *Config) error {
	dir, err := appSupportDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("config: mkdir: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("config: marshal: %w", err)
	}
	path := filepath.Join(dir, "config.json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("config: write tmp: %w", err)
	}
	return os.Rename(tmp, path)
}

// PromptSSID opens an osascript dialog asking the user to enter their office WiFi SSID.
func PromptSSID() (string, error) {
	script := `display dialog "Enter your office WiFi network name (SSID):" ` +
		`default answer "" with title "WiFi Attendance Setup" ` +
		`buttons {"Cancel", "OK"} default button "OK"`
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return "", fmt.Errorf("config: prompt cancelled or failed: %w", err)
	}
	// Output: "button returned:OK, text returned:MySSID\n"
	result := strings.TrimSpace(string(out))
	_, after, found := strings.Cut(result, "text returned:")
	if !found {
		return "", fmt.Errorf("config: unexpected osascript output: %s", result)
	}
	ssid := strings.TrimSpace(after)
	if ssid == "" {
		return "", fmt.Errorf("config: empty SSID entered")
	}
	return ssid, nil
}

// PromptDate opens an osascript dialog asking for a date in DD/MM/YYYY format.
// Returns the date as a YYYY-MM-DD string on success.
func PromptDate(defaultDate string) (string, error) {
	return PromptDateWith("Enter date to mark as attended (DD/MM/YYYY):", "Mark Attendance", "Mark", defaultDate)
}

// PromptDateWith opens an osascript dialog asking for a date in DD/MM/YYYY format,
// with the given message, window title and confirm-button label.
// Returns the date as a YYYY-MM-DD string on success.
func PromptDateWith(message, title, button, defaultDate string) (string, error) {
	input, err := PromptText(message, title, button, defaultDate)
	if err != nil {
		return "", err
	}
	return parseDate(input)
}

// PromptText opens an osascript dialog with a text field, using the given message,
// window title, confirm-button label and prefilled answer.
// Returns the trimmed answer, or an error if the user cancels.
func PromptText(message, title, button, defaultAnswer string) (string, error) {
	script := fmt.Sprintf(
		`display dialog %q default answer %q with title %q buttons {"Cancel", %q} default button %q`,
		message, defaultAnswer, title, button, button,
	)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return "", fmt.Errorf("config: prompt cancelled: %w", err)
	}
	_, after, found := strings.Cut(strings.TrimSpace(string(out)), "text returned:")
	if !found {
		return "", fmt.Errorf("config: unexpected osascript output: %s", string(out))
	}
	return strings.TrimSpace(after), nil
}

// ParseDateRange parses either a single date ("DD/MM/YYYY") or a range
// ("DD/MM/YYYY - DD/MM/YYYY"; an en dash, em dash or the word "to" also separate).
// Returns both ends as YYYY-MM-DD strings; a single date returns from == to.
// isRange reports whether a range was typed, so that a one-day range
// ("05/10/2026 - 05/10/2026") can be told apart from a single date.
// The end of a range must not be before its start.
func ParseDateRange(input string) (from, to string, isRange bool, err error) {
	normalized := strings.NewReplacer("–", "-", "—", "-", " to ", "-").Replace(strings.ToLower(input))
	start, end, cut := strings.Cut(normalized, "-")
	if from, err = parseDate(start); err != nil {
		return "", "", false, err
	}
	if !cut {
		return from, from, false, nil
	}
	if to, err = parseDate(end); err != nil {
		return "", "", false, err
	}
	if to < from {
		return "", "", false, fmt.Errorf("config: end date %s is before start date %s", to, from)
	}
	return from, to, true, nil
}

// parseDate converts a DD/MM/YYYY date to a YYYY-MM-DD string.
func parseDate(input string) (string, error) {
	input = strings.TrimSpace(input)
	t, err := time.Parse("02/01/2006", input)
	if err != nil {
		return "", fmt.Errorf("config: invalid date %q — use DD/MM/YYYY", input)
	}
	return t.Format("2006-01-02"), nil
}

// PromptConfirm opens an osascript dialog with Cancel and the given confirm button.
// Returns true only if the user pressed the confirm button.
func PromptConfirm(message, button string) bool {
	script := fmt.Sprintf(
		`display dialog %q with title "WiFi Attendance" buttons {"Cancel", %q} default button %q`,
		message, button, button,
	)
	return exec.Command("osascript", "-e", script).Run() == nil
}

// ShowAlert opens an osascript dialog showing message with a single OK button.
func ShowAlert(message string) {
	script := fmt.Sprintf(
		`display dialog %q with title "WiFi Attendance" buttons {"OK"} default button "OK" with icon stop`,
		message,
	)
	_ = exec.Command("osascript", "-e", script).Run()
}

func appSupportDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("config: home dir: %w", err)
	}
	return filepath.Join(home, "Library", "Application Support", "wifi-attendance"), nil
}
