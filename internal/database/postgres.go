
package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"time"
	"log"
    "strings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Connect(ctx context.Context, databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return db, nil
}


func RunMigrations(ctx context.Context, db *sql.DB) error {
    migrations, err := migrationFiles.ReadDir("migrations")
    if err != nil {
        return fmt.Errorf("read migrations directory: %w", err)
    }

    for _, migration := range migrations {
        if migration.IsDir() || !strings.HasSuffix(migration.Name(), ".sql") {
            continue
        }

        path := "migrations/" + migration.Name()

        content, err := migrationFiles.ReadFile(path)
        if err != nil {
            return fmt.Errorf("read migration %s: %w", migration.Name(), err)
        }

        if _, err := db.ExecContext(ctx, string(content)); err != nil {
            return fmt.Errorf("run migration %s: %w", migration.Name(), err)
        }

        log.Printf("Migration applied: %s", migration.Name())
    }

    return nil
}

