package i18n

import "syscall"

// On Windows the LANG and LC_* variables almost never exist: ask the system
// for the user interface language.
func systemLocale() string {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	if proc.Find() != nil {
		return ""
	}
	langID, _, _ := proc.Call()
	const primaryMask, portuguese = 0x3ff, 0x16
	if langID&primaryMask == portuguese {
		return "pt"
	}
	return ""
}
