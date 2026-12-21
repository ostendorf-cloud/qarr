// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/qr"
)

//nolint:gosec // G101: these are made up tokens of the tests
const (
	writeToken   = "qarr_write-write-write-write-write-write-1"
	readToken    = "qarr_read-read-read-read-read-read-read-2"
	expiredToken = "qarr_expired-expired-expired-expired-3"
	unknownToken = "qarr_unknown-unknown-unknown-unknown-4"
)

func hashHex(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// tokenFile has a write token, a read token and a token that expired an hour before the clock of
// the harness.
func tokenFile() string {
	return "# the tokens\n" +
		"agent write 2027-06-30T00:00:00Z " + hashHex(writeToken) + "\n" +
		"reader read 2027-06-30T00:00:00Z " + hashHex(readToken) + "\n" +
		"old write 2026-12-20T11:00:00Z " + hashHex(expiredToken) + "\n"
}

func mcpHarness(t *testing.T) *harness {
	t.Helper()
	return newHarness(t, setup{tokens: tokenFile(), keys: []string{goodKey}})
}

// rpc is a JSON-RPC request body.
func rpc(method string, params any) string {
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	return string(body)
}

func callTool(name string, args any) string {
	return rpc("tools/call", map[string]any{"name": name, "arguments": args})
}

// mcpCall posts a body to /v1/mcp with the headers an MCP client sends.
func (h *harness) mcpCall(token, body string, extra ...func(*http.Request)) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.mcpCallFrom(peer, token, body, extra...)
}

func (h *harness) mcpCallFrom(remote, token, body string, extra ...func(*http.Request)) *httptest.ResponseRecorder {
	h.t.Helper()
	r := httptest.NewRequestWithContext(h.t.Context(), http.MethodPost, "/v1/mcp", strings.NewReader(body))
	r.RemoteAddr = remote
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	for _, f := range extra {
		f(r)
	}
	w := httptest.NewRecorder()
	h.api.Handler().ServeHTTP(w, r)
	return w
}

type toolContent struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Data     string `json:"data"`
	MIMEType string `json:"mimeType"`
}

type toolReply struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError"`
}

type rpcReply struct {
	Error  *struct{ Message string } `json:"error"`
	Result json.RawMessage           `json:"result"`
}

// replyOf decodes the JSON-RPC answer of a call that passed the guard.
func replyOf(t *testing.T, w *httptest.ResponseRecorder) rpcReply {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", w.Code, w.Body)
	}
	if got := w.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q, want one JSON body", got)
	}
	var reply rpcReply
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatalf("the answer is not JSON-RPC: %v\n%s", err, w.Body)
	}
	return reply
}

func toolOf(t *testing.T, w *httptest.ResponseRecorder) toolReply {
	t.Helper()
	reply := replyOf(t, w)
	if reply.Error != nil {
		t.Fatalf("a protocol error: %s", reply.Error.Message)
	}
	var tool toolReply
	if err := json.Unmarshal(reply.Result, &tool); err != nil {
		t.Fatalf("the result is not a tool result: %v", err)
	}
	return tool
}

// refusalOf decodes the JSON text of a tool error.
func refusalOf(t *testing.T, tool toolReply) (code string, details map[string]any) {
	t.Helper()
	if !tool.IsError || len(tool.Content) != 1 || tool.Content[0].Type != "text" {
		t.Fatalf("want one text tool error, got %+v", tool)
	}
	var body struct {
		Code    string         `json:"code"`
		Message string         `json:"message"`
		Details map[string]any `json:"details"`
	}
	if err := json.Unmarshal([]byte(tool.Content[0].Text), &body); err != nil {
		t.Fatalf("a tool error is not JSON: %v", err)
	}
	if body.Message == "" {
		t.Fatalf("the refusal has no message: %+v", body)
	}
	return body.Code, body.Details
}

func TestMCP_closed(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{})
	for _, token := range []string{"", writeToken} {
		w := h.mcpCall(token, rpc("tools/list", nil))
		if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("status = %d, WWW-Authenticate = %q", w.Code, w.Header().Get("WWW-Authenticate"))
		}
		if got := problemOf(t, w).Code; got != api.ErrorCodeUnauthenticated {
			t.Fatalf("code = %q", got)
		}
	}
}

func TestMCP_aRefusedTokenIsAnsweredAlike(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	answers := map[string]string{}
	for name, token := range map[string]string{"missing": "", "unknown": unknownToken, "expired": expiredToken, "key": goodKey} {
		w := h.mcpCall(token, rpc("tools/list", nil))
		if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("%s: status = %d, WWW-Authenticate = %q", name, w.Code, w.Header().Get("WWW-Authenticate"))
		}
		problemOf(t, w)
		answers[name] = strings.ReplaceAll(w.Body.String(), w.Header().Get("X-Request-ID"), "ID")
	}
	for name, body := range answers {
		if body != answers["missing"] {
			t.Errorf("%s answers %s, missing answers %s", name, body, answers["missing"])
		}
	}
	// A key is no token and a token is no key.
	if w := h.do(call{key: writeToken, body: hello}); w.Code != http.StatusUnauthorized {
		t.Fatalf("/v1/codes with a token: status = %d, want 401", w.Code)
	}
	if w := h.mcpCall(goodKey, rpc("tools/list", nil)); w.Code != http.StatusUnauthorized {
		t.Fatalf("/v1/mcp with a key: status = %d, want 401", w.Code)
	}
}

func TestMCP_origin(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{tokens: tokenFile(), origins: []string{"https://qarr.de"}})
	with := func(origin string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("Origin", origin) }
	}
	tests := []struct {
		name   string
		extra  []func(*http.Request)
		token  string
		status int
	}{
		{"no origin", nil, writeToken, http.StatusOK},
		{"a listed origin", []func(*http.Request){with("https://qarr.de")}, writeToken, http.StatusOK},
		{"another origin", []func(*http.Request){with("https://evil.example")}, writeToken, http.StatusForbidden},
		{"the origin null", []func(*http.Request){with("null")}, writeToken, http.StatusForbidden},
		{"another scheme", []func(*http.Request){with("http://qarr.de")}, writeToken, http.StatusForbidden},
		{"another origin and no token", []func(*http.Request){with("https://evil.example")}, "", http.StatusForbidden},
		{"a listed origin and no token", []func(*http.Request){with("https://qarr.de")}, "", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		w := h.mcpCall(tt.token, rpc("tools/list", nil), tt.extra...)
		if w.Code != tt.status {
			t.Errorf("%s: status = %d, want %d (%s)", tt.name, w.Code, tt.status, w.Body)
		}
		if tt.status == http.StatusForbidden {
			if got := problemOf(t, w).Code; got != "origin_not_allowed" {
				t.Errorf("%s: code = %q", tt.name, got)
			}
		}
	}

	// With no origin listed, a page may not call at all.
	closed := mcpHarness(t)
	if w := closed.mcpCall(writeToken, rpc("tools/list", nil), with("https://qarr.de")); w.Code != http.StatusForbidden {
		t.Fatalf("no origin listed: status = %d, want 403", w.Code)
	}
}

func TestMCP_failureBudget(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	for i := 1; i <= api.FailuresPerMinute; i++ {
		if w := h.mcpCall(unknownToken, rpc("tools/list", nil)); w.Code != http.StatusUnauthorized {
			t.Fatalf("failed call %d: status = %d, want 401", i, w.Code)
		}
	}
	w := h.mcpCall(unknownToken, rpc("tools/list", nil))
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("the 11th failed call: status = %d, Retry-After = %q, want 429 with one", w.Code, w.Header().Get("Retry-After"))
	}
	if got := problemOf(t, w).Code; got != api.ErrorCodeTooManyRequests {
		t.Fatalf("code = %q", got)
	}
	// The budget is the address's: a valid token meets 429 there too, and another address does not.
	if w := h.mcpCall(writeToken, rpc("tools/list", nil)); w.Code != http.StatusTooManyRequests {
		t.Fatalf("a valid token from an empty address: status = %d, want 429", w.Code)
	}
	if w := h.mcpCallFrom("203.0.113.9:1", writeToken, rpc("tools/list", nil)); w.Code != http.StatusOK {
		t.Fatalf("a valid token from another address: status = %d, want 200", w.Code)
	}
	// The API's budget of that address is untouched.
	if w := h.do(call{key: goodKey, body: hello}); w.Code != http.StatusOK {
		t.Fatalf("an API key from the address of failed MCP calls: status = %d, want 200", w.Code)
	}
	// After a minute a call is back.
	h.clock.advance(time.Minute)
	if w := h.mcpCall(writeToken, rpc("tools/list", nil)); w.Code != http.StatusOK {
		t.Fatalf("after a minute: status = %d, want 200", w.Code)
	}
}

func TestMCP_failureBudgetsAreApart(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	// Failed API calls do not spend from the budget of the MCP endpoint.
	for range api.FailuresPerMinute + 1 {
		h.do(call{key: wrongKey, body: hello})
	}
	if w := h.do(call{key: goodKey, body: hello}); w.Code != http.StatusTooManyRequests {
		t.Fatalf("the API budget is empty: status = %d, want 429", w.Code)
	}
	if w := h.mcpCall(writeToken, rpc("tools/list", nil)); w.Code != http.StatusOK {
		t.Fatalf("an API key failure spent the MCP budget: status = %d", w.Code)
	}
	// And the reverse, from another address.
	other := "203.0.113.20:1"
	for range api.FailuresPerMinute + 1 {
		h.mcpCallFrom(other, unknownToken, rpc("tools/list", nil))
	}
	if w := h.mcpCallFrom(other, writeToken, rpc("tools/list", nil)); w.Code != http.StatusTooManyRequests {
		t.Fatalf("the MCP budget is empty: status = %d, want 429", w.Code)
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/codes", strings.NewReader(hello))
	r.RemoteAddr = other
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+goodKey)
	w := httptest.NewRecorder()
	h.api.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("a failed MCP token spent the API budget: status = %d", w.Code)
	}
}

func TestMCP_callLimit(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	for i := 1; i < api.CallsPerMinute; i++ {
		if w := h.mcpCall(writeToken, callTool("list_guided_kinds", map[string]any{})); w.Code != http.StatusOK {
			t.Fatalf("call %d: status = %d", i, w.Code)
		}
	}
	// A batch of three costs one call.
	batch := callTool("create_codes", map[string]any{"codes": []any{
		map[string]any{"text": "a"}, map[string]any{"text": "b"}, map[string]any{"text": "c"},
	}, "format": "svg"})
	if w := h.mcpCall(writeToken, batch); w.Code != http.StatusOK {
		t.Fatalf("the 60th call: status = %d", w.Code)
	}
	w := h.mcpCall(writeToken, batch)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("the 61st call: status = %d, Retry-After = %q", w.Code, w.Header().Get("Retry-After"))
	}
	// Another token has its own bucket, and a call is back after a second.
	if w := h.mcpCall(readToken, callTool("list_guided_kinds", map[string]any{})); w.Code != http.StatusOK {
		t.Fatalf("another token: status = %d", w.Code)
	}
	h.clock.advance(time.Second)
	if w := h.mcpCall(writeToken, batch); w.Code != http.StatusOK {
		t.Fatalf("a second later: status = %d", w.Code)
	}
	// A refused token never reaches the bucket of a token.
	if w := h.mcpCall(unknownToken, batch); w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestMCP_body(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)

	array := "[" + rpc("tools/list", nil) + "]"
	for _, body := range []string{array, "  \n" + array} {
		w := h.mcpCall(writeToken, body)
		if w.Code != http.StatusBadRequest || problemOf(t, w).Code != api.ErrorCodeInvalidArgument {
			t.Fatalf("an array: status = %d (%s)", w.Code, w.Body)
		}
	}

	big := rpc("tools/call", map[string]any{
		"name": "create_code", "arguments": map[string]any{"text": strings.Repeat("a", 128<<10)},
	})
	w := h.mcpCall(writeToken, big)
	if w.Code != http.StatusRequestEntityTooLarge || problemOf(t, w).Code != api.ErrorCodeRequestTooLarge {
		t.Fatalf("a big body: status = %d", w.Code)
	}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/mcp", http.NoBody)
	r.RemoteAddr = peer
	r.Header.Set("Authorization", "Bearer "+writeToken)
	w = httptest.NewRecorder()
	h.api.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("GET: status = %d, Allow = %q", w.Code, w.Header().Get("Allow"))
	}
	if got := problemOf(t, w).Code; got != api.ErrorCodeMethodNotAllowed {
		t.Fatalf("code = %q", got)
	}

	// A GET without a token is told nothing about the method.
	r = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/mcp", http.NoBody)
	r.RemoteAddr = peer
	w = httptest.NewRecorder()
	h.api.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("GET without a token: status = %d, want 401", w.Code)
	}
}

func TestMCP_protocol(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	init := rpc("initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test", "version": "1"},
	})
	reply := replyOf(t, h.mcpCall(readToken, init))
	var initialized struct {
		ServerInfo   struct{ Name string } `json:"serverInfo"`
		Instructions string                `json:"instructions"`
	}
	if err := json.Unmarshal(reply.Result, &initialized); err != nil || initialized.ServerInfo.Name != "qarr" || initialized.Instructions == "" {
		t.Fatalf("initialize = %s (%v)", reply.Result, err)
	}

	reply = replyOf(t, h.mcpCall(readToken, rpc("tools/list", nil)))
	var listed struct {
		Tools []struct {
			Name        string `json:"name"`
			Annotations struct {
				ReadOnlyHint    bool  `json:"readOnlyHint"`
				DestructiveHint *bool `json:"destructiveHint"`
				OpenWorldHint   *bool `json:"openWorldHint"`
			} `json:"annotations"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(reply.Result, &listed); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
		a := tool.Annotations
		if !a.ReadOnlyHint || a.DestructiveHint == nil || *a.DestructiveHint || a.OpenWorldHint == nil || *a.OpenWorldHint {
			t.Errorf("%s: annotations = %+v", tool.Name, a)
		}
	}
	slices.Sort(names)
	if got, want := strings.Join(names, ","), "create_code,create_codes,list_guided_kinds"; got != want {
		t.Fatalf("tools = %q, want %q", got, want)
	}

	// Each call stands alone: no session ID is set.
	if id := h.mcpCall(readToken, init).Header().Get("Mcp-Session-Id"); id != "" {
		t.Fatalf("a session ID %q was set", id)
	}
}

func TestMCP_scopes(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	code, _ := refusalOf(t, toolOf(t, h.mcpCall(readToken, callTool("create_code", map[string]any{"text": "x"}))))
	if code != "permission_denied" {
		t.Fatalf("a read token on create_code: code = %q", code)
	}
	code, _ = refusalOf(t, toolOf(t, h.mcpCall(readToken, callTool("create_codes", map[string]any{"codes": []any{map[string]any{"text": "x"}}}))))
	if code != "permission_denied" {
		t.Fatalf("a read token on create_codes: code = %q", code)
	}

	tool := toolOf(t, h.mcpCall(readToken, callTool("list_guided_kinds", map[string]any{})))
	if tool.IsError || len(tool.Content) != 1 {
		t.Fatalf("list_guided_kinds with a read token: %+v", tool)
	}
	var listed struct {
		Kinds []struct {
			Kind   string
			Fields []struct{ Key string }
		}
		Style struct {
			Shape       []string
			Default     map[string]any
			MinContrast float64
		}
		Formats  []string
		MaxCodes int
	}
	if err := json.Unmarshal([]byte(tool.Content[0].Text), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Kinds) != 5 || listed.Kinds[0].Kind != "wifi" || len(listed.Kinds[0].Fields) == 0 ||
		len(listed.Style.Shape) != 2 || listed.Style.Default["shape"] != "square" || listed.Style.MinContrast != qr.MinContrast ||
		strings.Join(listed.Formats, ",") != "png,svg" || listed.MaxCodes != 20 {
		t.Fatalf("list_guided_kinds = %s", tool.Content[0].Text)
	}

	// A write token covers read.
	if tool := toolOf(t, h.mcpCall(writeToken, callTool("list_guided_kinds", map[string]any{}))); tool.IsError {
		t.Fatalf("list_guided_kinds with a write token: %+v", tool)
	}
}

func TestMCP_createCode(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)

	t.Run("png", func(t *testing.T) {
		tool := toolOf(t, h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": "https://qarr.de"})))
		if tool.IsError || len(tool.Content) != 2 || tool.Content[0].Type != "text" || tool.Content[1].Type != "image" ||
			tool.Content[1].MIMEType != "image/png" {
			t.Fatalf("answer = %+v", tool)
		}
		var note struct {
			Codes []struct {
				Index         int
				Format, Level string
			}
		}
		if err := json.Unmarshal([]byte(tool.Content[0].Text), &note); err != nil || len(note.Codes) != 1 ||
			note.Codes[0].Format != "png" || note.Codes[0].Level == "" {
			t.Fatalf("note = %s (%v)", tool.Content[0].Text, err)
		}
		raw, err := base64.StdEncoding.DecodeString(tool.Content[1].Data)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		if text, err := qr.Decode(img); err != nil || text != "https://qarr.de" {
			t.Fatalf("the picture reads back as %q (%v)", text, err)
		}
	})

	t.Run("svg", func(t *testing.T) {
		tool := toolOf(t, h.mcpCall(writeToken, callTool("create_code", map[string]any{
			"text": "hi", "format": "svg", "style": map[string]any{"shape": "round", "foreground": "#123456"},
		})))
		if tool.IsError || len(tool.Content) != 2 || tool.Content[1].Type != "text" || !strings.HasPrefix(tool.Content[1].Text, "<svg") ||
			!strings.Contains(tool.Content[1].Text, "#123456") {
			t.Fatalf("answer = %+v", tool)
		}
	})

	t.Run("guided wifi", func(t *testing.T) {
		tool := toolOf(t, h.mcpCall(writeToken, callTool("create_code", map[string]any{
			"kind": "wifi", "fields": map[string]any{"ssid": "Home", "password": "correct horse"},
		})))
		if tool.IsError || len(tool.Content) != 2 {
			t.Fatalf("answer = %+v", tool)
		}
		raw, _ := base64.StdEncoding.DecodeString(tool.Content[1].Data)
		img, err := png.Decode(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		if text, err := qr.Decode(img); err != nil || text != "WIFI:T:WPA;S:Home;P:correct horse;;" {
			t.Fatalf("the picture reads back as %q (%v)", text, err)
		}
	})

	refused := []struct {
		name string
		args map[string]any
		code string
	}{
		{"a bad field", map[string]any{"kind": "tel", "fields": map[string]any{"number": "private-number-0000"}}, "invalid_fields"},
		{"a missing field", map[string]any{"kind": "tel", "fields": map[string]any{}}, "invalid_fields"},
		{"no text", map[string]any{}, "text_required"},
		{"a bad colour", map[string]any{"text": "x", "style": map[string]any{"foreground": "#ffffff"}}, "invalid_configuration"},
		{"a bad format", map[string]any{"text": "x", "format": "gif"}, "unsupported_format"},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			w := h.mcpCall(writeToken, callTool("create_code", tt.args))
			code, details := refusalOf(t, toolOf(t, w))
			if code != tt.code {
				t.Fatalf("code = %q, want %q", code, tt.code)
			}
			if tt.code == "invalid_fields" && len(details) == 0 {
				t.Fatalf("no details for the fields: %s", w.Body)
			}
			if strings.Contains(w.Body.String(), "private-number") {
				t.Fatalf("the refusal repeats a value: %s", w.Body)
			}
		})
	}
}

func TestMCP_createCode_serverFailure(t *testing.T) {
	t.Parallel()

	h := newHarness(t, setup{tokens: tokenFile(), render: func(qr.Config) (*qr.Result, error) {
		return nil, fmt.Errorf("the encoder broke")
	}})
	w := h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": "x"}))
	code, _ := refusalOf(t, toolOf(t, w))
	if code != "internal" || strings.Contains(w.Body.String(), "encoder") {
		t.Fatalf("code = %q, body = %s", code, w.Body)
	}
	if !strings.Contains(h.logs.String(), "the encoder broke") || strings.Contains(h.logs.String(), writeToken) {
		t.Fatalf("the log of a failure holds the cause and no token: %s", h.logs)
	}
	// A batch stops at once on a failure of the server.
	w = h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": []any{map[string]any{"text": "a"}, map[string]any{"text": "b"}}}))
	if code, _ := refusalOf(t, toolOf(t, w)); code != "internal" {
		t.Fatalf("a batch: code = %q", code)
	}
}

func TestMCP_createCodes(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	codes := func(n int) []any {
		list := make([]any, n)
		for i := range list {
			list[i] = map[string]any{"text": fmt.Sprintf("code %d", i)}
		}
		return list
	}

	tool := toolOf(t, h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": codes(20)})))
	if tool.IsError || len(tool.Content) != 21 || tool.Content[0].Type != "text" {
		t.Fatalf("20 codes: %d contents, error %v", len(tool.Content), tool.IsError)
	}
	for i, c := range tool.Content[1:] {
		raw, _ := base64.StdEncoding.DecodeString(c.Data)
		img, err := png.Decode(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		if text, err := qr.Decode(img); err != nil || text != fmt.Sprintf("code %d", i) {
			t.Fatalf("picture %d reads back as %q (%v), the order is kept", i, text, err)
		}
	}

	if code, _ := refusalOf(t, toolOf(t, h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": codes(21)})))); code != "too_many_codes" {
		t.Fatalf("21 codes: code = %q", code)
	}
	if code, _ := refusalOf(t, toolOf(t, h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": []any{}})))); code != "no_codes" {
		t.Fatalf("0 codes: code = %q", code)
	}
	if code, _ := refusalOf(t, toolOf(t, h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": codes(1), "format": "gif"})))); code != "unsupported_format" {
		t.Fatalf("a bad format: code = %q", code)
	}

	bad := codes(3)
	bad[1] = map[string]any{"kind": "tel", "fields": map[string]any{"number": "private-number-0000"}}
	bad[2] = map[string]any{}
	w := h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": bad}))
	tool = toolOf(t, w)
	code, details := refusalOf(t, tool)
	if code != "invalid_codes" || len(details) != 2 || details["1"] == nil || details["2"] == nil || details["0"] != nil {
		t.Fatalf("code = %q, details = %v", code, details)
	}
	if len(tool.Content) != 1 || strings.Contains(w.Body.String(), "image") || strings.Contains(w.Body.String(), "private-number") {
		t.Fatalf("a refused batch holds an image or a value: %s", w.Body)
	}
	one, _ := details["1"].(map[string]any)
	if one["code"] != "invalid_fields" {
		t.Fatalf("the detail of index 1 = %v", one)
	}
}

// auditLines returns the log lines of tool calls.
func auditLines(t *testing.T, h *harness) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(h.logs.String()), "\n") {
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("a log line is no JSON: %q", raw)
		}
		if line["msg"] == "mcp tool call" {
			lines = append(lines, line)
		}
	}
	return lines
}

func TestMCP_audit(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	h.mcpCall(writeToken, rpc("initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test", "version": "1"},
	}))
	h.mcpCall(writeToken, rpc("tools/list", nil))
	h.mcpCall(writeToken, callTool("list_guided_kinds", map[string]any{}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": "secret text 1"}))
	h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": []any{map[string]any{"text": "secret text 2"}, map[string]any{"text": "secret text 3"}}}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": "secret text 4", "format": "gif"}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{"kind": "tel", "fields": map[string]any{"number": "private-number-0000"}}))
	h.mcpCall(readToken, callTool("create_code", map[string]any{"text": "secret text 5"}))
	h.mcpCall(writeToken, callTool("drop_database secret text 6", map[string]any{}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": []string{"not a string"}}))
	h.mcpCall(unknownToken, callTool("create_code", map[string]any{"text": "secret text 7"}))

	want := []struct{ token, tool, outcome string }{
		{"agent", "list_guided_kinds", "ok"},
		{"agent", "create_code", "ok"},
		{"agent", "create_codes", "ok:2"},
		{"agent", "create_code", "refused:unsupported_format"},
		{"agent", "create_code", "refused:invalid_fields"},
		{"reader", "create_code", "denied"},
		{"agent", "unknown", "refused:unknown_tool"},
		{"agent", "create_code", "refused:invalid_arguments"},
	}
	lines := auditLines(t, h)
	if len(lines) != len(want) {
		t.Fatalf("%d audit lines, want %d:\n%s", len(lines), len(want), h.logs)
	}
	for i, w := range want {
		l := lines[i]
		if l["token"] != w.token || l["tool"] != w.tool || l["outcome"] != w.outcome || l["audit"] != true || l["level"] != "INFO" {
			t.Errorf("line %d = %v, want %+v", i, l, w)
		}
		for key := range l {
			switch key {
			case "time", "level", "msg", "audit", "token", "tool", "outcome", "request_id":
			default:
				t.Errorf("line %d has the unexpected field %q", i, key)
			}
		}
	}

	logs := h.logs.String()
	for _, secret := range []string{
		writeToken, readToken, expiredToken, unknownToken, hashHex(writeToken), hashHex(writeToken)[:16], "secret text", "private-number",
		"drop_database", "198.51.100.7", "Bearer", "Authorization", "correct horse",
	} {
		if strings.Contains(logs, secret) {
			t.Fatalf("the log holds %q:\n%s", secret, logs)
		}
	}
}

func TestMCP_metrics(t *testing.T) {
	t.Parallel()

	h := mcpHarness(t)
	h.mcpCall(writeToken, callTool("list_guided_kinds", map[string]any{}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": "a"}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{"text": "b", "format": "svg"}))
	h.mcpCall(writeToken, callTool("create_codes", map[string]any{"codes": []any{map[string]any{"text": "a"}, map[string]any{"kind": "tel", "fields": map[string]any{"number": "+49301234567"}}}, "format": "svg"}))
	h.mcpCall(writeToken, callTool("create_code", map[string]any{}))
	h.mcpCall(readToken, callTool("create_code", map[string]any{"text": "x"}))
	h.mcpCall(writeToken, callTool("nothing", map[string]any{}))
	h.mcpCall(unknownToken, callTool("create_code", map[string]any{"text": "x"}))

	families, err := h.reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			var labels []string
			for _, label := range metric.GetLabel() {
				labels = append(labels, label.GetName()+"="+label.GetValue())
			}
			if counter := metric.GetCounter(); counter != nil {
				got[family.GetName()+"{"+strings.Join(labels, ",")+"}"] = counter.GetValue()
			}
		}
	}
	want := map[string]float64{
		"qarr_mcp_calls_total{outcome=ok,tool=list_guided_kinds}": 1,
		"qarr_mcp_calls_total{outcome=ok,tool=create_code}":       2,
		"qarr_mcp_calls_total{outcome=refused,tool=create_code}":  1,
		"qarr_mcp_calls_total{outcome=denied,tool=create_code}":   1,
		"qarr_mcp_calls_total{outcome=ok,tool=create_codes}":      1,
		"qarr_mcp_calls_total{outcome=refused,tool=unknown}":      1,
		"qarr_mcp_calls_total{outcome=denied,tool=create_codes}":  0,
		"qarr_codes_total{format=png,kind=free}":                  1,
		"qarr_codes_total{format=svg,kind=free}":                  2,
		"qarr_codes_total{format=svg,kind=tel}":                   1,
		"qarr_api_requests_total{code=200,route=/v1/mcp}":         7,
		"qarr_api_requests_total{code=401,route=/v1/mcp}":         1,
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s = %v, want %v", name, got[name], value)
		}
	}
	for name := range got {
		if strings.Contains(name, writeToken) || strings.Contains(name, "agent") || strings.Contains(name, "198.51") {
			t.Fatalf("a label holds a token, a name or an address: %s", name)
		}
	}
}
