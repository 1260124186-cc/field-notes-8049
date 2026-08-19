package config

import "os"

func Bool(name string, fallback bool) bool {
	value, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	return value == "1" || value == "true" || value == "TRUE"
}
func String(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
func Int(name string, fallback int) int {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	total := 0
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return fallback
		}
		total = total*10 + int(digit-'0')
	}
	return total
}
func RuntimeName() string { return String("FIELD_NOTES_RUNTIME", "local") }
func DebugEnabled() bool  { return Bool("FIELD_NOTES_DEBUG", false) }
