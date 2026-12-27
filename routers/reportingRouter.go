package routers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"our-home-server/db"
)

const reportDateLayout = "2006-01-02"

func getReport(c *gin.Context) {
	startParam := c.Query("startDate")
	endParam := c.Query("endDate")

	if startParam == "" || endParam == "" {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "startDate and endDate are required"})
		return
	}

	startDate, err := time.Parse(reportDateLayout, startParam)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid date format"})
		return
	}

	endDate, err := time.Parse(reportDateLayout, endParam)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid date format"})
		return
	}

	if startDate.After(endDate) {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "startDate must be before endDate"})
		return
	}

	report, err := db.GetReport(startDate, endDate)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to generate report"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"report": report})
}

func InitReportingRouter(r *gin.Engine) {
	reporting := r.Group("/api/reporting")
	{
		reporting.GET("", getReport)
	}
}
