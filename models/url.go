package models

import "gorm.io/gorm"

type URL struct {
	gorm.Model
	Code        string `json:"code" gorm:"uniqueIndex;not null"`
	OriginalURL string `json:"original_url" gorm:"not null"`
	Clicks      int64  `json:"clicks" gorm:"default:0"`
}
