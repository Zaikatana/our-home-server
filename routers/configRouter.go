package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"our-home-server/db"
)

func getConfig(c *gin.Context) {
	config, err := db.GetLatestConfig()
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Config not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"config": config})
}

func addConfig(c *gin.Context) {
	var newConfig *db.Config
	if err := c.BindJSON(&newConfig); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid config body"})
		return
	}

	addedConfig, err := db.AddConfig(newConfig)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to add config"})
		return
	}

	c.IndentedJSON(http.StatusCreated, gin.H{"configId": addedConfig.ConfigID})
}

func InitConfigRouter(r *gin.Engine) {
	config := r.Group("/api/config")
	{
		config.GET("/latest", getConfig)
		config.POST("/add", addConfig)
	}
}
