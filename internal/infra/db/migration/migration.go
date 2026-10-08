package migration

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Migration represents a SQL migration file pair
type Migration struct {
	ID       string
	UpFile   string
	DownFile string
}

// MigrationStatus reports whether a migration is applied
type MigrationStatus struct {
	ID      string
	Applied bool
}

// FindMigrationFiles scans migrationDir for *.up.sql and *.down.sql files
func FindMigrationFiles(dir string) ([]Migration, error) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		// Try fallback relative path if running from subdir
		if _, err2 := os.Stat("../" + dir); err2 == nil {
			dir = "../" + dir
		} else if _, err3 := os.Stat("../../" + dir); err3 == nil {
			dir = "../../" + dir
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory %s: %w", dir, err)
	}

	migrationMap := make(map[string]*Migration)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".up.sql") {
			id := strings.TrimSuffix(name, ".up.sql")
			if _, exists := migrationMap[id]; !exists {
				migrationMap[id] = &Migration{ID: id}
			}
			migrationMap[id].UpFile = filepath.Join(dir, name)
		} else if strings.HasSuffix(name, ".down.sql") {
			id := strings.TrimSuffix(name, ".down.sql")
			if _, exists := migrationMap[id]; !exists {
				migrationMap[id] = &Migration{ID: id}
			}
			migrationMap[id].DownFile = filepath.Join(dir, name)
		}
	}

	var result []Migration
	for _, m := range migrationMap {
		result = append(result, *m)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result, nil
}

// EnsureMigrationsTable creates migrations table if not exists
func EnsureMigrationsTable(db *sql.DB) error {
	query := `
CREATE TABLE IF NOT EXISTS migrations (
    id VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	_, err := db.Exec(query)
	return err
}

// GetAppliedMap retrieves all applied migration IDs
func GetAppliedMap(db *sql.DB) (map[string]bool, error) {
	if err := EnsureMigrationsTable(db); err != nil {
		return nil, err
	}

	rows, err := db.Query("SELECT id FROM migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		applied[id] = true
	}
	return applied, rows.Err()
}

// Up runs all pending database migrations
func Up(db *sql.DB, migrationDir string) error {
	applied, err := GetAppliedMap(db)
	if err != nil {
		return err
	}

	migrations, err := FindMigrationFiles(migrationDir)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.ID] {
			continue
		}

		if m.UpFile == "" {
			return fmt.Errorf("missing up.sql for migration %s", m.ID)
		}

		content, err := os.ReadFile(m.UpFile)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", m.UpFile, err)
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		log.Printf("[Migration] Applying %s ...\n", m.ID)
		if _, err := tx.Exec(string(content)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed executing %s: %w", m.ID, err)
		}

		if _, err := tx.Exec("INSERT INTO migrations (id) VALUES ($1);", m.ID); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed recording migration %s: %w", m.ID, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed committing migration %s: %w", m.ID, err)
		}
		log.Printf("[Migration] Applied %s successfully.\n", m.ID)
	}

	return nil
}

// Down rolls back the last applied migration
func Down(db *sql.DB, migrationDir string) error {
	applied, err := GetAppliedMap(db)
	if err != nil {
		return err
	}

	migrations, err := FindMigrationFiles(migrationDir)
	if err != nil {
		return err
	}

	// Find the latest applied migration
	var lastApplied *Migration
	for i := len(migrations) - 1; i >= 0; i-- {
		if applied[migrations[i].ID] {
			lastApplied = &migrations[i]
			break
		}
	}

	if lastApplied == nil {
		log.Println("[Migration] No applied migrations to rollback.")
		return nil
	}

	if lastApplied.DownFile == "" {
		return fmt.Errorf("missing down.sql for migration %s", lastApplied.ID)
	}

	content, err := os.ReadFile(lastApplied.DownFile)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", lastApplied.DownFile, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	log.Printf("[Migration] Rolling back %s ...\n", lastApplied.ID)
	if _, err := tx.Exec(string(content)); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("failed executing down for %s: %w", lastApplied.ID, err)
	}

	if _, err := tx.Exec("DELETE FROM migrations WHERE id = $1;", lastApplied.ID); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("failed deleting migration %s record: %w", lastApplied.ID, err)
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("[Migration] Rolled back %s successfully.\n", lastApplied.ID)
	return nil
}

// Status returns the applied status for all migrations
func Status(db *sql.DB, migrationDir string) ([]MigrationStatus, error) {
	applied, err := GetAppliedMap(db)
	if err != nil {
		return nil, err
	}

	migrations, err := FindMigrationFiles(migrationDir)
	if err != nil {
		return nil, err
	}

	var statuses []MigrationStatus
	for _, m := range migrations {
		statuses = append(statuses, MigrationStatus{
			ID:      m.ID,
			Applied: applied[m.ID],
		})
	}
	return statuses, nil
}
