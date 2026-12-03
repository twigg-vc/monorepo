package webdb

import (
	"context"
	"fmt"
)

// Go migrations share the sql migrations' table under a name no sql file has.
func goMigrationFilename(name string) string {
	return "go/" + name
}

func (db webDb) HasRunGoMigration(ctx context.Context, name string) (bool, error) {
	var n int
	err := db.s.QueryRow(ctx, `
		SELECT COUNT(*) FROM migrations WHERE filename = ?
	`, goMigrationFilename(name)).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("failed checking go migration %q: %w", name, err)
	}
	return n > 0, nil
}

func (db webDb) RecordGoMigration(writeCtx context.Context, name string) error {
	_, err := db.s.Exec(writeCtx, `
		INSERT INTO migrations (filename, hash) VALUES (?, '')
	`, goMigrationFilename(name))
	if err != nil {
		return fmt.Errorf("failed recording go migration %q: %w", name, err)
	}
	return nil
}
