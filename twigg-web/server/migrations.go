package server

import (
	"context"
	"fmt"
	"monorepo/twigg-web/webdb"
)

// runGoMigrations is used to run manual non-sql migrations (i.e. "migrations
// that we actually run in go code")
func runGoMigrations(db webdb.WebDb, rSrv RepoServiceAdaptor) {
	w, closeDbWrite, commitDbWrite, err := db.BeginWrite()
	defer closeDbWrite()
	if err != nil {
		panic("unable to get tx to run migrations: " + err.Error())
	}

	err = backfillBugCommitCounts(w, db, func(r context.Context, repoId uint64, commitL uint64) (
		int64, int64, error) {
		srv, err := rSrv.GetServerByRepoId(r, repoId)
		if err != nil {
			return 0, 0, err
		}
		c, err := srv.GetLatest(commitL, rSrv.GetServerRead(r))
		if err != nil {
			return 0, 0, err
		}
		return c.DiffDataLinesCreated + c.DiffDataLinesModified,
			c.DiffDataLinesDeleted + c.DiffDataLinesModified, nil
	})
	if err != nil {
		panic(fmt.Sprintf("failed backfilling bug commit counts: %s", err))
	}

	err = commitDbWrite()
	if err != nil {
		panic(fmt.Sprintf("failed to commit migrations tx :%s", err))
	}
}
