package db

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// RunMigrations applies schema migrations using gormigrate.
//
// InitSchema runs the baseline AutoMigrate the first time gormigrate sees a
// database (when the migrations table is empty). AutoMigrate is idempotent DDL,
// so on an existing database it safely runs once against the already-existing
// tables and records the baseline. Add incremental migrations to the slice
// below for future schema changes.
func RunMigrations(database *gorm.DB) error {
	m := gormigrate.New(database, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "20260630_add_description_to_transactions",
			Migrate: func(tx *gorm.DB) error {
				return tx.Migrator().AddColumn(&Transaction{}, "Description")
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropColumn(&Transaction{}, "Description")
			},
		},
		{
			ID: "20260630_add_goals_table",
			Migrate: func(tx *gorm.DB) error {
				return tx.Migrator().CreateTable(&Goal{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&Goal{})
			},
		},
		{
			ID: "20260630_add_config_table",
			Migrate: func(tx *gorm.DB) error {
				return tx.Migrator().CreateTable(&Config{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable(&Config{})
			},
		},
	})

	m.InitSchema(func(tx *gorm.DB) error {
		return tx.AutoMigrate(
			&Room{},
			&Item{},
			&Comment{},
			&TransactionCategory{},
			&Owner{},
			&Transaction{},
			&TransactionOwner{},
			&Goal{},
			&Config{},
		)
	})

	return m.Migrate()
}
