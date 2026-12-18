package model

import "time"

type Photo struct {
	ID            string    `json:"id"`
	Filename      string    `json:"filename"`
	Path          string    `json:"path"`
	ThumbnailPath string    `json:"thumbnail_path"`
	PreviewPath   string    `json:"preview_path"`
	BlurDataURL   string    `json:"blur_data_url"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	Caption       string    `json:"caption"`
	Description   string    `json:"description"`
	Camera        string    `json:"camera"`
	Lens          string    `json:"lens"`
	Aperture      string    `json:"aperture"`
	ShutterSpeed  string    `json:"shutter_speed"`
	ISO           string    `json:"iso"`
	Location      string    `json:"location"`
	DateTaken     string    `json:"date_taken"`
	Tags          []Tag     `json:"tags"`
	CreatedAt     time.Time `json:"created_at"`
}
