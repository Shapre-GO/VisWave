package webutil

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// Что-то типо единого движка, общая функция к которой уже обращаются остальные функции
func аdvanceReadJSON(w http.ResponseWriter, r *http.Request, data any, maxSizeMB int64) error {
	// 1 - Максимальный размер запроса клиента в БИТАХ
	maxSizeBytes := int64(1024*1024) * maxSizeMB
	r.Body = http.MaxBytesReader(w, r.Body, maxSizeBytes)

	// 2 - Создаём объект декодера для чтения
	decode := json.NewDecoder(r.Body)
	// 3 - Включаем защиту от мусора, если пришли строки которых нет в модели
	decode.DisallowUnknownFields()

	// 4 - Парсим JSON в нужную структуру
	if err := decode.Decode(data); err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError

		switch {
		case errors.As(err, &syntaxError):
			return errors.New("not correct JSON syntax")
		case errors.As(err, &unmarshalTypeError):
			return errors.New("not correct data types")
		// Пустое тело запроса
		case errors.Is(err, io.EOF):
			return errors.New("null body")
		// Превышен выставленный лимит запроса
		case err.Error() == "http: request body to large":
			return errors.New("body is to large")
		default:
			return err
		}
	}

	// 5 - Проверка на склейки запросов
	err := decode.Decode(&struct{}{})

	if !errors.Is(err, io.EOF) {
		return errors.New("body can contain only one json object")
	}

	return nil
}

// Для мелких запросов с весом не более 1мб
func LittleReadJson(w http.ResponseWriter, r *http.Request, data any) error {
	return аdvanceReadJSON(w, r, data, 1)
}
