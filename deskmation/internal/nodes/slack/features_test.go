package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"deskmation/internal/model"
)

func TestSlackBlocks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		if len(payload["blocks"].([]interface{})) != 1 {
			t.Errorf("incorrect blocks: %+v", payload)
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	_, err := (&SlackNode{}).Execute(context.Background(), nil, &model.Node{Parameters: map[string]interface{}{"webhookUrl": server.URL, "blocks": `[{"type":"divider"}]`}}, nil)
	if err != nil {
		t.Fatal(err)
	}
}
