package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const (
	maxOpenConnections = 25
	maxIdleConnections = 10

	migrationLockID int64 = 72819342
)

func Connect(
	ctx context.Context,
	databaseURL string,
) (*sql.DB, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("database URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConnections)
	db.SetMaxIdleConns(maxIdleConnections)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return db, nil
}

func RunMigrations(
	ctx context.Context,
	db *sql.DB,
) error {
	if db == nil {
		return fmt.Errorf("database connection is required")
	}

	if ctx == nil {
		return fmt.Errorf("migration context is required")
	}

	migrations, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf(
			"read migrations directory: %w",
			err,
		)
	}

	var files []string

	for _, migration := range migrations {
		if migration.IsDir() ||
			!strings.HasSuffix(migration.Name(), ".sql") {
			continue
		}

		files = append(files, migration.Name())
	}

	sort.Strings(files)

	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf(
			"acquire migration connection: %w",
			err,
		)
	}
	defer conn.Close()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf(
			"begin migration transaction: %w",
			err,
		)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(
		ctx,
		`SELECT pg_advisory_xact_lock($1)`,
		migrationLockID,
	)
	if err != nil {
		return fmt.Errorf(
			"acquire migration lock: %w",
			err,
		)
	}

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE,
			checksum VARCHAR(64) NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf(
			"create migration tracking table: %w",
			err,
		)
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT name, checksum
		FROM schema_migrations
	`)
	if err != nil {
		return fmt.Errorf(
			"read migration history: %w",
			err,
		)
	}

	applied := make(map[string]string)

	for rows.Next() {
		var name string
		var checksum string

		if err := rows.Scan(&name, &checksum); err != nil {
			rows.Close()
			return fmt.Errorf(
				"scan migration history: %w",
				err,
			)
		}

		applied[name] = checksum
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf(
			"iterate migration history: %w",
			err,
		)
	}

	if err := rows.Close(); err != nil {
		return fmt.Errorf(
			"close migration history rows: %w",
			err,
		)
	}

	appliedCount := 0

	for _, name := range files {
		path := "migrations/" + name

		content, err := migrationFiles.ReadFile(path)
		if err != nil {
			return fmt.Errorf(
				"read migration %s: %w",
				name,
				err,
			)
		}

		checksum := fmt.Sprintf(
			"%x",
			sha256.Sum256(content),
		)

		if existingChecksum, exists := applied[name]; exists {
			if existingChecksum != checksum {
				return fmt.Errorf(
					"migration checksum mismatch: %s; "+
						"applied migrations must not be modified",
					name,
				)
			}

			continue
		}

		if strings.TrimSpace(string(content)) == "" {
			return fmt.Errorf(
				"migration %s is empty",
				name,
			)
		}

		log.Printf("Applying migration: %s", name)

		if _, err := tx.ExecContext(
			ctx,
			string(content),
		); err != nil {
			return fmt.Errorf(
				"execute migration %s: %w",
				name,
				err,
			)
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO schema_migrations (
				name,
				checksum
			)
			VALUES ($1, $2)
		`, name, checksum)

		if err != nil {
			return fmt.Errorf(
				"record migration %s: %w",
				name,
				err,
			)
		}

		appliedCount++
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"commit migrations: %w",
			err,
		)
	}

	log.Printf(
		"Database migrations completed. Applied: %d, Total: %d",
		appliedCount,
		len(files),
	)

	return nil
}
