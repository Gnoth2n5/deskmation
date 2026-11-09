package trigger

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"strings"

	"deskmation/internal/model"
)

func (m *Manager) authenticateWebhook(w http.ResponseWriter, r *http.Request, current model.Node) bool {
	mode, _ := current.Parameters["authentication"].(string)
	if mode == "" || mode == "none" {
		return true
	}
	values := current.Parameters
	credentialType := "httpBasicAuth"
	if mode == "header" {
		credentialType = "httpHeaderAuth"
	} else if mode != "basic" {
		http.Error(w, "Select a supported authentication method", 500)
		return false
	}
	if id := current.Credentials[credentialType]; id != "" {
		if m.storage == nil {
			http.Error(w, "The credential service is unavailable", 500)
			return false
		}
		credential, err := m.storage.GetCredential(id)
		if err != nil || credential == nil || credential.Type != credentialType {
			http.Error(w, "Select a valid webhook credential", 500)
			return false
		}
		values = credential.Data
	}
	valid := false
	if mode == "basic" {
		expectedUser, _ := values["user"].(string)
		expectedPassword, _ := values["password"].(string)
		if expectedUser == "" || expectedPassword == "" {
			http.Error(w, "Configure the webhook username and password", 500)
			return false
		}
		user, password, ok := r.BasicAuth()
		valid = ok && subtle.ConstantTimeCompare([]byte(user), []byte(expectedUser)) == 1 && subtle.ConstantTimeCompare([]byte(password), []byte(expectedPassword)) == 1
		if !valid {
			w.Header().Set("WWW-Authenticate", `Basic realm="Deskmation"`)
		}
	} else {
		name, _ := values["name"].(string)
		value, _ := values["value"].(string)
		if name == "" || value == "" {
			http.Error(w, "Configure the webhook header name and value", 500)
			return false
		}
		valid = subtle.ConstantTimeCompare([]byte(r.Header.Get(name)), []byte(value)) == 1
	}
	if !valid {
		http.Error(w, "Webhook authentication failed", http.StatusUnauthorized)
	}
	return valid
}

func webhookBody(current model.Node, raw []byte, parsed interface{}) interface{} {
	if mode, _ := current.Parameters["rawBody"].(bool); mode {
		return string(raw)
	}
	return parsed
}

func webhookHeaders(value interface{}) (map[string]string, error) {
	if value == nil {
		return nil, nil
	}
	object, ok := value.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("Response headers must contain a JSON object")
	}
	headers := map[string]string{}
	for key, value := range object {
		text, ok := value.(string)
		if !ok || strings.ContainsAny(key+text, "\r\n") || key == "" {
			return nil, fmt.Errorf("Response headers must contain valid names and string values")
		}
		headers[key] = text
	}
	return headers, nil
}
