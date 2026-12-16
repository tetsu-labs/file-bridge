package main

import (
	"net/http"
	"time"
)

type securityEvent struct {
	Time   time.Time `json:"time"`
	Action string    `json:"action"`
	IP     string    `json:"ip"`
	Role   string    `json:"role,omitempty"`
}

// Caller holds a.mu. Never accepts credentials, cookie values or request bodies.
func (a *app) auditLocked(action, ip, role string) {
	if len(a.securityEvents) >= 512 {
		copy(a.securityEvents, a.securityEvents[1:])
		a.securityEvents = a.securityEvents[:511]
	}
	a.securityEvents = append(a.securityEvents, securityEvent{time.Now().UTC(), action, ip, role})
}

func (a *app) securityAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, 405, "Method not allowed")
		return
	}
	c, err := r.Cookie(cookieName)
	if err != nil || !ipOf(r).IsLoopback() {
		fail(w, 403, "Local administrator required")
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.sessionDetails[c.Value].Role != "local" || !time.Now().Before(a.sessions[c.Value]) {
		fail(w, 403, "Local administrator required")
		return
	}
	reply(w, 200, append([]securityEvent{}, a.securityEvents...))
}
