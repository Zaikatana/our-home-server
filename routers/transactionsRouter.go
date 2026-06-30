package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"our-home-server/db"
)

func getTransactions(c *gin.Context) {
	transactions, err := db.GetTransactions()
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load transactions"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transactions": transactions})
}

func getTransaction(c *gin.Context) {
	transactionId, err := uuid.Parse(c.Param("transactionId"))

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Transaction is invalid"})
		return
	}

	transaction, err := db.GetTransaction(transactionId)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Transaction not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transaction": transaction})
}

func addTransaction(c *gin.Context) {
	var newTransaction *db.Transaction
	if err := c.BindJSON(&newTransaction); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid transaction body"})
		return
	}

	if !newTransaction.TransactionType.IsValid() {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "transactionType must be DEBIT or CREDIT"})
		return
	}

	addedTransaction, err := db.AddTransaction(newTransaction)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to add transaction"})
		return
	}

	c.IndentedJSON(http.StatusCreated, gin.H{"transactionId": addedTransaction.TransactionID})
}

func updateTransaction(c *gin.Context) {
	var updatedTransaction *db.Transaction
	transactionId, err := uuid.Parse(c.Param("transactionId"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Transaction is invalid"})
		return
	}

	if err := c.BindJSON(&updatedTransaction); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid transaction body"})
		return
	}

	if updatedTransaction.TransactionType != "" && !updatedTransaction.TransactionType.IsValid() {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "transactionType must be DEBIT or CREDIT"})
		return
	}

	updatedTransactionRes := db.UpdateTransaction(transactionId, updatedTransaction)
	if updatedTransactionRes != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to update transaction"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transactionId": transactionId})
}

func deleteTransaction(c *gin.Context) {
	transactionId, err := uuid.Parse(c.Param("transactionId"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Transaction is invalid"})
		return
	}

	deleteTransactionResult := db.DeleteTransaction(transactionId)
	if deleteTransactionResult != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to delete transaction"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"message": "Transaction was deleted"})
}

func getTransactionsByOwners(c *gin.Context) {
	var body struct {
		OwnerIds []uuid.UUID `json:"ownerIds"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid owner ids"})
		return
	}

	transactions, err := db.GetTransactionsByOwners(body.OwnerIds)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load transactions"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transactions": transactions})
}

func getTransactionsByCategories(c *gin.Context) {
	var body struct {
		CategoryIds []uuid.UUID `json:"categoryIds"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid category ids"})
		return
	}

	transactions, err := db.GetTransactionsByCategories(body.CategoryIds)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load transactions"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transactions": transactions})
}

func getTransactionOwners(c *gin.Context) {
	transactionId, err := uuid.Parse(c.Param("transactionId"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Transaction is invalid"})
		return
	}

	owners, err := db.GetOwnersByTransaction(transactionId)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load owners"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"owners": owners})
}

func setTransactionOwners(c *gin.Context) {
	transactionId, err := uuid.Parse(c.Param("transactionId"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Transaction is invalid"})
		return
	}

	var body struct {
		OwnerIds []uuid.UUID `json:"ownerIds"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid owner ids"})
		return
	}

	if err := db.SetTransactionOwners(transactionId, body.OwnerIds); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to set transaction owners"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transactionId": transactionId})
}

func InitTransactionsRouter(r *gin.Engine) {
	transactions := r.Group("/api/transactions")
	{
		transactions.GET("/all", getTransactions)
		transactions.GET("/:transactionId", getTransaction)
		transactions.DELETE("/:transactionId", deleteTransaction)
		transactions.POST("/add", addTransaction)
		transactions.PUT("/:transactionId", updateTransaction)
		transactions.POST("/by-owners", getTransactionsByOwners)
		transactions.POST("/by-categories", getTransactionsByCategories)
		transactions.GET("/:transactionId/owners", getTransactionOwners)
		transactions.PUT("/:transactionId/owners", setTransactionOwners)
	}
}
