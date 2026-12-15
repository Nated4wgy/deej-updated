package util

import (
	"fmt"
	"os"
	"path/filepath"
)

// InterfaceTheme returns an empty value on first use so the editor can
// migrate its old WebView preference. Only validated values enter the HTML.
func InterfaceTheme(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ".deej-theme"))
	if err == nil && (string(data) == "dark" || string(data) == "light") {
		return string(data)
	}
	return ""
}

func SaveInterfaceTheme(dir, theme string) error {
	if theme != "light" && theme != "dark" {
		return fmt.Errorf("invalid interface theme")
	}
	if InterfaceTheme(dir) == theme {
		return nil
	}
	return writePreference(dir, ".deej-theme", theme)
}

// Replace the preference only after the new file is closed successfully.
func writePreference(dir, name, value string) error {
	tmp, err := os.CreateTemp(dir, name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(value)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, name))
}
