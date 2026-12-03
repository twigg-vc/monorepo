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

func TestBackfillBugCommitCountsOfEveryRepo(t *testing.T) {
	backfillPageSize = 1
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
	linkNewBug := func(repoId, commitL uint64) {
		b, err := db.CreateBug(w, repoId, 3, "Fix Iroh's tea", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := db.AddBugSubmittedCommit(w, repoId, b.Number, 3, commitL); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"book-one", "book-two"} {
		if _, err := db.CreateRepo(w, 400, name, ""); err != nil {
			t.Fatal(err)
		}
	}
	linkNewBug(1, 10)
	linkNewBug(1, 11)
	if err := db.CountBugCommit(w, 1, 2, 1, 0); err != nil {
		t.Fatal(err)
	}
	linkNewBug(2, 12)
	err = backfillBugCommitCounts(w, db, func(_ context.Context, _ uint64, commitL uint64) (int64, int64, error) {
		return int64(commitL), 0, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []struct{ repoId, number uint64 }{{1, 1}, {1, 2}, {2, 1}} {
		b, _, err := db.GetBug(w, want.repoId, want.number)
		if err != nil || b.CommitCount != 1 {
			t.Fatalf("repo %d b/%d: expected 1 commit, got %+v (err=%v)",
				want.repoId, want.number, b, err)
		}
	}
}

func TestBackfillBugCommitCountsRunsOnce(t *testing.T) {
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
	if _, err := db.CreateRepo(w, 400, "book-one", ""); err != nil {
		t.Fatal(err)
	}
	commitLines := func(context.Context, uint64, uint64) (int64, int64, error) {
		return 1, 0, nil
	}
	if err := backfillBugCommitCounts(w, db, commitLines); err != nil {
		t.Fatal(err)
	}

	b, err := db.CreateBug(w, 1, 3, "Fix Iroh's tea", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.AddBugSubmittedCommit(w, 1, b.Number, 3, 10); err != nil {
		t.Fatal(err)
	}
	if err := backfillBugCommitCounts(w, db, commitLines); err != nil {
		t.Fatal(err)
	}
	got, _, err := db.GetBug(w, 1, b.Number)
	if err != nil || got.CommitCount != 0 {
		t.Fatalf("expected the second run to count nothing, got %+v (err=%v)", got, err)
	}
}
