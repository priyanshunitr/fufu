package migrations

import (
	"context"
	"fufu/backend/internal/testdb"
	"testing"
)

func TestMigrationsFreshRepeatAndTampering(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if err := Check(ctx, pool); err == nil {
		t.Fatal("empty database passed readiness")
	}
	for i := 0; i < 2; i++ {
		if err := Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	if err := Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM interests`).Scan(&count); err != nil || count != 10 {
		t.Fatalf("interests: count=%d err=%v", count, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE schema_migrations SET checksum='changed' WHERE name='0001_interests.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := Apply(ctx, pool); err == nil {
		t.Fatal("changed migration was accepted")
	}
}
