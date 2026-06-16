package service

import (
	"log"
	"regexp"
	domain "socialbiz3/internal/domain/error"
	"strings"
	"unicode"
	"unicode/utf8"
)

// checkStrLen - Проверяет соответсвие строк размерности и делает базовую проверку на спам (посредством удаления пробельных)
//
//	> ЖЕЛАТЕЛЬНО: Потом добавить временный бан, если вернули ошибку по спаму
func checkStrLen(str string, minLen, maxLen int) error {
	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾//|
	//________________ БАЗОВАЯ ПРОВЕРКА ______________///|

	if str == "" {
		return domain.ErrVoidStr
	}

	utf8Str := utf8.RuneCountInString(str)
	log.Print(utf8Str)

	if utf8Str < minLen {
		return domain.ErrShortStr
	}
	if utf8Str > maxLen {
		return domain.ErrLongStr
	}

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾//|
	//_________________ STR FORMATTING _______________///|

	// -- Форматирование мне нужно только для одного. Так как я не хочу ограничивать пользователей в том как им писать контент,
	// то в таком случае делаю проверку на предмет того что у нас хотя бы больше половины текста это не пробелы,
	// ибо иначе это лютый спам, сразу останавливаем попытку постить мусорный контент.

	// 1 - Удаление пробельных по краям
	newStr := strings.TrimSpace(str)
	// 2 - Удаление любых множеств пробельных "  " = " "
	newStr = regexp.MustCompile(`\s+`).ReplaceAllString(newStr, " ")
	// 3 - Спам тест
	if utf8Str/2 >= utf8.RuneCountInString(newStr) {
		return domain.ErrSpamStr
	}
	return nil
}

// checkCategory валидирует и очищает список категорий.
//
//	Правила обработки:
//	 1. Пустой входной слайс - ошибка.
//	 2. Максимум 3 категории.
//	 3. Перевод в нижний регистр.
//	 4. Пробелы и табуляции → "_", всё кроме букв, цифр и "_" удаляется.
//	 5. Повторяющиеся "_" схлопываются, крайние убираются.
//	 6. Пустые после очистки строки пропускаются.
//	 7. Если в итоге не осталось ни одной категории - ошибка.
//	 8. Каждая категория макс 30 символов.
//
//	RETURN() Возвращает очищенный слайс строк и ошибку.
func checkCategory(categories []string) ([]string, error) {
	// 1 - Проверка на пустой слайс
	if len(categories) == 0 {
		return nil, domain.ErrVoidCategory
	}
	// 2 - Проверка на превышение лимита категорий
	if len(categories) > 3 {
		return nil, domain.ErrTooManyCategory
	}

	cleanedCategories := make([]string, 0, len(categories))

	for _, cat := range categories {
		// 3 - Перевод в нижний регистр
		cat = strings.ToLower(cat)

		// 4 - Замена пробелов и табуляций на _, удаление остального мусора
		cleaned := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
				return r
			}
			if r == ' ' || r == '\t' {
				return '_'
			}
			return -1
		}, cat)

		// 5 - Схлопывание повторяющихся _
		cleaned = strings.Join(strings.FieldsFunc(cleaned, func(r rune) bool {
			return r == '_'
		}), "_")

		// 6 - Убираем крайние _
		cleaned = strings.Trim(cleaned, "_")

		// 7 - Пропускаем пустые строки
		if utf8.RuneCountInString(cleaned) == 0 {
			continue
		}

		// 8 - Проверка длины очищенной строки
		if utf8.RuneCountInString(cleaned) > 30 {
			return nil, domain.ErrLongCategory
		}

		cleanedCategories = append(cleanedCategories, cleaned)
	}

	// 9 - Если после фильтрации ничего не осталось
	if len(cleanedCategories) == 0 {
		return nil, domain.ErrVoidCategory
	}

	return cleanedCategories, nil
}
