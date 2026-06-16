package handler

import (
	"encoding/json"
	"errors"
	"image"
	"log"
	"mime/multipart"
	"net/http"
	domain "socialbiz3/internal/domain/error"

	_ "golang.org/x/image/webp"
)

var (
	ErrInvalidContentType  = errors.New("content-type must be application/json")
	ErrRequestBodyTooLarge = errors.New("request body too large")
	ErrInvalidJSON         = errors.New("invalid JSON format")
	ErrMultipleJSONObjects = errors.New("request body must contain only one JSON object")
)

// decodeJSONBody проверяет Content-Type, ограничивает размер, декодирует JSON.
// В случае ошибки автоматически отправляет ответ клиенту через writeJSONError.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, maxSizeKB int64, v interface{}) error {
	// Проверяем Content-Type
	if r.Header.Get("Content-Type") != "application/json" {
		WriteError(w, ErrInvalidContentType)
		return ErrInvalidContentType
	}

	// Ограничиваем размер тела (maxSizeKB Килобайт)
	r.Body = http.MaxBytesReader(w, r.Body, maxSizeKB<<10)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // Запрещаем неизвестные поля

	if err := dec.Decode(v); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			WriteError(w, ErrRequestBodyTooLarge)
			return ErrRequestBodyTooLarge
		}
		WriteError(w, ErrInvalidJSON)
		return ErrInvalidJSON
	}

	// Проверяем, что в теле только ОДИН JSON-объект
	if dec.More() {
		WriteError(w, ErrMultipleJSONObjects)
		return ErrMultipleJSONObjects
	}

	return nil
}

// writeJSONError отправляет JSON-ответ с ошибкой
func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// WriteJSONResponse отправляет успешный JSON-ответ
func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// WriteError парсит ошибку через MapError и вызывает writeJSONError
func WriteError(w http.ResponseWriter, err error) {
	status, message := MapError(err)
	log.Printf("❌ ERROR [%d]: %v", status, err)
	writeJSONError(w, message, status)
}

// MapError возвращает HTTP-статус и сообщение для клиента.
// Внутренние детали ошибок (500) не раскрываются.
func MapError(err error) (int, string) {
	switch {
	// 400 — некорректные входные данные
	case errors.Is(err, domain.ErrInvalidEmail),
		errors.Is(err, domain.ErrInvalidPassword),
		errors.Is(err, domain.ErrInvalidUserID),
		errors.Is(err, domain.ErrInvalidUrl),
		errors.Is(err, domain.ErrInvalidJSON),
		errors.Is(err, domain.ErrRepoLoginUsed),
		errors.Is(err, domain.ErrRepoEmailUsed),
		errors.Is(err, domain.ErrRepoNoAccess),
		errors.Is(err, domain.ErrRepoDuplicate),
		errors.Is(err, domain.ErrRepoUserNotOrgMember),
		errors.Is(err, ErrInvalidJSON),
		errors.Is(err, ErrMultipleJSONObjects),
		errors.Is(err, ErrNotAnImage),
		errors.Is(err, ErrNotWebP),
		errors.Is(err, ErrImageTooLarge),
		errors.Is(err, domain.ErrInvalidField),
		errors.Is(err, domain.ErrInvalidUsername),
		errors.Is(err, domain.ErrInvalidBio),
		errors.Is(err, ErrCannotOpenFile),
		errors.Is(err, ErrCannotDecodeImage),
		errors.Is(err, ErrImageTooWide),
		errors.Is(err, ErrInvalidAspectRatio),
		errors.Is(err, ErrInvalidContentType),
		errors.Is(err, domain.ErrInvalidParams),
		errors.Is(err, domain.ErrVoidStr),
		errors.Is(err, domain.ErrShortStr),
		errors.Is(err, domain.ErrLongStr),
		errors.Is(err, domain.ErrSpamStr),
		errors.Is(err, domain.ErrVoidCategory),
		errors.Is(err, domain.ErrTooManyCategory),
		errors.Is(err, domain.ErrShortCategory),
		errors.Is(err, domain.ErrLongCategory),
		errors.Is(err, ErrInvalidImageDimensions),
		errors.Is(err, domain.ErrNoRights),
		errors.Is(err, domain.ErrDetectedEmptyParam):
		return http.StatusBadRequest, err.Error()

	// 401 — проблемы с аутентификацией
	case errors.Is(err, domain.ErrInvalidCredentials),
		errors.Is(err, domain.ErrAccessTokenInvalid),
		errors.Is(err, domain.ErrAccessTokenExpired),
		errors.Is(err, domain.ErrRefreshTokenInvalid),
		errors.Is(err, domain.ErrRefreshTokenExpired):
		return http.StatusUnauthorized, err.Error()

	// 404 — сущность не найдена
	case errors.Is(err, domain.ErrRepoNotFound):
		return http.StatusNotFound, err.Error()

	// 413 — тело запроса слишком большое
	case errors.Is(err, ErrRequestBodyTooLarge):
		return http.StatusRequestEntityTooLarge, err.Error()

	// 415 — неподдерживаемый Content-Type
	case errors.Is(err, ErrInvalidContentType):
		return http.StatusUnsupportedMediaType, err.Error()

	// 500 — всё остальное
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

// parseMultipartForm парсит форму и возвращает файл и поля
func parseMultipartForm(r *http.Request, maxSizeKB int64, fileRequired bool) (multipart.File, *multipart.FileHeader, map[string]string, error) {
	if err := r.ParseMultipartForm(maxSizeKB); err != nil {
		return nil, nil, nil, err
	}

	file, header, err := r.FormFile("image")
	if err != nil && fileRequired {
		return nil, nil, nil, ErrNotAnImage
	}

	fields := make(map[string]string)
	for key, values := range r.Form {
		if key != "image" && len(values) > 0 {
			fields[key] = values[0]
		}
	}

	return file, header, fields, nil
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ РАБОТЫ С ИЗОБРАЖЕНИЯМИ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

var (
	ErrNotAnImage    = errors.New("file is not an image")
	ErrNotWebP       = errors.New("image must be WebP format")
	ErrImageTooLarge = errors.New("image size exceeds limit")
)

// Проверить что получили именно image.WebP и image_size < bit(maxSizeKB * 1024)
func ValidateWebP(fileHeader *multipart.FileHeader, maxSizeKB int64) error {
	// Переводим maxSizeKB в кол-во битов
	maxSizeBytes := maxSizeKB * 1024

	// Проверка размера
	if fileHeader.Size > maxSizeBytes {
		return ErrImageTooLarge
	}

	// Проверка Content-Type
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType != "image/webp" {
		return ErrNotWebP
	}

	// Дополнительная проверка: открываем файл и читаем первые байты (magic bytes)
	file, err := fileHeader.Open()
	if err != nil {
		return ErrNotAnImage
	}
	defer file.Close()

	// Читаем первые 12 байт для проверки WebP signature
	header := make([]byte, 12)
	_, err = file.Read(header)
	if err != nil {
		return ErrNotAnImage
	}

	// WebP signature: "RIFF" + размер + "WEBP"
	if string(header[0:4]) != "RIFF" || string(header[8:12]) != "WEBP" {
		return ErrNotWebP
	}

	return nil
}

// Проверка соотношения сторон и качества изображения
var (
	ErrCannotOpenFile     = errors.New("cannot open file")
	ErrCannotDecodeImage  = errors.New("cannot decode image")
	ErrImageTooWide       = errors.New("image width exceeds maximum")
	ErrInvalidAspectRatio = errors.New("invalid aspect ratio")
)

// Проверяет изображение на соотношение сторон и также его качество
//
//	Принимает:
//	1 - fileHeader
//	2 - targetW - Соотношение ширины к высоте
//	3 - targetH - Соотношение высоты к ширине
//	4 - maxWidthPx - Максимальное качество по ширине
func ValidateImageAspectRatioAndWidth(fileHeader *multipart.FileHeader, targetW, targetH, maxWidthPx int) error {
	file, err := fileHeader.Open()
	if err != nil {
		return ErrCannotOpenFile
	}
	defer file.Close()

	img, _, err := image.DecodeConfig(file)
	if err != nil {
		return ErrCannotDecodeImage
	}

	if img.Width > maxWidthPx {
		return ErrImageTooWide
	}

	// Вычисляем НОД для упрощения дроби
	w, h := img.Width, img.Height
	for h != 0 {
		w, h = h, w%h
	}
	gcd := w

	if img.Width/gcd != targetW || img.Height/gcd != targetH {
		return ErrInvalidAspectRatio
	}

	return nil
}

var (
	ErrInvalidImageDimensions = errors.New("The size does not match")
)

// ValidateImageDimensions проверяет изображение:
//   - minW — минимальная ширина в пикселях
//   - maxW — максимальная ширина в пикселях
//   - minRatioW/minRatioH — максимально широкое (горизонтальное) соотношение, например 16:5
//   - maxRatioW/maxRatioH — максимально узкое (вертикальное) соотношение, например 16:30
func ValidateImageDimensions(fileHeader *multipart.FileHeader, minW, maxW int, minRatioW, minRatioH int, maxRatioW, maxRatioH int) error {
	file, err := fileHeader.Open()
	if err != nil {
		return ErrCannotOpenFile
	}
	defer file.Close()

	img, _, err := image.DecodeConfig(file)
	if err != nil {
		return ErrCannotDecodeImage
	}

	w, h := img.Width, img.Height

	// Минимальная ширина
	if minW > 0 && w < minW {
		return ErrInvalidImageDimensions
	}

	// Максимальная ширина
	if maxW > 0 && w > maxW {
		return ErrInvalidImageDimensions
	}

	// Вычисляем НОД для упрощения дроби
	a, b := w, h
	for b != 0 {
		a, b = b, a%b
	}
	gcd := a
	rw, rh := w/gcd, h/gcd

	// Текущее соотношение как float
	currentRatio := float64(rw) / float64(rh)

	// Максимально широкое (горизонтальное) — 16:5 = 3.2
	minLimit := float64(minRatioW) / float64(minRatioH)

	// Максимально узкое (вертикальное) — 16:30 ≈ 0.53
	maxLimit := float64(maxRatioW) / float64(maxRatioH)

	// Не шире чем minLimit, не уже чем maxLimit
	if currentRatio > minLimit || currentRatio < maxLimit {
		return ErrInvalidImageDimensions
	}

	return nil
}
