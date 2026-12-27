package db

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Goal struct {
	GoalID        uuid.UUID `json:"goalId" gorm:"primaryKey"`
	Description   string    `json:"description"`
	AmountInCents int64     `json:"amountInCents"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func GetGoals() ([]Goal, error) {
	var goals []Goal

	res := db.Model(&Goal{}).Find(&goals)
	if res.Error != nil {
		return nil, errors.New("error fetching goals")
	}

	return goals, nil
}

func GetGoal(goalId uuid.UUID) (*Goal, error) {
	var goal Goal

	res := db.First(&goal, "goal_id = ?", goalId)
	if res.Error != nil {
		return nil, fmt.Errorf("error fetching goal: %s", goalId)
	}

	return &goal, nil
}

func AddGoal(goal *Goal) (*Goal, error) {
	goal.GoalID = uuid.New()
	goal.CreatedAt = time.Now().UTC()
	goal.UpdatedAt = time.Now().UTC()

	res := db.Create(goal)
	if res.Error != nil {
		return nil, res.Error
	}

	return goal, nil
}

func UpdateGoal(goalId uuid.UUID, updateGoal *Goal) error {
	updateGoal.UpdatedAt = time.Now().UTC()
	res := db.Model(&Goal{}).Where("goal_id = ?", goalId).Updates(updateGoal)
	if res.RowsAffected == 0 {
		return errors.New("goal not updated")
	}

	return nil
}

func DeleteGoal(goalId uuid.UUID) error {
	var deletedGoal Goal
	res := db.Delete(&deletedGoal, "goal_id = ?", goalId)
	if res.RowsAffected == 0 {
		return errors.New("goal not deleted")
	}

	return nil
}
