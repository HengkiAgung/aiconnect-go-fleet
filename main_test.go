// The server through its HTTP handler: the handshake, the tools, wrong arguments and refused requests.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(body, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "http://fleet.test/api/mcp", strings.NewReader(body))
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, r)
	return w
}

type toolAnswer struct {
	Result struct {
		IsError bool
		Content []struct{ Text string }
	}
	Error *rpcError
}

func call(t *testing.T, name, args string) toolAnswer {
	t.Helper()
	var a toolAnswer
	w := post(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+name+`","arguments":`+args+`}}`, "")
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestInitializeNegotiatesTheRevision(t *testing.T) {
	for asked, want := range map[string]string{"2025-03-26": "2025-03-26", "2099-01-01": "2025-06-18"} {
		w := post(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+asked+`"}}`, "")
		if !strings.Contains(w.Body.String(), `"protocolVersion":"`+want+`"`) {
			t.Errorf("asked %s: %s", asked, w.Body)
		}
	}
}

func TestServiceDueSortsTheMostOverdueFirst(t *testing.T) {
	var got struct{ Due []Due }
	if err := json.Unmarshal([]byte(call(t, "service_due", `{"withinHours":"0"}`).Result.Content[0].Text), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Due) != 2 || got.Due[0].Code != "DT-102" || got.Due[0].HoursLeft != -25 || got.Due[1].Code != "EX-202" {
		t.Errorf("got %+v", got.Due)
	}
}

func TestWrongArgumentsReachTheModelAsToolErrors(t *testing.T) {
	for _, c := range [][2]string{
		{"service_due", `{"withinHours":"soon"}`}, {"service_due", `{"withinHours":"NaN"}`},
		{"service_due", `{"withinHours":-1}`}, {"list_units", `{"type":"boat"}`},
		{"list_units", `{"status":3}`}, {"unit_history", `{"code":"DT-999"}`}, {"unit_history", `{}`},
	} {
		if a := call(t, c[0], c[1]); !a.Result.IsError || a.Error != nil {
			t.Errorf("%s %s: %+v", c[0], c[1], a)
		}
	}
}

func TestUnknownToolIsAProtocolError(t *testing.T) {
	if a := call(t, "delete_unit", `{}`); a.Error == nil || a.Error.Code != invalidParams {
		t.Errorf("got %+v", a)
	}
}

func TestHTTPAnswers(t *testing.T) {
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	for _, c := range []struct {
		name, body, origin string
		status             int
	}{
		{"own origin", ping, "http://fleet.test", 200},
		{"another site", ping, "https://other.example", 403},
		{"notification", `{"jsonrpc":"2.0","method":"notifications/initialized"}`, "", 202},
		{"broken JSON", `{`, "", 400},
	} {
		if w := post(c.body, c.origin); w.Code != c.status {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.status)
		}
	}
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/mcp", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d", w.Code)
	}
}
