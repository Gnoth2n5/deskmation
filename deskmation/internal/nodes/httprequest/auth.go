package httprequest

import (
	"context"
	"deskmation/internal/model"
	"fmt"
	"github.com/dghubble/oauth1"
	"github.com/icholy/digest"
	"golang.org/x/oauth2"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
)

var credentialLocks sync.Map

type oauthTransport struct {
	ctx  *model.ExecutionContext
	id   string
	base http.RoundTripper
}

func (t *oauthTransport) token(ctx context.Context, force bool, used string) (string, error) {
	lock, _ := credentialLocks.LoadOrStore(t.id, &sync.Mutex{})
	mutex := lock.(*sync.Mutex)
	mutex.Lock()
	defer mutex.Unlock()
	var credential *model.Credential
	var err error
	if t.ctx.LoadCredential != nil {
		credential, err = t.ctx.LoadCredential(t.id)
		if err != nil {
			return "", fmt.Errorf("The OAuth2 credential could not be loaded")
		}
	} else {
		credential = &model.Credential{ID: t.id, Type: "httpOAuth2", Data: t.ctx.GetCredential(t.id)}
	}
	if credential == nil || credential.Data == nil {
		return "", fmt.Errorf("Select an OAuth2 credential")
	}
	data := credential.Data
	get := func(key string) string { value, _ := data[key].(string); return value }
	token := &oauth2.Token{AccessToken: get("accessToken"), RefreshToken: get("refreshToken"), TokenType: "Bearer"}
	if expiry := get("expiresAt"); expiry != "" {
		token.Expiry, err = time.Parse(time.RFC3339, expiry)
		if err != nil {
			return "", fmt.Errorf("Use an ISO date for OAuth2 token expiry")
		}
	}
	if force {
		if token.Valid() && token.AccessToken != used {
			return token.AccessToken, nil
		}
		token.Expiry = time.Now().Add(-time.Hour)
	}
	if token.Valid() {
		return token.AccessToken, nil
	}
	endpoint, err := url.Parse(get("tokenUrl"))
	if err != nil || endpoint.Host == "" {
		return "", fmt.Errorf("Set a valid OAuth2 token URL")
	}
	host := endpoint.Hostname()
	ip := net.ParseIP(host)
	if endpoint.Scheme != "https" && (endpoint.Scheme != "http" || (host != "localhost" && (ip == nil || !ip.IsLoopback()))) {
		return "", fmt.Errorf("OAuth2 token URLs require HTTPS")
	}
	if token.RefreshToken == "" {
		return "", fmt.Errorf("Set an OAuth2 refresh token")
	}
	style := oauth2.AuthStyleInHeader
	if get("clientAuthentication") == "body" {
		style = oauth2.AuthStyleInParams
	}
	config := oauth2.Config{ClientID: get("clientId"), ClientSecret: get("clientSecret"), Endpoint: oauth2.Endpoint{TokenURL: endpoint.String(), AuthStyle: style}}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Transport: t.base, Timeout: 30 * time.Second})
	next, err := config.TokenSource(ctx, token).Token()
	if err != nil {
		return "", fmt.Errorf("OAuth2 token refresh failed")
	}
	if t.ctx.SaveCredential == nil {
		return "", fmt.Errorf("OAuth2 credential storage is unavailable")
	}
	copy := *credential
	copy.Data = map[string]interface{}{}
	for k, v := range data {
		copy.Data[k] = v
	}
	copy.Data["accessToken"] = next.AccessToken
	copy.Data["refreshToken"] = next.RefreshToken
	copy.Data["expiresAt"] = next.Expiry.UTC().Format(time.RFC3339)
	if next.Expiry.IsZero() {
		copy.Data["expiresAt"] = ""
	}
	if err := t.ctx.SaveCredential(&copy); err != nil {
		return "", fmt.Errorf("The refreshed OAuth2 token could not be saved")
	}
	return next.AccessToken, nil
}
func (t *oauthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.token(req.Context(), false, "")
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.Header = req.Header.Clone()
	clone.Header.Set("Authorization", "Bearer "+token)
	response, err := t.base.RoundTrip(clone)
	if err != nil || response.StatusCode != 401 {
		return response, err
	}
	if req.Body != nil && req.GetBody == nil {
		return response, nil
	}
	token, err = t.token(req.Context(), true, token)
	if err != nil {
		response.Body.Close()
		return nil, err
	}
	io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
	response.Body.Close()
	clone = req.Clone(req.Context())
	clone.Header = req.Header.Clone()
	clone.Header.Set("Authorization", "Bearer "+token)
	if req.GetBody != nil {
		clone.Body, err = req.GetBody()
		if err != nil {
			return nil, err
		}
	}
	return t.base.RoundTrip(clone)
}

func authenticatedTransport(ctx context.Context, execution *model.ExecutionContext, current *model.Node, origin string) (http.RoundTripper, error) {
	base := http.DefaultTransport
	if execution == nil {
		return base, nil
	}
	for _, kind := range []string{"httpOAuth2", "httpOAuth1", "httpDigestAuth"} {
		id := current.Credentials[kind]
		if id == "" {
			continue
		}
		data := execution.GetCredential(id)
		if data == nil {
			return nil, fmt.Errorf("Select a valid HTTP credential")
		}
		get := func(key string) string { v, _ := data[key].(string); return v }
		switch kind {
		case "httpOAuth2":
			return &originTransport{origin: origin, auth: &oauthTransport{ctx: execution, id: id, base: base}, plain: base}, nil
		case "httpDigestAuth":
			return &originTransport{origin: origin, auth: &digest.Transport{Username: get("user"), Password: get("password"), Transport: base, Probe: true}, plain: base}, nil
		case "httpOAuth1":
			config := oauth1.NewConfig(get("consumerKey"), get("consumerSecret"))
			ctx = context.WithValue(ctx, oauth1.HTTPClient, &http.Client{Transport: base})
			return &originTransport{origin: origin, auth: config.Client(ctx, oauth1.NewToken(get("accessToken"), get("tokenSecret"))).Transport, plain: base}, nil
		}
	}
	return base, nil
}

type originTransport struct {
	origin      string
	auth, plain http.RoundTripper
}

func (t *originTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if sameOrigin(t.origin, req.URL.String()) {
		return t.auth.RoundTrip(req)
	}
	clone := req.Clone(req.Context())
	clone.Header = req.Header.Clone()
	clone.Header.Del("Authorization")
	return t.plain.RoundTrip(clone)
}
