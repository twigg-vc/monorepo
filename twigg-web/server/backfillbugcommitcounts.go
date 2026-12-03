package server

import (
	"context"
	"fmt"
	"monorepo/twigg-web/bug"
	"monorepo/twigg-web/bugsearch"
	"monorepo/twigg-web/webdb"
)

const backfillBugCommitCountsName = "backfill_bug_commit_counts"

// A var so tests can page with small sizes.
var backfillPageSize = 100

type commitLinesFunc func(ctx context.Context, repoId uint64, commitL uint64) (
	linesAdded, linesRemoved int64, err error)

// Counts the commits linked to bugs before bugs counted them. Runs once.
func backfillBugCommitCounts(w context.Context, db webdb.WebDb, commitLines commitLinesFunc) error {
	hasRun, err := db.HasRunGoMigration(w, backfillBugCommitCountsName)
	if err != nil || hasRun {
		return err
	}
	afterRepoId := uint64(0)
	for {
		repoIds, err := db.GetAllRepoIds(w, afterRepoId, backfillPageSize)
		if err != nil {
			return err
		}
		for _, repoId := range repoIds {
			if err := backfillRepoBugCommits(w, db, commitLines, repoId); err != nil {
				return err
			}
		}
		if len(repoIds) < backfillPageSize {
			return db.RecordGoMigration(w, backfillBugCommitCountsName)
		}
		afterRepoId = repoIds[len(repoIds)-1]
	}
}

// Skips bugs that already count commits.
func backfillRepoBugCommits(w context.Context, db webdb.WebDb, commitLines commitLinesFunc,
	repoId uint64) error {
	cursor := ""
	for {
		bugs, next, err := db.SearchBugs(w, bugsearch.NewFilter(repoId), cursor, backfillPageSize)
		if err != nil {
			return err
		}
		for _, b := range bugs {
			if b.CommitCount != 0 {
				continue
			}
			if err := backfillBugCommits(w, db, commitLines, repoId, b.Number); err != nil {
				return err
			}
		}
		if next == "" {
			return nil
		}
		cursor = next
	}
}

func backfillBugCommits(w context.Context, db webdb.WebDb, commitLines commitLinesFunc,
	repoId uint64, number uint64) error {
	counted := map[uint64]bool{}
	cursor := ""
	for {
		events, next, err := db.GetBugEvents(w, repoId, number, cursor, backfillPageSize)
		if err != nil {
			return err
		}
		for _, e := range events {
			var commitL uint64
			switch e.Kind {
			case bug.EventKind_SubmittedCommit:
				commitL = e.SubmittedCommit.CommitL
			case bug.EventKind_ClosingCommit:
				commitL = e.ClosingCommit.CommitL
			}
			if commitL == 0 || counted[commitL] {
				continue
			}
			counted[commitL] = true
			added, removed, err := commitLines(w, repoId, commitL)
			if err != nil {
				return fmt.Errorf("failed reading c/%d of b/%d (repoId=%d): %w", commitL, number, repoId, err)
			}
			if err := db.CountBugCommit(w, repoId, number, added, removed); err != nil {
				return err
			}
		}
		if next == "" {
			return nil
		}
		cursor = next
	}
}
