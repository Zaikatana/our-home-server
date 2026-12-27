package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"our-home-server/db"
)

func getGoals(c *gin.Context) {
	goals, err := db.GetGoals()
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to load goals"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"goals": goals})
}

func getGoal(c *gin.Context) {
	goalId, err := uuid.Parse(c.Param("goalId"))

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Goal is invalid"})
		return
	}

	goal, err := db.GetGoal(goalId)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Goal not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"goal": goal})
}

func addGoal(c *gin.Context) {
	var newGoal *db.Goal
	if err := c.BindJSON(&newGoal); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid goal body"})
		return
	}

	addedGoal, err := db.AddGoal(newGoal)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to add goal"})
		return
	}

	c.IndentedJSON(http.StatusCreated, gin.H{"goalId": addedGoal.GoalID})
}

func updateGoal(c *gin.Context) {
	var updatedGoal *db.Goal
	goalId, err := uuid.Parse(c.Param("goalId"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Goal is invalid"})
		return
	}

	if err := c.BindJSON(&updatedGoal); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid goal body"})
		return
	}

	updatedGoalRes := db.UpdateGoal(goalId, updatedGoal)
	if updatedGoalRes != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to update goal"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"goalId": goalId})
}

func deleteGoal(c *gin.Context) {
	goalId, err := uuid.Parse(c.Param("goalId"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Goal is invalid"})
		return
	}

	deleteGoalResult := db.DeleteGoal(goalId)
	if deleteGoalResult != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Unable to delete goal"})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"message": "Goal was deleted"})
}

func InitGoalsRouter(r *gin.Engine) {
	goals := r.Group("/api/goals")
	{
		goals.GET("/all", getGoals)
		goals.GET("/:goalId", getGoal)
		goals.DELETE("/:goalId", deleteGoal)
		goals.POST("/add", addGoal)
		goals.PUT("/:goalId", updateGoal)
	}
}
