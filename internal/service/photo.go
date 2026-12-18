package service

import (
	"github.com/thein3rovert/gallery/internal/model"
	"github.com/thein3rovert/gallery/internal/store"
)

// PhotoService sits between handlers and the store — business logic lives here.
type PhotoService struct {
	store store.Store
}

func NewPhotoService(s store.Store) *PhotoService {
	return &PhotoService{store: s}
}

func (svc *PhotoService) ListPhotos() ([]model.Photo, error) {
	return svc.store.ListPhotos()
}

func (svc *PhotoService) ListPhotosPage(limit, offset int) ([]model.Photo, int, error) {
	return svc.store.ListPhotosPage(limit, offset)
}

func (svc *PhotoService) GetPhoto(id string) (*model.Photo, error) {
	return svc.store.GetPhotoByID(id)
}

func (svc *PhotoService) SavePhoto(p *model.Photo) error {
	return svc.store.SavePhoto(p)
}

func (svc *PhotoService) UpdatePhoto(p *model.Photo) error {
	return svc.store.UpdatePhoto(p)
}

func (svc *PhotoService) AddTags(photoID string, tagNames []string) error {
	for _, name := range tagNames {
		if name == "" {
			continue
		}
		tagID, err := svc.store.SaveTag(name)
		if err != nil {
			return err
		}
		if err := svc.store.AddTagToPhoto(photoID, tagID); err != nil {
			return err
		}
	}
	return nil
}

func (svc *PhotoService) ListTags() ([]model.Tag, error) {
	return svc.store.ListTags()
}

func (svc *PhotoService) ReplaceTags(photoID string, tagNames []string) ([]model.Tag, error) {
	return svc.store.ReplacePhotoTags(photoID, tagNames)
}

func (svc *PhotoService) Search(query string) ([]model.Photo, error) {
	if query == "" {
		return svc.store.ListPhotos()
	}
	return svc.store.SearchPhotos(query)
}

func (svc *PhotoService) GetByTag(tagName string) ([]model.Photo, error) {
	return svc.store.GetPhotoByTag(tagName)
}

func (svc *PhotoService) DeletePhoto(id string) error {
	return svc.store.DeletePhoto(id)
}
