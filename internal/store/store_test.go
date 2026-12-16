package store

import (
	"testing"

	"github.com/2315597297/portdeck/internal/model"
)

func TestStoreCRUDAndSlugDedupe(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if st.NodeID() == "" {
		t.Fatal("expected generated node ID")
	}

	r1, err := st.UpsertRecord(model.PersistedRecord{
		Name: "Shop Web",
		Mode: model.ModeRegistered,
		Port: 5173,
	})
	if err != nil {
		t.Fatalf("upsert r1: %v", err)
	}
	if r1.Slug != "shop-web" {
		t.Fatalf("want slug shop-web, got %q", r1.Slug)
	}

	r2, err := st.UpsertRecord(model.PersistedRecord{
		Name: "Shop Web",
		Mode: model.ModeRegistered,
		Port: 5174,
	})
	if err != nil {
		t.Fatalf("upsert r2: %v", err)
	}
	if r2.Slug != "shop-web-2" {
		t.Fatalf("want deduped slug shop-web-2, got %q", r2.Slug)
	}

	// Re-open from disk and ensure persistence
	st2, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	if len(st2.ListRecords()) != 2 {
		t.Fatalf("expected 2 persisted records, got %d", len(st2.ListRecords()))
	}
}

func TestGroupsAndDeckLayoutPersistence(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	g1, err := st.CreateGroup("前端项目", "orange")
	if err != nil || g1.ID == "" {
		t.Fatalf("create group g1 failed: %v", err)
	}
	// Duplicate name (case-insensitive) should return existing group without duplicating
	g1Dup, err := st.CreateGroup(" 前端项目 ", "emerald")
	if err != nil || g1Dup.ID != g1.ID {
		t.Fatalf("expected duplicate group dedupe, got %+v vs %+v", g1Dup, g1)
	}

	g2, err := st.CreateGroup("AI Tools", "emerald")
	if err != nil {
		t.Fatalf("create group g2 failed: %v", err)
	}

	rec, err := st.UpsertRecord(model.PersistedRecord{
		Name:       "DemoApp",
		Mode:       model.ModeBookmark,
		Port:       3100,
		Collection: g1.ID,
	})
	if err != nil {
		t.Fatalf("upsert record: %v", err)
	}

	if err := st.ApplyDeckLayout([]string{"card-b", "card-a", "card-b"}, []string{g2.ID, g1.ID}, true, true); err != nil {
		t.Fatalf("apply layout: %v", err)
	}

	// Re-open from disk and check group order & card order
	st2, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	grps := st2.ListGroups()
	if len(grps) != 2 || grps[0].ID != g2.ID || grps[1].ID != g1.ID {
		t.Fatalf("unexpected persisted group order: %+v", grps)
	}
	co := st2.GetCardOrder()
	if len(co) != 2 || co[0] != "card-b" || co[1] != "card-a" {
		t.Fatalf("unexpected persisted card order: %+v", co)
	}

	// Deleting a group must safely ungroup member records without deleting the record itself
	if err := st2.DeleteGroup(g1.ID); err != nil {
		t.Fatalf("delete group: %v", err)
	}
	gotRec, ok := st2.GetRecord(rec.ID)
	if !ok {
		t.Fatalf("expected record %s to remain after deleting group", rec.ID)
	}
	if gotRec.Collection != "" {
		t.Fatalf("expected collection cleared after deleting group, got %q", gotRec.Collection)
	}
}
