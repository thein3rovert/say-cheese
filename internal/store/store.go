package store

import "github.com/thein3rovert/gallery/internal/model"

type Store interface {
	SavePhoto(photo *model.Photo) error
	GetPhotoByID(id string) (*model.Photo, error)
	UpdatePhoto(photo *model.Photo) error
	ListPhotos() ([]model.Photo, error)
	ListPhotosPage(limit, offset int) ([]model.Photo, int, error)
	DeletePhoto(id string) error
	SaveTag(name string) (int64, error)
	AddTagToPhoto(photoID string, tagID int64) error
	ReplacePhotoTags(photoID string, tagNames []string) ([]model.Tag, error)
	ListTags() ([]model.Tag, error)
	GetPhotoTags(photoID string) ([]model.Tag, error)
	SearchPhotos(query string) ([]model.Photo, error)
	GetPhotoByTag(tagName string) ([]model.Photo, error)
}
