package unitpost

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// Each call's route, and a word this version doesn't know, handed on as text.
func TestContactChecks(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"chk_1","email_check":{"state":"a_new_state","coverage":"a_new_coverage"}}`)
	}))
	defer srv.Close()
	ctx := context.Background()
	contacts := NewWithOptions(Options{APIKey: "test_key", BaseURL: srv.URL, HTTPClient: srv.Client()}).Contacts
	checked, err := contacts.CheckEmail(ctx, map[string]any{"email": "a@b.com", "deep_check": true})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"state": "a_new_state", "coverage": "a_new_coverage"}
	if got := checked.(map[string]any)["email_check"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("email_check=%v", got)
	}
	contacts.CancelEmailCheck(ctx, "con_1")
	contacts.Checks.Create(ctx, map[string]any{"all": true})
	contacts.Checks.Start(ctx, "chk_1")
	contacts.Checks.Get(ctx, "chk_1")
	contacts.Checks.List(ctx, map[string]string{"limit": "5"})
	contacts.Checks.Cancel(ctx, "chk_1")
	routes := []string{
		"POST /api/v1/contacts/check-email",
		"POST /api/v1/contacts/con_1/email-check/cancel",
		"POST /api/v1/contacts/checks",
		"POST /api/v1/contacts/checks/chk_1/start",
		"GET /api/v1/contacts/checks/chk_1",
		"GET /api/v1/contacts/checks?limit=5",
		"POST /api/v1/contacts/checks/chk_1/cancel",
	}
	if !reflect.DeepEqual(seen, routes) {
		t.Fatalf("seen=%q", seen)
	}
}
