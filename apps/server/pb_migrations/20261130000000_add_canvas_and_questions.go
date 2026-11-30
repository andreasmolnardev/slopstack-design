package migrations

import "github.com/pocketbase/pocketbase/core"

func init() {
	core.AppMigrations.Register(func(app core.App) error {
		for _, q := range []string{
			`CREATE TABLE IF NOT EXISTS design_canvases (id TEXT PRIMARY KEY, session TEXT NOT NULL, proposal TEXT DEFAULT '', owner TEXT NOT NULL, title TEXT NOT NULL, variant_label TEXT DEFAULT 'A', viewport_json TEXT NOT NULL DEFAULT '{"x":0,"y":0,"zoom":1}', frames_json TEXT NOT NULL DEFAULT '[]', revision INTEGER NOT NULL DEFAULT 1, status TEXT NOT NULL DEFAULT 'draft', created TEXT NOT NULL, updated TEXT NOT NULL)`,
			`CREATE TABLE IF NOT EXISTS design_canvas_revisions (id TEXT PRIMARY KEY, canvas TEXT NOT NULL, actor_type TEXT NOT NULL, actor_id TEXT NOT NULL, summary TEXT DEFAULT '', frames_json TEXT NOT NULL, revision INTEGER NOT NULL, created TEXT NOT NULL)`,
			`CREATE TABLE IF NOT EXISTS design_questions (id TEXT PRIMARY KEY, session TEXT NOT NULL, canvas TEXT DEFAULT '', owner TEXT NOT NULL, prompt TEXT NOT NULL, options_json TEXT NOT NULL DEFAULT '[]', selected_option TEXT DEFAULT '', answer_text TEXT DEFAULT '', status TEXT NOT NULL DEFAULT 'open', created TEXT NOT NULL, updated TEXT NOT NULL)`,
			`CREATE TABLE IF NOT EXISTS design_settings (id TEXT PRIMARY KEY, owner TEXT NOT NULL UNIQUE, general_json TEXT NOT NULL DEFAULT '{}', connectors_json TEXT NOT NULL DEFAULT '[]', updated TEXT NOT NULL)`,
			`CREATE INDEX IF NOT EXISTS idx_canvases_session ON design_canvases(session)`,
			`CREATE INDEX IF NOT EXISTS idx_canvas_revisions_canvas ON design_canvas_revisions(canvas, revision)`,
			`CREATE INDEX IF NOT EXISTS idx_questions_session ON design_questions(session)`,
		} {
			if _, err := app.DB().NewQuery(q).Execute(); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		for _, t := range []string{"design_settings", "design_questions", "design_canvas_revisions", "design_canvases"} {
			if _, err := app.DB().NewQuery("DROP TABLE IF EXISTS " + t).Execute(); err != nil {
				return err
			}
		}
		return nil
	}, "20261130000000_add_canvas_and_questions.go")
}
