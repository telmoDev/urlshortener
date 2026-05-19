package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/telmoDev/urlshortener/config"
	"github.com/telmoDev/urlshortener/models"
	"gorm.io/gorm"
)

const cacheTTL = 24 * time.Hour

// GenerateCode crea un codigo aleatorio de 6 caracteres url-safe
func GenerateCode() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b)[:6], nil
}

// Shorten guarda la url en postgres y cachea en redis
func Shorten(originalURL string) (*models.URL, error) {
	var existing models.URL
	result := config.DB.Where("original_url = ?", originalURL).First(&existing)
	if result.Error == nil {
		return &existing, nil
	}

	var code string
	for {
		var err error
		code, err = GenerateCode()
		if err != nil {
			return nil, err
		}

		var count int64
		config.DB.Model(&models.URL{}).Where("code = ?", code).Count(&count)
		if count == 0 {
			break
		}
	}

	url := models.URL{
		Code:        code,
		OriginalURL: originalURL,
	}

	if err := config.DB.Create(&url).Error; err != nil {
		return nil, err
	}

	// cachear inmediatamente para el primer redirect
	ctx := context.Background()
	config.Redis.Set(ctx, "url:"+code, originalURL, cacheTTL)

	return &url, nil
}

// Resolve busca primero en redis, luego en postgres
func Resolve(code string) (string, error) {
	ctx := context.Background()

	cached, err := config.Redis.Get(ctx, "url:"+code).Result()
	if err == nil {
		go func() {
			config.DB.Model(&models.URL{}).Where("code = ?", code).UpdateColumn("clicks", gorm.Expr("clicks + 1"))
		}()
		return cached, nil
	}

	var url models.URL
	result := config.DB.Where("code = ?", code).First(&url)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return "", errors.New("not found")
	}

	if result.Error != nil {
		return "", result.Error
	}

	// guardar en cache para la proxima visita
	config.Redis.Set(ctx, "url:"+code, url.OriginalURL, cacheTTL)

	config.DB.Model(&url).UpdateColumn("clicks", gorm.Expr("clicks + 1"))

	return url.OriginalURL, nil
}

// Stats devuelve información de la url
func Stats(code string) (*models.URL, error) {
	var url models.URL
	result := config.DB.Where("code = ?", code).First(&url)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, errors.New("not found")
	}

	return &url, nil
}

// Delete eliminar de postgres e invalida el cache
func Delete(code string) error {
	result := config.DB.Where("code = ?", code).Delete(&models.URL{})
	if result.RowsAffected == 0 {
		return errors.New("not found")
	}

	config.Redis.Del(context.Background(), "url:"+code)
	return nil
}
