package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"our-home-server/db"
)

func getOwners(c *gin.Context) {
	owners, err := db.GetOwners()
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load owners"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"owners": owners})
}

func InitOwnersRouter(r *gin.Engine) {
	owners := r.Group("/api/owners")
	{
		owners.GET("/all", getOwners)
	}
}
