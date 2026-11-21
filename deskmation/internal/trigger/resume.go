package trigger

import (
	"context"
	"deskmation/internal/model"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
)

var resumeForm = template.Must(template.New("resume").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{{.FormTitle}}</title></head><body><main><h1>{{.FormTitle}}</h1><form method="post">{{range .FormFields}}<p><label for="{{.Name}}">{{.Label}}</label> <input id="{{.Name}}" name="{{.Name}}" type="{{.Type}}" {{if eq .Type "number"}}step="any"{{end}} {{if .Required}}required{{end}}></p>{{end}}<button type="submit">Continue workflow</button></form></main></body></html>`))

func (h *WebhookServer) handleResume(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.URL.Path, "/resume/")
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 {
		http.NotFound(w, r)
		return
	}
	result, err := h.execution.WaitingByToken(token)
	if err != nil || result.Checkpoint == nil || result.Checkpoint.Wait == nil {
		http.NotFound(w, r)
		return
	}
	waiting := result.Checkpoint.Wait
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; form-action 'self'; base-uri 'none'")
	if r.Method == http.MethodGet && waiting.Mode == "form" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if waiting.FormTitle == "" {
			waiting.FormTitle = "Continue workflow"
		}
		_ = resumeForm.Execute(w, waiting)
		return
	}
	if r.Method != http.MethodPost || (waiting.Mode != "form" && waiting.Mode != "webhook") {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Use the required resume method", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	defer r.Body.Close()
	var data []model.Item
	if waiting.Mode == "form" {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
			http.Error(w, "Submit the workflow form", http.StatusBadRequest)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Form data could not be read", http.StatusBadRequest)
			return
		}
		values := map[string]interface{}{}
		for _, field := range waiting.FormFields {
			value := r.PostForm.Get(field.Name)
			if field.Required && strings.TrimSpace(value) == "" {
				http.Error(w, field.Label+" is required", http.StatusBadRequest)
				return
			}
			switch field.Type {
			case "number":
				if value == "" {
					values[field.Name] = nil
				} else {
					number, err := strconv.ParseFloat(value, 64)
					if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
						http.Error(w, field.Label+" must contain a number", http.StatusBadRequest)
						return
					}
					values[field.Name] = number
				}
			case "checkbox":
				values[field.Name] = value == "on" || value == "true"
				if field.Required && values[field.Name] != true {
					http.Error(w, field.Label+" is required", http.StatusBadRequest)
					return
				}
			case "email":
				if value != "" {
					address, err := mail.ParseAddress(value)
					if err != nil || address.Address != value {
						http.Error(w, field.Label+" must contain an email address", http.StatusBadRequest)
						return
					}
				}
				values[field.Name] = value
			default:
				values[field.Name] = value
			}
		}
		data = []model.Item{{JSON: values}}
	} else {
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Request body could not be read", http.StatusRequestEntityTooLarge)
			return
		}
		var body interface{} = map[string]interface{}{}
		if len(bodyBytes) > 0 {
			if err := json.Unmarshal(bodyBytes, &body); err != nil {
				http.Error(w, "Send a valid JSON body", http.StatusBadRequest)
				return
			}
		}
		data = []model.Item{{JSON: map[string]interface{}{"body": body, "headers": flatten(r.Header), "query": flatten(r.URL.Query()), "method": r.Method}}}
	}
	resumed, err := h.execution.ResumeWithToken(context.Background(), token, data)
	if err != nil {
		http.Error(w, "The workflow could not resume. Check its execution history", http.StatusConflict)
		return
	}
	if waiting.Mode == "form" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, "<!doctype html><html lang=\"en\"><meta charset=\"utf-8\"><title>Workflow resumed</title><main><p>Workflow resumed. You can close this page.</p></main></html>")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	code := http.StatusOK
	if resumed.Status == "waiting" {
		code = http.StatusAccepted
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"executionId": resumed.ExecutionID, "status": resumed.Status})
}
