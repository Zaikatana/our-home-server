package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"our-home-server/db"
)

func getTransactionCategories(c *gin.Context) {
	transactionCategories, err := db.GetTransactionCategories()
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load transaction categories"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"transactionCategories": transactionCategories})
}

func InitTransactionCategoriesRouter(r *gin.Engine) {
	transactionCategories := r.Group("/api/transaction-categories")
	{
		transactionCategories.GET("/all", getTransactionCategories)
	}
}
