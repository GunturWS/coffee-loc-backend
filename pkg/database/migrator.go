package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_"github.com/lib/pq"
)

type Migration struct {
	Version string
	UpFile  string
	DownFile string
}

type Migrator struct {
	db *sql.DB
	migrationsDir string
}

func NewMigrator(db *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{
		db: db,
		migrationsDir: migrationsDir,
	}
}

func (m *Migrator) CreateMigrationTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := m.db.Exec(query)
	return err
}

func (m *Migrator) GetAppliedMigrations() (map[string]bool, error) {
	applied := make(map[string]bool)
	
	rows, err := m.db.Query("SELECT version FROM migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	
	return applied, nil
}

func (m *Migrator) Up() error {
	if err := m.CreateMigrationTable(); err != nil {
		return err
	}

	applied, err := m.GetAppliedMigrations()
	if err != nil {
		return err
	}

	migrations, err := m.loadMigrations()
	if err != nil {
		return err
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	for _, migration := range migrations {
		if applied[migration.Version] {
			fmt.Printf("Migration %s already applied, skipping\n", migration.Version)
			continue
		}

		content, err := os.ReadFile(migration.UpFile)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", migration.UpFile, err)
		}

		tx, err := m.db.Begin()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", migration.Version, err)
		}

		if _, err := tx.Exec("INSERT INTO migrations (version) VALUES ($1)", migration.Version); err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Printf("Applied migration %s successfully\n", migration.Version)
	}

	return nil
}

func (m *Migrator) loadMigrations() ([]Migration, error) {
	var migrations []Migration
	
	files, err := os.ReadDir(m.migrationsDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		filename := file.Name()
		if strings.HasSuffix(filename, ".up.sql") {
			version := strings.TrimSuffix(filename, ".up.sql")
			upFile := filepath.Join(m.migrationsDir, filename)
			downFile := filepath.Join(m.migrationsDir, version+".down.sql")
			
			if _, err := os.Stat(downFile); os.IsNotExist(err) {
				return nil, fmt.Errorf("down migration not found for version %s", version)
			}
			
			migrations = append(migrations, Migration{
				Version:  version,
				UpFile:   upFile,
				DownFile: downFile,
			})
		}
	}
	
	return migrations, nil
}