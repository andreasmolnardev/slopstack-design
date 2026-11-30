package app

import (
	"testing"

	"github.com/pocketbase/pocketbase/core"
	_ "github.com/pocketbase/pocketbase/migrations"
	_ "github.com/slopstack/design/apps/server/pb_migrations"
)

func TestCanvasWorkflow(t *testing.T) {
	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	defer app.ResetBootstrapState()
	if err := app.RunAllMigrations(); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`INSERT INTO design_projects(id,owner,name,created,updated) VALUES('p','owner','Project','now','now')`, `INSERT INTO design_sessions(id,project,owner,title,created,updated) VALUES('s','p','owner','Session','now','now')`, `INSERT INTO design_project_members(id,project,user,role,created) VALUES('m','p','member','editor','now')`} {
		if _, err := app.DB().NewQuery(q).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	call := func(user, name string, args map[string]any) any {
		t.Helper()
		v, err := callDesignMCPTool(app, user, name, args)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return v
	}
	c := call("owner", "create_mockup", map[string]any{"session_id": "s", "title": "First", "frames": []any{map[string]any{"id": "f", "layers": []any{map[string]any{"id": "l", "text": "before"}}}}}).(map[string]any)
	id := c["id"].(string)
	if _, err := callDesignMCPTool(app, "stranger", "canvas_list_frames", map[string]any{"canvas_id": id}); err == nil {
		t.Fatal("unauthorized read succeeded")
	}
	call("member", "canvas_patch_layer", map[string]any{"canvas_id": id, "frame_id": "f", "layer_id": "l", "patch": map[string]any{"text": "after"}})
	frames := call("member", "canvas_list_frames", map[string]any{"canvas_id": id}).([]map[string]any)
	layer := frames[0]["layers"].([]any)[0].(map[string]any)
	if layer["text"] != "after" {
		t.Fatalf("patch failed: %#v", layer)
	}
	call("owner", "canvas_upsert_frame", map[string]any{"canvas_id": id, "frame": map[string]any{"id": "f2"}})
	call("owner", "canvas_delete_frame", map[string]any{"canvas_id": id, "frame_id": "f2"})
	var revisions int
	if err := app.DB().NewQuery(`SELECT count(*) FROM design_canvas_revisions WHERE canvas={:id}`).Bind(map[string]any{"id": id}).Row(&revisions); err != nil || revisions != 4 {
		t.Fatalf("revisions=%d, err=%v", revisions, err)
	}
	variant := call("member", "create_variant", map[string]any{"canvas_id": id, "variant_label": "B"}).(map[string]any)
	if variant["variant_label"] != "B" || variant["id"] == id {
		t.Fatalf("invalid variant: %#v", variant)
	}
	call("member", "ask_design_question", map[string]any{"session_id": "s", "canvas": id, "prompt": "Which?", "options": []any{"A", "B"}})
	questions := call("owner", "get_design_feedback", map[string]any{"session_id": "s"}).([]map[string]any)
	if len(questions) != 1 {
		t.Fatalf("questions: %#v", questions)
	}
	call("owner", "update_mockup", map[string]any{"canvas_id": id, "status": "approved"})
	approved := call("member", "get_approved_design", map[string]any{"session_id": "s"}).([]map[string]any)
	if len(approved) != 1 {
		t.Fatalf("approved: %#v", approved)
	}
	if _, err := callDesignMCPTool(app, "stranger", "update_mockup", map[string]any{"canvas_id": id, "title": "stolen"}); err == nil {
		t.Fatal("unauthorized update succeeded")
	}
}
