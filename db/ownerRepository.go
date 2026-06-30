package db

import (
	"errors"

	"github.com/google/uuid"
)

type Owner struct {
	OwnerID   uuid.UUID `json:"ownerId" gorm:"primaryKey"`
	OwnerName string    `json:"ownerName"`
}

func GetOwners() ([]Owner, error) {
	var owners []Owner

	res := db.Model(&Owner{}).Find(&owners)
	if res.Error != nil {
		return nil, errors.New("error fetching owners")
	}

	return owners, nil
}
