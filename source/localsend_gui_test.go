package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLSGUIAuthorization(t *testing.T) {
	for _, tc := range []struct {
		role, addr string
		code       int
	}{{"write", "127.0.0.1:1234", 403}, {"local", "192.168.1.2:1234", 403}, {"local", "127.0.0.1:1234", 400}} {
		a := &app{sessions: map[string]time.Time{"token": time.Now().Add(time.Hour)}, sessionDetails: map[string]sessionDetail{"token": {Role: tc.role}}}
		r := httptest.NewRequest("POST", "http://localhost/api/localsend-gui", strings.NewReader(`{"op":"send","files":[]}`))
		r.RemoteAddr = tc.addr
		r.AddCookie(&http.Cookie{Name: cookieName, Value: "token"})
		w := httptest.NewRecorder()
		a.lsGUI(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s %s: %d", tc.role, tc.addr, w.Code)
		}
	}
}
