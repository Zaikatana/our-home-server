package db

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Config struct {
	ConfigID   uuid.UUID      `json:"configId" gorm:"primaryKey"`
	ConfigJson datatypes.JSON `json:"configJson"`
	CreatedAt  time.Time      `json:"createdAt"`
}

func GetLatestConfig() (*Config, error) {
	var config Config

	res := db.Order("created_at desc").First(&config)
	if res.Error != nil {
		return nil, errors.New("error fetching latest config")
	}

	return &config, nil
}

func AddConfig(config *Config) (*Config, error) {
	config.ConfigID = uuid.New()
	config.CreatedAt = time.Now().UTC()

	res := db.Create(config)
	if res.Error != nil {
		return nil, res.Error
	}

	return config, nil
}
