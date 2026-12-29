//go:build !windows

package i18n

// Fora do Windows o idioma do sistema vem só das variáveis de ambiente.
func systemLocale() string { return "" }
