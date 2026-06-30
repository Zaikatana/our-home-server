package db

import (
	"errors"

	"github.com/google/uuid"
)

type TransactionCategory struct {
	TransactionCategoryID uuid.UUID `json:"transactionCategoryId" gorm:"primaryKey"`
	CategoryName          string    `json:"categoryName"`
}

func GetTransactionCategories() ([]TransactionCategory, error) {
	var transactionCategories []TransactionCategory

	res := db.Model(&TransactionCategory{}).Find(&transactionCategories)
	if res.Error != nil {
		return nil, errors.New("error fetching transaction categories")
	}

	return transactionCategories, nil
}
