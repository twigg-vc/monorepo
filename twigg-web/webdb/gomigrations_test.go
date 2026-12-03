package webdb_test

import (
	"monorepo/twigg-web/webdb"
	"testing"
)

func TestRecordGoMigration(t *testing.T) {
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

	if hasRun, err := db.HasRunGoMigration(w, "backfill_tea"); err != nil || hasRun {
		t.Fatalf("expected not run yet, got hasRun=%v err=%v", hasRun, err)
	}
	if err := db.RecordGoMigration(w, "backfill_tea"); err != nil {
		t.Fatal(err)
	}
	if hasRun, err := db.HasRunGoMigration(w, "backfill_tea"); err != nil || !hasRun {
		t.Fatalf("expected run, got hasRun=%v err=%v", hasRun, err)
	}
	if hasRun, err := db.HasRunGoMigration(w, "backfill_cactus_juice"); err != nil || hasRun {
		t.Fatalf("expected another migration not run, got hasRun=%v err=%v", hasRun, err)
	}
	if err := db.RecordGoMigration(w, "backfill_tea"); err == nil {
		t.Fatalf("expected recording twice to fail")
	}
}
