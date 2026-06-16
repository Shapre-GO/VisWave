package webutil

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
)

// Магические числа для формата WebP. Любой валидный WebP файл в первых 12 байтах
// обязательно содержит сигнатуру "RIFF" и "WEBP".
var (
	webpRIFF = []byte("RIFF")
	webpWEBP = []byte("WEBP")
)

// AdvanceParseMultipartForm — единый движок для чтения multipart/form-data.
// Он возвращает слайс файлов и слайс их заголовков.
func AdvanceParseMultipartForm(
	w http.ResponseWriter,
	r *http.Request,
	fileKey string, // Ключ формы (например, "avatar" или "gallery")
	maxMemoryMB int64, // Максимальный размер всего запроса в МБ
	expectedFilesCount int, // Сколько максимум файлов мы ожидаем (например, 1 или 5)
	onlyWebP bool, // Флаг проверки строго на формат WebP по сигнатуре
) ([]multipart.File, []*multipart.FileHeader, error) {

	// 1. Ограничиваем размер всего тела запроса на подлете
	maxSizeBytes := (1024 * 1024) * maxMemoryMB
	r.Body = http.MaxBytesReader(w, r.Body, maxSizeBytes)

	// 2. Парсим форму в рамках выделенной памяти
	if err := r.ParseMultipartForm(maxSizeBytes); err != nil {
		if err.Error() == "http: request body too large" {
			return nil, nil, errors.New("request body is too large")
		}
		return nil, nil, err
	}

	// Если форма пустая или этого ключа нет — возвращаем пустые слайсы (файлы необязательны)
	if r.MultipartForm == nil || r.MultipartForm.File == nil {
		return nil, nil, nil
	}

	headers := r.MultipartForm.File[fileKey]
	if len(headers) == 0 {
		return nil, nil, nil
	}

	// 3. ПРОВЕРКА: Не прислал ли клиент файлов больше, чем мы ждем?
	if len(headers) > expectedFilesCount {
		return nil, nil, errors.New("too many files uploaded")
	}

	files := make([]multipart.File, 0, len(headers))

	// 4. Цикл обработки и валидации каждого файла
	for _, header := range headers {
		file, err := header.Open()
		if err != nil {
			// Если на каком-то файле споткнулись — закрываем уже открытые
			for _, f := range files {
				f.Close()
			}
			return nil, nil, err
		}

		// 5. ПРОВЕРКА НА МАГИЧЕСКИЕ ЧИСЛА (Если включен флаг onlyWebP)
		if onlyWebP {
			// Читаем первые 12 байт файла (RIFF занимает 4 байта, длина 4 байта, WEBP занимает 4 байта)
			buffer := make([]byte, 12)
			_, err := io.ReadFull(file, buffer)

			// Сбрасываем указатель чтения файла обратно на начало (0 байт),
			// иначе S3 загрузит файл без первых 12 байт и картинка сломается!
			_, _ = file.Seek(0, io.SeekStart)

			if err != nil {
				file.Close()
				for _, f := range files {
					f.Close()
				}
				return nil, nil, errors.New("failed to read file signature")
			}

			// Проверяем "RIFF" в начале и "WEBP" в конце 12-байтного заголовка
			if string(buffer[0:4]) != string(webpRIFF) || string(buffer[8:12]) != string(webpWEBP) {
				file.Close()
				for _, f := range files {
					f.Close()
				}
				return nil, nil, errors.New("file format is not valid WebP")
			}
		}

		files = append(files, file)
	}

	return files, headers, nil
}

// ReadSingleWebPAvatar — для одиночной аватарки. Ждет строго 1 файл и строго WebP. Лимит 2МБ.
func ReadSingleWebPAvatar(w http.ResponseWriter, r *http.Request, key string) (multipart.File, *multipart.FileHeader, error) {
	files, headers, err := AdvanceParseMultipartForm(w, r, key, 2, 1, true)
	if err != nil {
		return nil, nil, err
	}
	if len(files) == 0 {
		return nil, nil, nil // Файл не передали, это нормально
	}
	// Возвращаем самый первый (и единственный) файл и его заголовок
	return files[0], headers[0], nil
}

// ReadWebPGallery — для загрузки пачки фото (например, до 5 штук в блог/чат). Лимит 15МБ.
func ReadWebPGallery(w http.ResponseWriter, r *http.Request, key string) ([]multipart.File, []*multipart.FileHeader, error) {
	return AdvanceParseMultipartForm(w, r, key, 15, 5, true)
}
