package app

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

func RegisterCanvasRoutes(e *core.ServeEvent) {
	read := func(ev *core.RequestEvent) (map[string]any, error) {
		var m map[string]any
		err := json.NewDecoder(io.LimitReader(ev.Request.Body, 2<<20)).Decode(&m)
		return m, err
	}
	respond := func(ev *core.RequestEvent, v any, err error, code int) error {
		if err != nil {
			return ev.BadRequestError(err.Error(), nil)
		}
		return ev.JSON(code, v)
	}
	e.Router.GET("/api/design/sessions/{id}/canvases", func(ev *core.RequestEvent) error {
		id := ev.Request.PathValue("id")
		if err := canvasAccess(ev.App, ev.Auth.Id, id); err != nil {
			return ev.NotFoundError("session not found", nil)
		}
		v, err := designQueryMaps(ev.App.DB().NewQuery(`SELECT * FROM design_canvases WHERE session={:id} ORDER BY updated DESC`).Bind(map[string]any{"id": id}))
		return respond(ev, v, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.POST("/api/design/sessions/{id}/canvases", func(ev *core.RequestEvent) error {
		m, err := read(ev)
		if err != nil {
			return ev.BadRequestError("invalid canvas", err)
		}
		v, err := canvasCreate(ev.App, ev.Auth.Id, ev.Request.PathValue("id"), m)
		return respond(ev, v, err, http.StatusCreated)
	}).Bind(apis.RequireAuth("users"))
	e.Router.GET("/api/design/canvases/{id}", func(ev *core.RequestEvent) error {
		v, err := canvasGet(ev.App, ev.Auth.Id, ev.Request.PathValue("id"))
		if err != nil {
			return ev.NotFoundError("canvas not found", nil)
		}
		return ev.JSON(200, v)
	}).Bind(apis.RequireAuth("users"))
	e.Router.PUT("/api/design/canvases/{id}", func(ev *core.RequestEvent) error {
		m, err := read(ev)
		if err != nil {
			return ev.BadRequestError("invalid canvas", err)
		}
		v, err := canvasUpdate(ev.App, ev.Auth.Id, ev.Request.PathValue("id"), m)
		return respond(ev, v, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.GET("/api/design/canvases/{id}/revisions", func(ev *core.RequestEvent) error {
		id := ev.Request.PathValue("id")
		if _, err := canvasGet(ev.App, ev.Auth.Id, id); err != nil {
			return ev.NotFoundError("canvas not found", nil)
		}
		v, err := designQueryMaps(ev.App.DB().NewQuery(`SELECT * FROM design_canvas_revisions WHERE canvas={:id} ORDER BY revision DESC`).Bind(map[string]any{"id": id}))
		return respond(ev, v, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.POST("/api/design/canvases/{id}/restore/{revisionId}", func(ev *core.RequestEvent) error {
		id := ev.Request.PathValue("id")
		if _, err := canvasGet(ev.App, ev.Auth.Id, id); err != nil {
			return ev.NotFoundError("canvas not found", nil)
		}
		var raw string
		err := ev.App.DB().NewQuery(`SELECT frames_json FROM design_canvas_revisions WHERE canvas={:id} AND id={:revision}`).Bind(map[string]any{"id": id, "revision": ev.Request.PathValue("revisionId")}).Row(&raw)
		if err != nil {
			return ev.NotFoundError("revision not found", nil)
		}
		var frames any
		if err = json.Unmarshal([]byte(raw), &frames); err != nil {
			return ev.InternalServerError("invalid revision", err)
		}
		v, err := canvasUpdate(ev.App, ev.Auth.Id, id, map[string]any{"frames": frames, "summary": "Restore revision"})
		return respond(ev, v, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.GET("/api/design/sessions/{id}/questions", func(ev *core.RequestEvent) error {
		id := ev.Request.PathValue("id")
		if err := canvasAccess(ev.App, ev.Auth.Id, id); err != nil {
			return ev.NotFoundError("session not found", nil)
		}
		v, err := designQueryMaps(ev.App.DB().NewQuery(`SELECT * FROM design_questions WHERE session={:id} ORDER BY created`).Bind(map[string]any{"id": id}))
		return respond(ev, v, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.POST("/api/design/sessions/{id}/questions", func(ev *core.RequestEvent) error {
		m, err := read(ev)
		if err != nil {
			return ev.BadRequestError("invalid question", err)
		}
		v, err := canvasQuestion(ev.App, ev.Auth.Id, ev.Request.PathValue("id"), m)
		return respond(ev, v, err, 201)
	}).Bind(apis.RequireAuth("users"))
	e.Router.POST("/api/design/questions/{id}/answer", func(ev *core.RequestEvent) error {
		m, err := read(ev)
		if err != nil {
			return ev.BadRequestError("invalid answer", err)
		}
		id := ev.Request.PathValue("id")
		var session string
		err = ev.App.DB().NewQuery(`SELECT session FROM design_questions WHERE id={:id}`).Bind(map[string]any{"id": id}).Row(&session)
		if err != nil || canvasAccess(ev.App, ev.Auth.Id, session) != nil {
			return ev.NotFoundError("question not found", nil)
		}
		status := canvasString(m, "status")
		if status == "" {
			status = "answered"
		}
		_, err = ev.App.DB().NewQuery(`UPDATE design_questions SET selected_option={:option},answer_text={:answer},status={:status},updated={:now} WHERE id={:id}`).Bind(map[string]any{"id": id, "option": canvasString(m, "selected_option"), "answer": canvasString(m, "answer_text"), "status": status, "now": canvasNow()}).Execute()
		return respond(ev, map[string]any{"id": id, "status": status}, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.GET("/api/design/settings", func(ev *core.RequestEvent) error {
		var general, connectors string
		err := ev.App.DB().NewQuery(`SELECT general_json,connectors_json FROM design_settings WHERE owner={:owner}`).Bind(map[string]any{"owner": ev.Auth.Id}).Row(&general, &connectors)
		if err != nil {
			general = "{}"
			connectors = "[]"
		}
		var g, c any
		_ = json.Unmarshal([]byte(general), &g)
		_ = json.Unmarshal([]byte(connectors), &c)
		return ev.JSON(200, map[string]any{"general": g, "connectors": c})
	}).Bind(apis.RequireAuth("users"))
	e.Router.PUT("/api/design/settings", func(ev *core.RequestEvent) error {
		m, err := read(ev)
		if err != nil {
			return ev.BadRequestError("invalid settings", err)
		}
		g, c := canvasJSON(m["general"], "{}"), canvasJSON(m["connectors"], "[]")
		_, err = ev.App.DB().NewQuery(`INSERT INTO design_settings(id,owner,general_json,connectors_json,updated) VALUES({:id},{:owner},{:general},{:connectors},{:now}) ON CONFLICT(owner) DO UPDATE SET general_json=excluded.general_json,connectors_json=excluded.connectors_json,updated=excluded.updated`).Bind(map[string]any{"id": designID(), "owner": ev.Auth.Id, "general": g, "connectors": c, "now": canvasNow()}).Execute()
		var gv, cv any
		_ = json.Unmarshal([]byte(g), &gv)
		_ = json.Unmarshal([]byte(c), &cv)
		return respond(ev, map[string]any{"general": gv, "connectors": cv}, err, 200)
	}).Bind(apis.RequireAuth("users"))
	e.Router.GET("/api/design/mcp-config", func(ev *core.RequestEvent) error {
		return ev.JSON(200, map[string]any{"endpoint": "/mcp", "user_email": ev.Auth.GetString("email"), "tools": designMCPTools()})
	}).Bind(apis.RequireAuth("users"))
}
