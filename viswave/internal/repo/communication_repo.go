package repo

import (
	"visvawe/internal/model"
)

type CommunicationRepo struct{}

func NewCommunicationRepo() *CommunicationRepo {
	return &CommunicationRepo{}
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ЧАТА @@@ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ МЕТОДЫ ЧАТА @@@ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

func privateFilesModelToArray(files []model.CreatePrivateFile) ([]string, []string, []int64, []string) {
	titles := make([]string, len(files))
	urls := make([]string, len(files))
	sizes := make([]int64, len(files))
	extensions := make([]string, len(files))

	for i, file := range files {
		titles[i] = file.Title
		urls[i] = file.Key
		sizes[i] = file.Size
		extensions[i] = file.Extension
	}

	return titles, urls, sizes, extensions
}

func filesModelToArray(files []model.CreatePublicFile) ([]string, []string, []int64, []string) {
	titles := make([]string, len(files))
	urls := make([]string, len(files))
	sizes := make([]int64, len(files))
	extensions := make([]string, len(files))

	for i, file := range files {
		titles[i] = *file.Title
		urls[i] = file.URL
		sizes[i] = *file.Size
		extensions[i] = *file.Extension
	}

	return titles, urls, sizes, extensions
}
