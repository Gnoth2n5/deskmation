package httprequest

import (
	"context"
	"deskmation/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestOAuthRefreshPersistsAndReusesToken(t *testing.T) {
	var refreshes atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			refreshes.Add(1)
			r.ParseForm()
			if r.PostForm.Get("refresh_token") != "refresh" {
				t.Error("Missing refresh token")
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"access_token":"new","token_type":"Bearer","refresh_token":"next","expires_in":3600}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer new" {
			t.Error("The access token was not used")
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	credential := &model.Credential{ID: "oauth-refresh", Type: "httpOAuth2", Data: map[string]interface{}{"clientId": "client", "clientSecret": "secret", "accessToken": "old", "refreshToken": "refresh", "expiresAt": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "tokenUrl": server.URL + "/token"}}
	execution := model.NewExecutionContext(nil)
	execution.SetCredential(credential.ID, credential.Data)
	execution.LoadCredential = func(string) (*model.Credential, error) { return credential, nil }
	execution.SaveCredential = func(value *model.Credential) error { credential = value; return nil }
	current := &model.Node{Credentials: map[string]string{"httpOAuth2": credential.ID}, Parameters: map[string]interface{}{"url": server.URL + "/data", "method": "GET"}}
	for i := 0; i < 2; i++ {
		if _, err := (&HTTPRequestNode{}).Execute(context.Background(), execution, current, nil); err != nil {
			t.Fatal(err)
		}
	}
	if refreshes.Load() != 1 || credential.Data["refreshToken"] != "next" {
		t.Fatal("The refreshed credential was not reused")
	}
}
func TestOAuth1AndDigestUseChallengeAuthentication(t *testing.T) {
	for _, kind := range []string{"httpOAuth1", "httpDigestAuth"} {
		t.Run(kind, func(t *testing.T) {
			var authorized atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				header := r.Header.Get("Authorization")
				if kind == "httpDigestAuth" && !strings.HasPrefix(header, "Digest ") {
					w.Header().Set("WWW-Authenticate", `Digest realm="example", nonce="nonce", algorithm=SHA-256, qop="auth"`)
					w.WriteHeader(401)
					return
				}
				if kind == "httpOAuth1" && !strings.Contains(header, "oauth_signature=") {
					t.Error("Missing OAuth1 signature")
				}
				authorized.Add(1)
				w.Write([]byte(`{"ok":true}`))
			}))
			defer server.Close()
			execution := model.NewExecutionContext(nil)
			execution.SetCredential(kind, map[string]interface{}{"user": "user", "password": "password", "consumerKey": "consumer", "consumerSecret": "secret", "accessToken": "token", "tokenSecret": "token-secret"})
			_, err := (&HTTPRequestNode{}).Execute(context.Background(), execution, &model.Node{Credentials: map[string]string{kind: kind}, Parameters: map[string]interface{}{"url": server.URL, "method": "GET"}}, nil)
			if err != nil || authorized.Load() != 1 {
				t.Fatalf("Authentication: %v", err)
			}
		})
	}
}
func TestOffsetPagesAndBatchCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("offset") == "0" {
			w.Write([]byte(`{"data":[{"value":1}]}`))
		} else {
			w.Write([]byte(`{"data":[]}`))
		}
	}))
	defer server.Close()
	current := &model.Node{Parameters: map[string]interface{}{"url": server.URL, "method": "GET", "paginate": true, "paginationMode": "offset", "paginationParameter": "offset", "paginationStep": 1, "maxPages": 5, "pageIntervalMs": 0}}
	out, err := (&HTTPRequestNode{}).Execute(context.Background(), model.NewExecutionContext(nil), current, nil)
	if err != nil || len(out[0]) != 1 {
		t.Fatalf("Offset pages: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := pause(ctx, 1000); err != context.Canceled {
		t.Fatal("Pacing did not stop after cancellation")
	}
}
