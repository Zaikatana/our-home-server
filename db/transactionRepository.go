package db

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	Debit  TransactionType = "DEBIT"
	Credit TransactionType = "CREDIT"
)

func (t TransactionType) IsValid() bool {
	return t == Debit || t == Credit
}

type Transaction struct {
	TransactionID         uuid.UUID           `json:"transactionId" gorm:"primaryKey"`
	TransactionCategoryID uuid.UUID           `json:"transactionCategoryId"`
	TransactionCategory   TransactionCategory `json:"transactionCategory"`
	AmountInCents         int64               `json:"amountInCents"`
	Description           string              `json:"description"`
	TransactionType       TransactionType     `json:"transactionType" gorm:"type:varchar(10);default:DEBIT"`
	Owners                []Owner             `json:"owners" gorm:"many2many:transaction_owners;foreignKey:TransactionID;joinForeignKey:TransactionID;References:OwnerID;joinReferences:OwnerID"`
	CreatedAt             time.Time           `json:"createdAt"`
	UpdatedAt             time.Time           `json:"updatedAt"`
}

func GetTransactions() ([]Transaction, error) {
	var transactions []Transaction

	res := db.Preload("TransactionCategory").Preload("Owners").Find(&transactions)
	if res.Error != nil {
		return nil, errors.New("error fetching transactions")
	}

	return transactions, nil
}

func GetTransaction(transactionId uuid.UUID) (*Transaction, error) {
	var transaction Transaction

	res := db.Preload("TransactionCategory").Preload("Owners").First(&transaction, "transaction_id = ?", transactionId)
	if res.Error != nil {
		return nil, fmt.Errorf("error fetching transaction: %s", transactionId)
	}

	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("transaction of id(%s) was not found", transactionId)
	}

	return &transaction, nil
}

func AddTransaction(transaction *Transaction) (*Transaction, error) {
	transaction.TransactionID = uuid.New()
	transaction.CreatedAt = time.Now().UTC()
	transaction.UpdatedAt = time.Now().UTC()
	res := db.Omit("Owners").Create(&transaction)
	if res.Error != nil {
		return nil, res.Error
	}

	return transaction, nil
}

func UpdateTransaction(transactionId uuid.UUID, updateTransaction *Transaction) error {
	updateTransaction.UpdatedAt = time.Now().UTC()
	res := db.Model(&Transaction{}).Where("transaction_id = ?", transactionId).Omit("Owners").Updates(updateTransaction)
	if res.RowsAffected == 0 {
		return errors.New("transaction not updated")
	}

	return nil
}

func DeleteTransaction(transactionId uuid.UUID) error {
	var deletedTransaction Transaction
	res := db.Delete(&deletedTransaction, "transaction_id = ?", transactionId)
	if res.RowsAffected == 0 {
		return errors.New("transaction not deleted")
	}

	return nil
}

func GetTransactionsByOwners(ownerIds []uuid.UUID) ([]Transaction, error) {
	var transactions []Transaction

	if len(ownerIds) == 0 {
		return transactions, nil
	}

	res := db.Preload("TransactionCategory").Preload("Owners").
		Joins("JOIN transaction_owners ON transaction_owners.transaction_id = transactions.transaction_id").
		Where("transaction_owners.owner_id IN ?", ownerIds).
		Distinct().
		Find(&transactions)
	if res.Error != nil {
		return nil, errors.New("error fetching transactions by owners")
	}

	return transactions, nil
}

func GetTransactionsByCategories(categoryIds []uuid.UUID) ([]Transaction, error) {
	var transactions []Transaction

	if len(categoryIds) == 0 {
		return transactions, nil
	}

	res := db.Preload("TransactionCategory").Preload("Owners").
		Where("transaction_category_id IN ?", categoryIds).
		Find(&transactions)
	if res.Error != nil {
		return nil, errors.New("error fetching transactions by categories")
	}

	return transactions, nil
}
