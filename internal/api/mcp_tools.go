// SPDX-License-Identifier: Apache-2.0

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
)

// MaxCodes is how many codes one call of create_codes may make.
const MaxCodes = 20

// Codes of refusals the HTTP API has no use for. The rest come from classify, so a rule has one
// body.
const (
	codePermissionDenied = "permission_denied"
	codeUnsupportedFmt   = "unsupported_format"
	codeNoCodes          = "no_codes"
	codeTooManyCodes     = "too_many_codes"
	codeInvalidCodes     = "invalid_codes"
)

const (
	formatPNG = "png"
	formatSVG = "svg"
)

// StyleSpec is how a code looks. An omitted field keeps its default: square modules, #000000 on
// #ffffff.
type StyleSpec struct {
	Shape      *string `json:"shape,omitempty" jsonschema:"square or round"`
	Foreground *string `json:"foreground,omitempty" jsonschema:"colour of the modules, #rrggbb or #rgb"`
	Background *string `json:"background,omitempty" jsonschema:"colour behind the code, #rrggbb or #rgb, or an empty string for a transparent one"`
}

// CodeSpec is one code: free text, or a guided kind and its fields.
type CodeSpec struct {
	Kind   string            `json:"kind,omitempty" jsonschema:"a guided kind: wifi, vcard, event, tel or sepa. Leave it out for free text"`
	Text   string            `json:"text,omitempty" jsonschema:"the text to encode, used when kind is not a guided kind"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"the fields of the guided kind, see list_guided_kinds. Only strings count"`
	Style  *StyleSpec        `json:"style,omitempty"`
}

// CreateCodeInput is the input of create_code.
type CreateCodeInput struct {
	Kind   string            `json:"kind,omitempty" jsonschema:"a guided kind: wifi, vcard, event, tel or sepa. Leave it out for free text"`
	Text   string            `json:"text,omitempty" jsonschema:"the text to encode, used when kind is not a guided kind"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"the fields of the guided kind, see list_guided_kinds. Only strings count"`
	Style  *StyleSpec        `json:"style,omitempty"`
	Format string            `json:"format,omitempty" jsonschema:"png (default) or svg"`
}

// CreateCodesInput is the input of create_codes.
type CreateCodesInput struct {
	Codes  []CodeSpec `json:"codes" jsonschema:"the codes to make, at most 20, answered in this order"`
	Format string     `json:"format,omitempty" jsonschema:"png (default) or svg, for every code"`
}

// toolRefusal is the body of a tool error: a code, a short message and, for a guided kind or a
// batch, details. It never repeats a value of the request.
type toolRefusal struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// toolRun is a tool body: it answers a call and says how it went, for the audit.
type toolRun[In any] func(context.Context, In) (*mcp.CallToolResult, string)

// tools is the set of tools of one call: the token that calls and the logger of the request.
type tools struct {
	api    *API
	logger *slog.Logger
}

// addTools registers the tools for one token.
func (a *API) addTools(srv *mcp.Server, caller mcpCaller, logger *slog.Logger) {
	t := tools{api: a, logger: logger}
	annotations := &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: new(false), OpenWorldHint: new(false)}

	mcp.AddTool(srv, &mcp.Tool{
		Name:        toolListKinds,
		Description: "List the guided kinds with their fields, the default style and the limits. Needs the read scope.",
		Annotations: annotations,
	}, guarded(caller, config.ScopeRead, toolRun[struct{}](t.listKinds)))

	mcp.AddTool(srv, &mcp.Tool{
		Name: toolCreateCode,
		Description: "Make one QR code from free text or a guided kind. The answer is a PNG image or an SVG text, " +
			"and a note on the error correction level. A code that does not read back is refused. Needs the write scope.",
		Annotations: annotations,
	}, guarded(caller, config.ScopeWrite, toolRun[CreateCodeInput](t.createCode)))

	mcp.AddTool(srv, &mcp.Tool{
		Name: toolCreateCodes,
		Description: fmt.Sprintf("Make up to %d QR codes in one call. Either every code is made or none is, "+
			"and a refusal names the index of each code that failed. Needs the write scope.", MaxCodes),
		Annotations: annotations,
	}, guarded(caller, config.ScopeWrite, toolRun[CreateCodesInput](t.createCodes)))
}

// guarded wraps a tool body in the scope check. The body runs only when the token covers the
// scope. The outcome goes to the audit middleware, which writes the line: this function never
// does, so a call is recorded once.
func guarded[In any](caller mcpCaller, need config.Scope, run toolRun[In]) mcp.ToolHandlerFor[In, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		var (
			res     *mcp.CallToolResult
			outcome string
		)
		if caller.scope.Covers(need) {
			res, outcome = run(ctx, in)
		} else {
			res = failure(toolRefusal{Code: codePermissionDenied, Message: "this token may not call this tool"})
			outcome = outcomeDenied
		}
		if box, ok := ctx.Value(outcomeKey{}).(*callOutcome); ok {
			box.outcome = outcome
		}
		return res, nil, nil
	}
}

// listKinds answers the guided kinds, the defaults and the limits.
func (t tools) listKinds(_ context.Context, _ struct{}) (*mcp.CallToolResult, string) {
	return textResult(map[string]any{
		"kinds": guided.Kinds(),
		"style": map[string]any{
			"shape":         []qr.Shape{qr.ShapeSquare, qr.ShapeRound},
			"default":       qr.DefaultStyle(),
			"minContrast":   qr.MinContrast,
			"transparentBg": "an empty background string",
		},
		"formats":  []string{formatPNG, formatSVG},
		"maxCodes": MaxCodes,
	}), "ok"
}

func (t tools) createCode(ctx context.Context, in CreateCodeInput) (*mcp.CallToolResult, string) {
	format, ok := chooseFormat(in.Format)
	if !ok {
		return t.refuse(ctx, toolRefusal{Code: codeUnsupportedFmt, Message: "format must be png or svg"}, nil)
	}
	res, err := t.draw(CodeSpec{Kind: in.Kind, Text: in.Text, Fields: in.Fields, Style: in.Style})
	if err != nil {
		return t.refuseClassified(ctx, classify(err))
	}
	content, err := answer([]*qr.Result{res}, format)
	if err != nil {
		return t.refuseClassified(ctx, refusal{code: ErrorCodeInternal, cause: err})
	}
	t.api.metrics.drawn(res.Kind, format)
	return &mcp.CallToolResult{Content: content}, "ok"
}

func (t tools) createCodes(ctx context.Context, in CreateCodesInput) (*mcp.CallToolResult, string) {
	format, ok := chooseFormat(in.Format)
	switch {
	case !ok:
		return t.refuse(ctx, toolRefusal{Code: codeUnsupportedFmt, Message: "format must be png or svg"}, nil)
	case len(in.Codes) == 0:
		return t.refuse(ctx, toolRefusal{Code: codeNoCodes, Message: "codes must hold at least one code"}, nil)
	case len(in.Codes) > MaxCodes:
		return t.refuse(ctx, toolRefusal{Code: codeTooManyCodes, Message: fmt.Sprintf("codes must hold at most %d codes", MaxCodes)}, nil)
	}

	drawn := make([]*qr.Result, 0, len(in.Codes))
	failed := map[string]any{}
	for i, spec := range in.Codes {
		res, err := t.draw(spec)
		if err != nil {
			refused := classify(err)
			if problems[refused.code].status >= http.StatusInternalServerError {
				return t.refuseClassified(ctx, refused)
			}
			failed[strconv.Itoa(i)] = classifiedBody(refused)
			continue
		}
		drawn = append(drawn, res)
	}
	if len(failed) > 0 {
		return t.refuse(ctx, toolRefusal{
			Code: codeInvalidCodes, Message: "some codes are not valid, none was made", Details: failed,
		}, nil)
	}
	content, err := answer(drawn, format)
	if err != nil {
		return t.refuseClassified(ctx, refusal{code: ErrorCodeInternal, cause: err})
	}
	for _, res := range drawn {
		t.api.metrics.drawn(res.Kind, format)
	}
	return &mcp.CallToolResult{Content: content}, "ok:" + strconv.Itoa(len(drawn))
}

// draw makes one code through the rules of the HTTP API: qr.ParseAt reads the configuration the
// share link carries and a.render draws it and checks that it reads back. The spec is written as
// that configuration, so no rule is copied.
func (t tools) draw(spec CodeSpec) (*qr.Result, error) {
	raw := map[string]any{"v": qr.Version}
	if spec.Kind != "" {
		raw["kind"] = spec.Kind
	}
	if spec.Text != "" {
		raw["text"] = spec.Text
	}
	if spec.Fields != nil {
		raw["fields"] = spec.Fields
	}
	if spec.Style != nil {
		raw["style"] = spec.Style
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("write the configuration: %w", err)
	}
	cfg, err := qr.ParseAt(body, t.api.now())
	if err != nil {
		return nil, err
	}
	return t.api.render(cfg)
}

// chooseFormat reads the format of an answer. Empty is PNG.
func chooseFormat(format string) (string, bool) {
	switch format {
	case "", formatPNG:
		return formatPNG, true
	case formatSVG:
		return formatSVG, true
	default:
		return "", false
	}
}

// answer is a note on every code and then the codes, in the order asked. A PNG is an image, an
// SVG is its text.
func answer(results []*qr.Result, format string) ([]mcp.Content, error) {
	type note struct {
		Index    int      `json:"index"`
		Format   string   `json:"format"`
		Level    qr.Level `json:"level"`
		Adjusted []string `json:"adjusted,omitempty"`
	}
	notes := make([]note, len(results))
	pictures := make([]mcp.Content, len(results))
	for i, res := range results {
		notes[i] = note{Index: i, Format: format, Level: res.Level, Adjusted: res.Adjusted}
		if format == formatSVG {
			pictures[i] = &mcp.TextContent{Text: res.SVG()}
			continue
		}
		png, err := res.PNG()
		if err != nil {
			return nil, fmt.Errorf("encode png: %w", err)
		}
		pictures[i] = &mcp.ImageContent{Data: png, MIMEType: mimePNG}
	}
	summary := textResult(map[string]any{"codes": notes}).Content
	return append(summary, pictures...), nil
}

// classifiedBody is the tool refusal of a classified error: the code and title of the HTTP API and,
// for a guided kind, the refused fields by key.
func classifiedBody(refused refusal) toolRefusal {
	info, ok := problems[refused.code]
	if !ok {
		refused.code, info = ErrorCodeInternal, problems[ErrorCodeInternal]
	}
	body := toolRefusal{Code: string(refused.code), Message: info.title}
	if len(refused.fields) > 0 {
		body.Details = make(map[string]any, len(refused.fields))
		for key, field := range refused.fields {
			body.Details[key] = field
		}
	}
	return body
}

// refuseClassified answers a refusal that classify made.
func (t tools) refuseClassified(ctx context.Context, refused refusal) (*mcp.CallToolResult, string) {
	return t.refuse(ctx, classifiedBody(refused), refused.cause)
}

// refuse answers a tool error. A server side failure is logged with its cause and the caller gets
// the generic message. The outcome is the code, never a message or a value of the request.
func (t tools) refuse(ctx context.Context, body toolRefusal, cause error) (*mcp.CallToolResult, string) {
	if info, ok := problems[ErrorCode(body.Code)]; ok && info.status >= http.StatusInternalServerError {
		t.logger.ErrorContext(ctx, "an MCP tool could not answer", "code", body.Code, "error", cause)
	}
	return failure(body), "refused:" + body.Code
}

// textResult is a JSON text answer.
func textResult(v any) *mcp.CallToolResult {
	body, err := json.Marshal(v)
	if err != nil {
		return failure(toolRefusal{Code: string(ErrorCodeInternal), Message: "the answer could not be written"})
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}
}

// failure is a tool error whose text is the refusal as JSON.
func failure(r toolRefusal) *mcp.CallToolResult {
	body, err := json.Marshal(r)
	if err != nil {
		body = []byte(`{"code":"internal","message":"the refusal could not be written"}`)
	}
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}
}
