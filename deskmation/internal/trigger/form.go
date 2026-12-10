package trigger

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/nodes/wait"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (h *WebhookServer) handleForm(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/form/")
	workflows, err := h.storage.ListPublishedWorkflows()
	if err != nil {
		http.Error(w, "Forms are unavailable", 500)
		return
	}
	var wf *model.Workflow
	var selected model.Node
	var params map[string]interface{}
	for _, candidate := range workflows {
		for _, current := range candidate.Nodes {
			if current.Type != "deskmation.formTrigger" || current.Disabled {
				continue
			}
			pattern, _ := current.Parameters["path"].(string)
			if p, ok := matchRoute(pattern, path); ok {
				wf = candidate
				selected = current
				params = p
				break
			}
		}
		if wf != nil {
			break
		}
	}
	if wf == nil {
		http.NotFound(w, r)
		return
	}
	fields, err := wait.FormFields(selected.Parameters)
	if err != nil {
		http.Error(w, "Configure the form fields before publishing", 500)
		return
	}
	title, _ := selected.Parameters["formTitle"].(string)
	if title == "" {
		title = wf.Name
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; form-action 'self'; base-uri 'none'")
	if r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = resumeForm.Execute(w, model.WaitCheckpoint{FormTitle: title, FormFields: fields})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Use GET or POST", 405)
		return
	}
	body, binary, err := parseRequest(r, w)
	if err != nil {
		http.Error(w, "Form data could not be read", 400)
		return
	}
	values, ok := body.(map[string]interface{})
	if !ok {
		http.Error(w, "Submit the form fields", 400)
		return
	}
	if err := validateForm(values, fields); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	values["params"] = params
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	result, err := h.execution.RunTriggered(ctx, wf, selected.ID, []model.Item{{JSON: values, Binary: binary}})
	if err != nil || result == nil || result.Status == "error" {
		http.Error(w, "The workflow could not run. Check its execution history", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, `<!doctype html><html lang="en"><meta charset="utf-8"><title>Form submitted</title><main><p>Form submitted. You can close this page.</p></main></html>`)
}
