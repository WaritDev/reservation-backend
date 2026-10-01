package migration

import (
	"fmt"
	"log"
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// MigrationStatus reports whether a migration has been applied
type MigrationStatus struct {
	ID      string
	Applied bool
}

// GetMigrations returns the list of all version-controlled migrations
// New migrations should be appended to the end of this list.
func GetMigrations() []*gormigrate.Migration {
	return []*gormigrate.Migration{
		{
			ID: "202609240001_create_reservations_table",
			Migrate: func(tx *gorm.DB) error {
				type Reservation struct {
					ID           uint      `gorm:"primaryKey;autoIncrement"`
					CustomerName string    `gorm:"type:varchar(255);not null"`
					Email        string    `gorm:"type:varchar(255);not null;index"`
					Phone        string    `gorm:"type:varchar(50);not null"`
					PartySize    int       `gorm:"not null"`
					ReserveTime  time.Time `gorm:"not null"`
					Status       string    `gorm:"type:varchar(50);default:'PENDING'"`
					CreatedAt    time.Time
					UpdatedAt    time.Time
				}
				return tx.AutoMigrate(&Reservation{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("reservations")
			},
		},
		// Future migrations go here:
		// {
		//     ID: "202609240002_add_special_request_to_reservations",
		//     Migrate: func(tx *gorm.DB) error {
		//         type Reservation struct {
		//             SpecialRequests string `gorm:"type:text"`
		//         }
		//         return tx.AutoMigrate(&Reservation{})
		//     },
		//     Rollback: func(tx *gorm.DB) error {
		//         return tx.Migrator().DropColumn("reservations", "special_requests")
		//     },
		// },
	}
}

// New creates a new Gormigrate instance with standard options
func New(db *gorm.DB) *gormigrate.Gormigrate {
	options := gormigrate.DefaultOptions
	options.TableName = "migrations"
	options.IDColumnName = "id"

	return gormigrate.New(db, options, GetMigrations())
}

// Up runs all pending migrations
func Up(db *gorm.DB) error {
	m := New(db)
	if err := m.Migrate(); err != nil {
		return fmt.Errorf("failed to run migrations up: %w", err)
	}
	log.Println("[Migration] All pending migrations executed successfully.")
	return nil
}

// RollbackLast rolls back the latest applied migration
func RollbackLast(db *gorm.DB) error {
	m := New(db)
	if err := m.RollbackLast(); err != nil {
		return fmt.Errorf("failed to rollback migration: %w", err)
	}
	log.Println("[Migration] Last migration rolled back successfully.")
	return nil
}

// MigrateTo migrates up to the specified migration ID
func MigrateTo(db *gorm.DB, migrationID string) error {
	m := New(db)
	if err := m.MigrateTo(migrationID); err != nil {
		return fmt.Errorf("failed to migrate to %s: %w", migrationID, err)
	}
	log.Printf("[Migration] Migrated to version %s successfully.\n", migrationID)
	return nil
}

// RollbackTo rolls back down to the specified migration ID
func RollbackTo(db *gorm.DB, migrationID string) error {
	m := New(db)
	if err := m.RollbackTo(migrationID); err != nil {
		return fmt.Errorf("failed to rollback to %s: %w", migrationID, err)
	}
	log.Printf("[Migration] Rolled back to version %s successfully.\n", migrationID)
	return nil
}

// Status returns the list of all migrations and whether they have been applied
func Status(db *gorm.DB) ([]MigrationStatus, error) {
	type MigrationRecord struct {
		ID string `gorm:"column:id"`
	}

	appliedMap := make(map[string]bool)

	// Check if migrations table exists
	if db.Migrator().HasTable("migrations") {
		var records []MigrationRecord
		if err := db.Table("migrations").Find(&records).Error; err != nil {
			return nil, fmt.Errorf("failed to query migrations table: %w", err)
		}
		for _, r := range records {
			appliedMap[r.ID] = true
		}
	}

	allMigrations := GetMigrations()
	statuses := make([]MigrationStatus, len(allMigrations))
	for i, m := range allMigrations {
		statuses[i] = MigrationStatus{
			ID:      m.ID,
			Applied: appliedMap[m.ID],
		}
	}

	return statuses, nil
}
