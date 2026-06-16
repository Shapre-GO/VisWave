package webutil

import (
	"errors"
	"net/http"
	"strings"

	"viswaveru/internal/cloud" // Твой пакет облака
)

// Глобальная переменная внутри пакета (скрыта от внешнего мира)
var storage *cloud.Storage

// InitS3Uploader один раз вызывается в main.go, чтобы закинуть сюда ссылку на S3
func InitS3Uploader(s *cloud.Storage) {
	storage = s
}

// UploadWebPGalleryToS3 снова обычная функция! Никаких h.cloud в аргументах.
func UploadWebPGalleryToS3(
	w http.ResponseWriter,
	r *http.Request,
	fileKey string,
) ([]string, error) {

	// Проверяем, не забыли ли мы вызвать Init в main.go
	if storage == nil {
		return nil, errors.New("webutil: S3 storage is not initialized, call InitS3Uploader first")
	}

	// 1. ПРОВЕРКА: А прислал ли вообще клиент multipart-форму?
	if r.Header.Get("Content-Type") == "" || !strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
		return nil, nil
	}

	// 2. Вызываем твой парсер WebP
	_, headers, err := ReadWebPGallery(w, r, fileKey)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) || err.Error() == "http: no such file" {
			return nil, nil
		}
		return nil, err
	}

	if len(headers) == 0 {
		return nil, nil
	}

	filesKeys := make([]string, 0, len(headers))

	// 3. Поочередная заливка в S3 через глобальный storage
	for _, fh := range headers {
		file, err := fh.Open()
		if err != nil {
			return nil, err
		}

		// Используем глобальную переменную пакета
		key, err := storage.UploadPrivate(r.Context(), file, fh)
		file.Close()

		if err != nil {
			return nil, err
		}

		filesKeys = append(filesKeys, key)
	}

	return filesKeys, nil
}
