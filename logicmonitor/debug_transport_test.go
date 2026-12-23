package logicmonitor

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The debug log shows method, URL, status and body, and never the Authorization header.
func TestDebugTransportLogsNoHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	defer srv.Close()
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(io.Discard)

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/santaba/rest/setting/datasources/5", strings.NewReader(`{"name":"x"}`))
	req.Header.Set("Authorization", "Bearer secret-token-123")
	resp, err := (&debugTransport{next: http.DefaultTransport}).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	got := out.String()
	for _, want := range []string{"PUT", "/setting/datasources/5", "-> 418", `{"name":"x"}`} {
		if !strings.Contains(got, want) {
			t.Errorf("log %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, "secret-token-123") || strings.Contains(got, "Bearer") {
		t.Errorf("log leaks the Authorization header: %q", got)
	}
}
