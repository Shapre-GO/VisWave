package helpers

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

func IsValidLength(str string, minLen, maxLen int) bool {
	// TrimSpace убирает случайные пробелы по краям, чтобы юзер не обманул валидацию пробелами
	trimmed := strings.TrimSpace(str)

	// RuneCountInString считает именно символы (руны), а не байты
	length := utf8.RuneCountInString(trimmed)

	return length >= minLen && length <= maxLen
}

// IsValidEmail проверяет корректность email-адреса по стандартам RFC 5322
func IsValidEmail(email string) bool {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return false
	}

	// Стандартный парсер из коробки Go, который используют в проде.
	// Он проверяет структуру: наличие @, допустимые символы, доменную часть.
	_, err := mail.ParseAddress(trimmed)
	return err == nil
}
