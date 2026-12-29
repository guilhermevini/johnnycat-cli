//go:build !windows

package i18n

// Outside Windows the system language comes only from the environment variables.
func systemLocale() string { return "" }
