package server

import (
	"context"
	"errors"
	"monorepo/twigg-web/webdb"
	"testing"
)

func TestBackfillBugCommits(t *testing.T) {
	backfillPageSize = 2
	t.Cleanup(func() { backfillPageSize = 100 })
	db, cl, err := webdb.NewMem()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cl)
	w, closeW, _, err := db.BeginWrite()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeW)
	const repoId, authorId = uint64(7), int64(3)
	if _, err := db.CreateBug(w, repoId, authorId, "Fix Iroh's tea", ""); err != nil {
		t.Fatal(err)
	}
	for _, commitL := range []uint64{10, 11} {
		if _, _, err := db.AddBugSubmittedCommit(w, repoId, 1, authorId, commitL); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.CloseBugIfNotClosed(w, repoId, 1, authorId, 11); err != nil {
		t.Fatal(err)
	}

	commitLines := func(_ context.Context, gotRepoId uint64, commitL uint64) (int64, int64, error) {
		l, ok := map[uint64][2]int64{10: {5, 1}, 11: {3, 2}}[commitL]
		if gotRepoId != repoId || !ok {
			return 0, 0, errors.New("commit not found")
		}
		return l[0], l[1], nil
	}
	if err := backfillBugCommits(w, db, commitLines, repoId, 1); err != nil {
		t.Fatal(err)
	}
	b, _, err := db.GetBug(w, repoId, 1)
	if err != nil || b.CommitCount != 2 || b.LinesAdded != 8 || b.LinesRemoved != 3 {
		t.Fatalf("expected c/10 and c/11 counted once each, got %+v (err=%v)", b, err)
	}

	if _, _, err := db.AddBugSubmittedCommit(w, repoId, 1, authorId, 12); err != nil {
		t.Fatal(err)
	}
	if err := backfillBugCommits(w, db, commitLines, repoId, 1); err == nil {
		t.Fatalf("expected reading c/12 to fail")
	}
}
