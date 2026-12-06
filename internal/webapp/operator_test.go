// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp_test

import (
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/govue/operator"
	"github.com/ostendorf-cloud/qarr/internal/webapp"
)

// placeholderTag is the tag web/index.html carries. Every page of the build
// has it.
const placeholderTag = `<meta name="qarr-operator" content="__QARR_OPERATOR__">`

// legalTokens is what the prerender writes into the imprint and the privacy
// page for operator.Fill: text tokens, with the phone as an optional line.
const legalTokens = `<address>__GOVUE_OPERATOR_NAME__<br>__GOVUE_OPERATOR_STREET__<br>` +
	`__GOVUE_OPERATOR_POSTAL_CODE__ __GOVUE_OPERATOR_CITY__` +
	`__GOVUE_OPERATOR_BEGIN_PHONE__<br>__GOVUE_OPERATOR_PHONE____GOVUE_OPERATOR_END_PHONE__` +
	`<br>__GOVUE_OPERATOR_EMAIL__</address>`

// filledFixtureTokens is legalTokens filled with fixtureOperator.
const filledFixtureTokens = `<address>Erika Mustermann<br>Musterstrasse 12<br>10115 Berlin` +
	`<br>+49 30 1234567<br>operator@example.test</address>`

// fixtureOperator is an invented operator on the reserved example.test domain.
var fixtureOperator = operator.Operator{
	Name:       "Erika Mustermann",
	Street:     "Musterstrasse 12",
	PostalCode: "10115",
	City:       "Berlin",
	Email:      "operator@example.test",
	Phone:      "+49 30 1234567",
}

// injectedTag is the tag the server serves for the fixture operator.
func injectedTag(t *testing.T, op operator.Operator) string {
	t.Helper()
	value, err := op.AttributeValue()
	if err != nil {
		t.Fatalf("AttributeValue: %v", err)
	}
	return strings.Replace(placeholderTag, "__QARR_OPERATOR__", value, 1)
}

// handlerFor builds the handler for dist and the operator, failing the test on
// an error.
func handlerFor(t *testing.T, dist fs.FS, op operator.Operator) http.Handler {
	t.Helper()
	h, err := webapp.Handler(dist, &url.URL{Scheme: "https", Host: "qarr.test"}, op, testLogger(), nil, nil)
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}
	return h
}

func TestHandler_WritesTheOperatorIntoEveryPage(t *testing.T) {
	t.Parallel()

	h := handlerFor(t, siteFS(), fixtureOperator)
	want := injectedTag(t, fixtureOperator)
	for _, path := range []string{"/de/", "/en/", "/de/imprint", "/en/imprint", "/de/privacy", "/en/privacy"} {
		body := get(t, h, path, nil).Body.String()
		if !strings.Contains(body, want) {
			t.Errorf("GET %s = %q, want the operator tag %q", path, body, want)
		}
		if strings.Contains(body, "__QARR_OPERATOR__") {
			t.Errorf("GET %s still carries the placeholder", path)
		}
	}
}

func TestHandler_EscapesTheOperatorForTheAttribute(t *testing.T) {
	t.Parallel()

	op := fixtureOperator
	op.Name = `Erika "Quote" <b>Mustermann</b> & Sohn`
	body := get(t, handlerFor(t, siteFS(), op), "/de/imprint", nil).Body.String()

	// The attribute ends where the page wrote it: no raw quote, angle bracket
	// or ampersand of a value reaches the markup.
	start := strings.Index(body, `content="`)
	if start < 0 {
		t.Fatalf("no operator tag in %q", body)
	}
	attr := body[start+len(`content="`):]
	end := strings.Index(attr, `"`)
	if end < 0 {
		t.Fatalf("operator attribute is not closed in %q", body)
	}
	attr = attr[:end]
	// The JSON escapes angle brackets and the ampersand, the attribute
	// escaping covers the quotes of the JSON itself.
	for _, raw := range []string{"<", ">", "& "} {
		if strings.Contains(attr, raw) {
			t.Errorf("attribute %q holds the raw %q", attr, raw)
		}
	}
	for _, escaped := range []string{"&#34;", "u003cb", "u0026"} {
		if !strings.Contains(attr, escaped) {
			t.Errorf("attribute %q lacks %q", attr, escaped)
		}
	}
	if strings.Contains(body, "<b>Mustermann") {
		t.Errorf("page %q carries the value as markup", body)
	}
}

func TestHandler_RefusesAnInvalidOperator(t *testing.T) {
	t.Parallel()

	cases := map[string]operator.Operator{
		"empty":       {},
		"no name":     withField(fixtureOperator, func(o *operator.Operator) { o.Name = "" }),
		"placeholder": withField(fixtureOperator, func(o *operator.Operator) { o.City = "[City]" }),
		"bad email":   withField(fixtureOperator, func(o *operator.Operator) { o.Email = "operator" }),
	}
	for name, op := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := webapp.Handler(siteFS(), &url.URL{Scheme: "https", Host: "qarr.test"}, op, testLogger(), nil, nil)
			if err == nil {
				t.Fatal("Handler returned no error")
			}
			if strings.Contains(err.Error(), fixtureOperator.Street) {
				t.Errorf("error repeats a value: %v", err)
			}
		})
	}
}

func TestHandler_RefusesAPageWithoutThePlaceholder(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"index.html", "de/index.html", "en/imprint/index.html", "de/privacy/index.html"} {
		dist := siteFS()
		dist[name] = &fstest.MapFile{Data: []byte("a page that lost its operator tag")}
		_, err := webapp.Handler(dist, &url.URL{Scheme: "https", Host: "qarr.test"}, fixtureOperator, testLogger(), nil, nil)
		if err == nil {
			t.Errorf("%s without the placeholder: Handler returned no error", name)
		}
	}
}

func TestHandler_LeavesAssetsAsBuilt(t *testing.T) {
	t.Parallel()

	rec := get(t, handlerFor(t, siteFS(), fixtureOperator), "/assets/app.js", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "console.log(2)" {
		t.Errorf("GET /assets/app.js = %d %q, want the file as built", rec.Code, rec.Body.String())
	}
}

// TestHandler_NamesTheOperatorInTheLegalPagesWithoutScripts reads the served
// HTML as a client without JavaScript does: the text is all there is, and it
// holds the name and the address.
func TestHandler_NamesTheOperatorInTheLegalPagesWithoutScripts(t *testing.T) {
	t.Parallel()

	h := handlerFor(t, siteFS(), fixtureOperator)
	for _, path := range []string{"/de/imprint", "/en/imprint", "/de/privacy", "/en/privacy"} {
		body := get(t, h, path, nil).Body.String()
		for _, want := range []string{
			fixtureOperator.Name,
			fixtureOperator.Street,
			fixtureOperator.PostalCode + " " + fixtureOperator.City,
			fixtureOperator.Email,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s lacks %q in %q", path, want, body)
			}
		}
		if strings.Contains(body, "__GOVUE_OPERATOR_") {
			t.Errorf("GET %s still carries a token: %q", path, body)
		}
	}
}

func TestHandler_LeavesAnOptionalLineOutWhenItIsEmpty(t *testing.T) {
	t.Parallel()

	op := withField(fixtureOperator, func(o *operator.Operator) { o.Phone = "" })
	body := get(t, handlerFor(t, siteFS(), op), "/en/imprint", nil).Body.String()
	if strings.Contains(body, "__GOVUE_OPERATOR_") || strings.Contains(body, "+49") {
		t.Errorf("body = %q, want no token and no phone line", body)
	}
	if !strings.Contains(body, "10115 Berlin<br>operator@example.test") {
		t.Errorf("body = %q, want the line removed with its break", body)
	}
}

func TestHandler_EscapesTheOperatorForTheText(t *testing.T) {
	t.Parallel()

	op := withField(fixtureOperator, func(o *operator.Operator) { o.Name = `Erika <b>Mustermann</b> & Sohn` })
	body := get(t, handlerFor(t, siteFS(), op), "/de/privacy", nil).Body.String()
	if strings.Contains(body, "<b>Mustermann") || !strings.Contains(body, "Erika &lt;b&gt;Mustermann&lt;/b&gt; &amp; Sohn") {
		t.Errorf("body = %q, want the name as escaped text", body)
	}
}

func TestHandler_RefusesALegalPageWithoutTokens(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"de/imprint/index.html", "en/imprint/index.html", "de/privacy/index.html", "en/privacy/index.html"} {
		dist := siteFS()
		dist[name] = &fstest.MapFile{Data: []byte("a page without tokens" + placeholderTag)}
		_, err := webapp.Handler(dist, &url.URL{Scheme: "https", Host: "qarr.test"}, fixtureOperator, testLogger(), nil, nil)
		if err == nil {
			t.Errorf("%s without tokens: Handler returned no error", name)
		}
	}
}

func withField(op operator.Operator, change func(*operator.Operator)) operator.Operator {
	change(&op)
	return op
}
