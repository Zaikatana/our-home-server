package db

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var seedOwners = []string{"Brian", "Rity", "Nicole"}

var seedRooms = []string{
	"Backyard",
	"Bathroom",
	"Bedroom",
	"Dining Room",
	"Garage",
	"Gym",
	"Kitchen",
	"Laundry",
	"Living Room",
}

// Follows upbank categories
var seedTransactionCategories = []string{
	"Children & Family",
	"Clothing & Accessories",
	"Education & Student Loans",
	"Fitness & Wellbeing",
	"Gifts & Charity",
	"Hair & Beauty",
	"Health & Medical",
	"Investments",
	"Life Admin",
	"Mobile Phone",
	"News, Magazines & Books",
	"Technology",
	"Apps, Games & Software",
	"Booze",
	"Events & Gigs",
	"Hobbies",
	"Holidays & Travel",
	"Lottery & Gambling",
	"Pubs & Bars",
	"Restaurants & Cafes",
	"Takeaway",
	"Tobacco & Vaping",
	"TV, Music & Streaming",
	"Adult",
	"Groceries",
	"Homeware & Appliances",
	"Internet",
	"Maintenance & Improvements",
	"Pets",
	"Rates & Insurance",
	"Utilities",
	"Car Insurance, Rego & Maintenance",
	"Cycling",
	"Fuel",
	"Parking",
	"Public Transport",
	"Repayments",
	"Taxis & Share Cards",
	"Tolls",
	"Uncategorised",
}

// Seed inserts reference/lookup data that is missing. It matches existing rows
// by name so it never duplicates or overwrites, and assigns a fresh UUID only
// when a new row is created. Safe to run on every startup; adding a name to a
// slice above inserts only the missing row on the next boot.
func Seed(database *gorm.DB) error {
	for _, name := range seedOwners {
		var owner Owner
		if err := database.Where(Owner{OwnerName: name}).
			Attrs(Owner{OwnerID: uuid.New()}).
			FirstOrCreate(&owner).Error; err != nil {
			return err
		}
	}

	for _, name := range seedRooms {
		var room Room
		if err := database.Where(Room{Name: name}).
			Attrs(Room{RoomID: uuid.New()}).
			FirstOrCreate(&room).Error; err != nil {
			return err
		}
	}

	for _, name := range seedTransactionCategories {
		var category TransactionCategory
		if err := database.Where(TransactionCategory{CategoryName: name}).
			Attrs(TransactionCategory{TransactionCategoryID: uuid.New()}).
			FirstOrCreate(&category).Error; err != nil {
			return err
		}
	}

	return nil
}
