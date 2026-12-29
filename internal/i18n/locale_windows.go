package i18n

import "syscall"

// No Windows as variáveis LANG e LC_* quase nunca existem: pergunta ao
// sistema o idioma da interface do usuário.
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
