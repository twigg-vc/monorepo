package server

import (
	"context"
	"fmt"
	"monorepo/twigg-web/bug"
	"monorepo/twigg-web/webdb"
)

// A var so tests can page with small sizes.
var backfillPageSize = 100

type commitLinesFunc func(ctx context.Context, repoId uint64, commitL uint64) (
	linesAdded, linesRemoved int64, err error)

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
