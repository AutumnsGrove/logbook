package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/assist"
	"github.com/AutumnsGrove/logbook/internal/server"
	"github.com/AutumnsGrove/logbook/internal/store"
)

type assistant struct{ err error }

func (a assistant) Status(context.Context) (assist.Status, error) {
	return assist.Status{Configured: true, On: true, CapUSD: 5}, nil
}

func (a assistant) Read(context.Context, string, string) (assist.Reading, error) {
	return assist.Reading{Weight: 2, NeedsQuestions: true}, a.err
}

func (a assistant) Interview(context.Context, string, []assist.Turn) (assist.Draft, error) {
	return assist.Draft{Title: "Sort out the garage", Question: "When?"}, a.err
}

func ask(t *testing.T, h http.Handler, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), method, "http://localhost"+path, strings.NewReader(body))
	req.Header.Set("Origin", "http://localhost")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func TestAssistRoutes(t *testing.T) {
	h := server.New(server.Config{Assistant: assistant{}})
	for _, tc := range []struct{ method, path, body, want string }{
		{"GET", "/api/assist", "", `"configured":true`},
		{"POST", "/api/assist/read", `{"text":"x","today":"2031-01-06"}`, `"needs_questions":true`},
		{"POST", "/api/assist/interview", `{"today":"2031-01-06","turns":[{"who":"you","text":"x"}]}`, `"question":"When?"`},
	} {
		if code, body := ask(t, h, tc.method, tc.path, tc.body); code != 200 || !strings.Contains(body, tc.want) {
			t.Errorf("%s: %d %s", tc.path, code, body)
		}
	}
	for err, want := range map[error]int{
		assist.ErrNotConfigured: 503, assist.ErrOff: 503, assist.ErrPaused: 503, assist.ErrModel: 502,
		store.Invalid("no"): 400,
	} {
		h := server.New(server.Config{Assistant: assistant{err}})
		if code, body := ask(t, h, "POST", "/api/assist/read", `{"text":"x","today":"2031-01-06"}`); code != want {
			t.Errorf("%v: %d %s", err, code, body)
		}
	}
}

func TestAssistWithoutAModel(t *testing.T) {
	h := server.New(server.Config{})
	if code, body := ask(t, h, "GET", "/api/assist", ""); code != 200 || !strings.Contains(body, `"configured":false`) {
		t.Fatalf("%d %s", code, body)
	}
	if code, _ := ask(t, h, "POST", "/api/assist/read", `{}`); code != 503 {
		t.Fatal(code)
	}
}

func TestTheLongestAllowedInterviewFits(t *testing.T) {
	turns := make([]string, 12)
	for i := range turns {
		turns[i] = `{"who":"you","text":"` + strings.Repeat("庭", 500) + `"}`
	}
	h := server.New(server.Config{Assistant: assistant{}})
	body := `{"today":"2031-01-06","turns":[` + strings.Join(turns, ",") + `]}`
	if code, got := ask(t, h, "POST", "/api/assist/interview", body); code != 200 {
		t.Fatalf("%d %s", code, got)
	}
}
