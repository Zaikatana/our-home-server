package db

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransactionOwner struct {
	TransactionID uuid.UUID `json:"transactionId" gorm:"primaryKey"`
	OwnerID       uuid.UUID `json:"ownerId" gorm:"primaryKey"`
}

func GetOwnersByTransaction(transactionId uuid.UUID) ([]Owner, error) {
	var owners []Owner

	res := db.Model(&Owner{}).
		Joins("JOIN transaction_owners ON transaction_owners.owner_id = owners.owner_id").
		Where("transaction_owners.transaction_id = ?", transactionId).
		Find(&owners)
	if res.Error != nil {
		return nil, errors.New("error fetching owners for transaction")
	}

	return owners, nil
}

func SetTransactionOwners(transactionId uuid.UUID, ownerIds []uuid.UUID) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("transaction_id = ?", transactionId).Delete(&TransactionOwner{}).Error; err != nil {
			return errors.New("error clearing transaction owners")
		}

		if len(ownerIds) == 0 {
			return nil
		}

		links := make([]TransactionOwner, 0, len(ownerIds))
		for _, ownerId := range ownerIds {
			links = append(links, TransactionOwner{TransactionID: transactionId, OwnerID: ownerId})
		}

		if err := tx.Create(&links).Error; err != nil {
			return errors.New("error setting transaction owners")
		}

		return nil
	})
}

func AddTransactionOwner(transactionId, ownerId uuid.UUID) error {
	res := db.Create(&TransactionOwner{TransactionID: transactionId, OwnerID: ownerId})
	if res.Error != nil {
		return errors.New("error adding transaction owner")
	}

	return nil
}

func RemoveTransactionOwner(transactionId, ownerId uuid.UUID) error {
	res := db.Where("transaction_id = ? AND owner_id = ?", transactionId, ownerId).Delete(&TransactionOwner{})
	if res.RowsAffected == 0 {
		return errors.New("transaction owner not removed")
	}

	return nil
}
