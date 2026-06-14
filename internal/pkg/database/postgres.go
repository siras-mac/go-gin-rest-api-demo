package database

import (
	"embed"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // postgres driver
)

// Connect opens a PostgreSQL connection, retrying while the database warms up.
func Connect(url string) (*sqlx.DB, error) {
	var db *sqlx.DB
	var err error
	for attempt := 1; attempt <= 12; attempt++ {
		db, err = sqlx.Connect("postgres", url)
		if err == nil {
			return db, nil
		}
		time.Sleep(3 * time.Second)
	}
	return nil, fmt.Errorf("connect postgres: %w", err)
}

// RunMigrations executes every *.up.sql file (in name order) from the embedded FS.
func RunMigrations(db *sqlx.DB, fsys embed.FS) error {
	entries, err := fsys.ReadDir(".")
	if err != nil {
		return err
	}

	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		content, err := fsys.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
	}
	return nil
}
