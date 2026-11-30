package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

func canvasNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }
func canvasJSON(v any, fallback string) string {
	if v == nil {
		return fallback
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fallback
	}
	return string(b)
}
func canvasString(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return strings.TrimSpace(s)
}
func canvasAccess(app core.App, owner, session string) error {
	var n int
	err := app.DB().NewQuery(`SELECT count(*) FROM design_sessions s JOIN design_projects p ON p.id=s.project LEFT JOIN design_project_members m ON m.project=p.id AND m.user={:owner} WHERE s.id={:session} AND (p.owner={:owner} OR m.user={:owner})`).Bind(map[string]any{"owner": owner, "session": session}).Row(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("session not found or access denied")
	}
	return nil
}
func canvasGet(app core.App, owner, id string) (map[string]any, error) {
	rows, err := designQueryMaps(app.DB().NewQuery(`SELECT c.* FROM design_canvases c JOIN design_sessions s ON s.id=c.session JOIN design_projects p ON p.id=s.project LEFT JOIN design_project_members m ON m.project=p.id AND m.user={:owner} WHERE c.id={:id} AND (p.owner={:owner} OR m.user={:owner})`).Bind(map[string]any{"owner": owner, "id": id}))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("canvas not found or access denied")
	}
	return rows[0], nil
}
func canvasCreate(app core.App, owner, session string, args map[string]any) (map[string]any, error) {
	if err := canvasAccess(app, owner, session); err != nil {
		return nil, err
	}
	title := canvasString(args, "title")
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	id, now := designID(), canvasNow()
	label := canvasString(args, "variant_label")
	if label == "" {
		label = "A"
	}
	frames := canvasJSON(args["frames"], "[]")
	viewport := canvasJSON(args["viewport"], `{"x":0,"y":0,"zoom":1}`)
	err := app.RunInTransaction(func(tx core.App) error {
		_, e := tx.DB().NewQuery(`INSERT INTO design_canvases(id,session,proposal,owner,title,variant_label,viewport_json,frames_json,created,updated) VALUES({:id},{:session},{:proposal},{:owner},{:title},{:label},{:viewport},{:frames},{:now},{:now})`).Bind(map[string]any{"id": id, "session": session, "proposal": canvasString(args, "proposal"), "owner": owner, "title": title, "label": label, "viewport": viewport, "frames": frames, "now": now}).Execute()
		if e != nil {
			return e
		}
		_, e = tx.DB().NewQuery(`INSERT INTO design_canvas_revisions(id,canvas,actor_type,actor_id,summary,frames_json,revision,created) VALUES({:id},{:canvas},'user',{:owner},'',{:frames},1,{:now})`).Bind(map[string]any{"id": designID(), "canvas": id, "owner": owner, "frames": frames, "now": now}).Execute()
		return e
	})
	if err != nil {
		return nil, err
	}
	return canvasGet(app, owner, id)
}
func canvasUpdate(app core.App, owner, id string, args map[string]any) (map[string]any, error) {
	err := app.RunInTransaction(func(tx core.App) error {
		c, e := canvasGet(tx, owner, id)
		if e != nil {
			return e
		}
		for _, k := range []string{"title", "variant_label", "status"} {
			if v, ok := args[k]; ok {
				s, ok := v.(string)
				if !ok || strings.TrimSpace(s) == "" {
					return fmt.Errorf("%s must be a nonempty string", k)
				}
				c[k] = s
			}
		}
		for _, k := range []string{"frames", "viewport"} {
			if v, ok := args[k]; ok {
				if v == nil {
					return fmt.Errorf("%s cannot be null", k)
				}
				c[k+"_json"] = canvasJSON(v, "")
			}
		}
		now := canvasNow()
		_, e = tx.DB().NewQuery(`UPDATE design_canvases SET title={:title},variant_label={:variant_label},status={:status},viewport_json={:viewport_json},frames_json={:frames_json},revision=revision+1,updated={:now} WHERE id={:id}`).Bind(map[string]any{"title": c["title"], "variant_label": c["variant_label"], "status": c["status"], "viewport_json": c["viewport_json"], "frames_json": c["frames_json"], "now": now, "id": id}).Execute()
		if e != nil {
			return e
		}
		_, e = tx.DB().NewQuery(`INSERT INTO design_canvas_revisions(id,canvas,actor_type,actor_id,summary,frames_json,revision,created) SELECT {:rid},id,'user',{:owner},{:summary},frames_json,revision,{:now} FROM design_canvases WHERE id={:id}`).Bind(map[string]any{"rid": designID(), "owner": owner, "summary": canvasString(args, "summary"), "now": now, "id": id}).Execute()
		return e
	})
	if err != nil {
		return nil, err
	}
	return canvasGet(app, owner, id)
}
func canvasQuestion(app core.App, owner, session string, args map[string]any) (map[string]any, error) {
	if e := canvasAccess(app, owner, session); e != nil {
		return nil, e
	}
	prompt := canvasString(args, "prompt")
	if prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}
	cid := canvasString(args, "canvas")
	if cid != "" {
		c, e := canvasGet(app, owner, cid)
		if e != nil || c["session"] != session {
			return nil, fmt.Errorf("canvas not found in session")
		}
	}
	id, now := designID(), canvasNow()
	_, e := app.DB().NewQuery(`INSERT INTO design_questions(id,session,canvas,owner,prompt,options_json,created,updated) VALUES({:id},{:session},{:canvas},{:owner},{:prompt},{:options},{:now},{:now})`).Bind(map[string]any{"id": id, "session": session, "canvas": cid, "owner": owner, "prompt": prompt, "options": canvasJSON(args["options"], "[]"), "now": now}).Execute()
	return map[string]any{"id": id}, e
}
func canvasMCPTools() []map[string]any {
	names := []string{"create_mockup", "update_mockup", "create_variant", "ask_design_question", "get_design_feedback", "get_approved_design", "canvas_list_frames", "canvas_upsert_frame", "canvas_patch_layer", "canvas_delete_frame"}
	out := []map[string]any{}
	for _, n := range names {
		props := map[string]any{}
		for _, k := range []string{"session_id", "canvas_id", "title", "variant_label", "frame_id", "layer_id", "prompt", "summary"} {
			props[k] = map[string]any{"type": "string"}
		}
		for _, k := range []string{"frame", "patch", "viewport"} {
			props[k] = map[string]any{"type": "object"}
		}
		for _, k := range []string{"frames", "options"} {
			props[k] = map[string]any{"type": "array"}
		}
		out = append(out, map[string]any{"name": n, "description": strings.ReplaceAll(n, "_", " "), "inputSchema": map[string]any{"type": "object", "properties": props}})
	}
	return out
}
func callCanvasMCPTool(app core.App, owner, name string, args map[string]any) (any, error) {
	id := canvasString(args, "canvas_id")
	session := canvasString(args, "session_id")
	switch name {
	case "create_mockup":
		return canvasCreate(app, owner, session, args)
	case "update_mockup":
		return canvasUpdate(app, owner, id, args)
	case "create_variant":
		c, e := canvasGet(app, owner, id)
		if e != nil {
			return nil, e
		}
		var frames, viewport any
		_ = json.Unmarshal([]byte(c["frames_json"].(string)), &frames)
		_ = json.Unmarshal([]byte(c["viewport_json"].(string)), &viewport)
		a := map[string]any{"title": c["title"], "frames": frames, "viewport": viewport, "variant_label": args["variant_label"]}
		if canvasString(args, "title") != "" {
			a["title"] = args["title"]
		}
		return canvasCreate(app, owner, c["session"].(string), a)
	case "ask_design_question":
		return canvasQuestion(app, owner, session, args)
	case "get_design_feedback":
		if e := canvasAccess(app, owner, session); e != nil {
			return nil, e
		}
		return designQueryMaps(app.DB().NewQuery(`SELECT q.* FROM design_questions q WHERE q.session={:session} ORDER BY q.created`).Bind(map[string]any{"session": session}))
	case "get_approved_design":
		if e := canvasAccess(app, owner, session); e != nil {
			return nil, e
		}
		return designQueryMaps(app.DB().NewQuery(`SELECT * FROM design_canvases WHERE session={:session} AND status='approved' ORDER BY updated DESC`).Bind(map[string]any{"session": session}))
	case "canvas_list_frames", "canvas_upsert_frame", "canvas_patch_layer", "canvas_delete_frame":
		c, e := canvasGet(app, owner, id)
		if e != nil {
			return nil, e
		}
		var frames []map[string]any
		if e = json.Unmarshal([]byte(c["frames_json"].(string)), &frames); e != nil {
			return nil, e
		}
		if name == "canvas_list_frames" {
			return frames, nil
		}
		fid := canvasString(args, "frame_id")
		if name == "canvas_upsert_frame" {
			frame, ok := args["frame"].(map[string]any)
			if !ok {
				return nil, fmt.Errorf("frame is required")
			}
			fid = canvasString(frame, "id")
			if fid == "" {
				return nil, fmt.Errorf("frame id is required")
			}
			found := false
			for i, f := range frames {
				if f["id"] == fid {
					frames[i] = frame
					found = true
					break
				}
			}
			if !found {
				frames = append(frames, frame)
			}
		} else {
			found := false
			for i, f := range frames {
				if f["id"] != fid {
					continue
				}
				found = true
				if name == "canvas_delete_frame" {
					frames = append(frames[:i], frames[i+1:]...)
				} else {
					layers, ok := f["layers"].([]any)
					if !ok {
						return nil, fmt.Errorf("frame has no layers")
					}
					lid := canvasString(args, "layer_id")
					patch, ok := args["patch"].(map[string]any)
					if !ok {
						return nil, fmt.Errorf("patch is required")
					}
					matched := false
					for _, v := range layers {
						layer, ok := v.(map[string]any)
						if ok && layer["id"] == lid {
							for k, v := range patch {
								if k != "id" {
									layer[k] = v
								}
							}
							matched = true
							break
						}
					}
					if !matched {
						return nil, fmt.Errorf("layer not found")
					}
				}
				break
			}
			if !found {
				return nil, fmt.Errorf("frame not found")
			}
		}
		return canvasUpdate(app, owner, id, map[string]any{"frames": frames, "summary": name})
	default:
		return nil, fmt.Errorf("unknown tool %q", name)
	}
}
