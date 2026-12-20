package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"farm2bill/db"
)

func setupSecurityTestDB(t *testing.T) func() {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "farm2bill_sec_*")
	if err != nil {
		t.Fatalf("mkdtemp: %v", err)
	}
	if err := db.InitDB(filepath.Join(tmpDir, "test.db")); err != nil {
		_ = os.RemoveAll(tmpDir)
		t.Fatalf("InitDB: %v", err)
	}
	RevokeAllSessions()
	pinLimiter.mu.Lock()
	pinLimiter.attempts = make(map[string]*pinAttempt)
	pinLimiter.mu.Unlock()
	return func() {
		_ = db.CloseDB()
		_ = os.RemoveAll(tmpDir)
	}
}

func TestMasterRoleMiddlewareDefaultDeny(t *testing.T) {
	cleanup := setupSecurityTestDB(t)
	defer cleanup()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mw := MasterRoleMiddleware(okHandler)

	blocked := []struct{ method, path string }{
		{http.MethodGet, "/api/bills"},
		{http.MethodGet, "/api/dashboard"},
		{http.MethodDelete, "/api/customers/c1"},
		{http.MethodPost, "/api/returns"},
		{http.MethodPut, "/api/products/coco1000"},
		{http.MethodPost, "/api/print-direct"},
		{http.MethodGet, "/api/diagnostics"},
		{http.MethodGet, "/api/autostart"},
		{http.MethodPost, "/api/system/checkpoint"},
		{http.MethodGet, "/api/print-queue"},
		{http.MethodDelete, "/api/print-queue"},
	}
	for _, tc := range blocked {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.RemoteAddr = "192.168.1.50:54321"
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("expected 403 for LAN %s %s, got %d", tc.method, tc.path, rec.Code)
		}
	}

	allowed := []struct{ method, path string }{
		{http.MethodGet, "/api/products"},
		{http.MethodGet, "/api/products/barcode/8901513010001"},
		{http.MethodGet, "/api/categories"},
		{http.MethodGet, "/api/customers/lookup"},
		{http.MethodPost, "/api/bills"},
		{http.MethodPost, "/api/print-queue"},
		{http.MethodGet, "/api/settings"},
		{http.MethodGet, "/api/network-info"},
		{http.MethodPost, "/api/auth/verify"},
	}
	for _, tc := range allowed {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.RemoteAddr = "192.168.1.50:54321"
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("expected 200 for LAN %s %s, got %d", tc.method, tc.path, rec.Code)
		}
	}
}

func TestCORSDeniesExternalOrigin(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mw := CORSMiddleware(okHandler)

	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/api/settings", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("expected empty CORS header for external origin, got %q", got)
	}

	req2 := httptest.NewRequest(http.MethodGet, "http://localhost:8080/api/settings", nil)
	req2.Header.Set("Origin", "http://localhost:8080")
	rec2 := httptest.NewRecorder()
	mw.ServeHTTP(rec2, req2)
	if got := rec2.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:8080" {
		t.Errorf("expected same-origin CORS header, got %q", got)
	}
}

func TestOpaqueSessionTokenAndPinRateLimit(t *testing.T) {
	cleanup := setupSecurityTestDB(t)
	defer cleanup()

	// 1. Settings never returns plaintext masterPin even to localhost
	getReq := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	getReq.RemoteAddr = "127.0.0.1:40000"
	getRec := httptest.NewRecorder()
	HandleSettings(getRec, getReq)
	var s db.Settings
	if err := json.Unmarshal(getRec.Body.Bytes(), &s); err != nil {
		t.Fatalf("unmarshal settings: %v", err)
	}
	if s.MasterPin != "" {
		t.Fatalf("expected masterPin stripped on GET /api/settings, got %q", s.MasterPin)
	}

	// 2. Verify returns opaque token != PIN
	body, _ := json.Marshal(map[string]string{"pin": "1234"})
	vReq := httptest.NewRequest(http.MethodPost, "/api/auth/verify", bytes.NewReader(body))
	vReq.RemoteAddr = "192.168.1.99:50000"
	vRec := httptest.NewRecorder()
	HandleAuthVerify(vRec, vReq)
	if vRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid PIN, got %d: %s", vRec.Code, vRec.Body.String())
	}
	var vr map[string]interface{}
	_ = json.Unmarshal(vRec.Body.Bytes(), &vr)
	tok, _ := vr["token"].(string)
	if tok == "" || tok == "1234" || len(tok) < 32 {
		t.Fatalf("expected opaque random session token, got %q", tok)
	}

	// 3. Raw PIN rejected as X-Admin-Token on LAN; opaque token accepted
	rawPinReq := httptest.NewRequest(http.MethodGet, "/api/bills", nil)
	rawPinReq.RemoteAddr = "192.168.1.99:50001"
	rawPinReq.Header.Set("X-Admin-Token", "1234")
	if HasMasterAuth(rawPinReq) {
		t.Fatal("raw PIN must NOT be accepted as X-Admin-Token")
	}
	tokReq := httptest.NewRequest(http.MethodGet, "/api/bills", nil)
	tokReq.RemoteAddr = "192.168.1.99:50001"
	tokReq.Header.Set("X-Admin-Token", tok)
	if !HasMasterAuth(tokReq) {
		t.Fatal("valid opaque session token should grant Master auth")
	}

	// 4. Rate limit locks out IP after 5 failed attempts
	badBody, _ := json.Marshal(map[string]string{"pin": "9999"})
	for i := 0; i < 5; i++ {
		r := httptest.NewRequest(http.MethodPost, "/api/auth/verify", bytes.NewReader(badBody))
		r.RemoteAddr = "192.168.1.77:60000"
		w := httptest.NewRecorder()
		HandleAuthVerify(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401, got %d", i+1, w.Code)
		}
	}
	r6 := httptest.NewRequest(http.MethodPost, "/api/auth/verify", bytes.NewReader(badBody))
	r6.RemoteAddr = "192.168.1.77:60000"
	w6 := httptest.NewRecorder()
	HandleAuthVerify(w6, r6)
	if w6.Code != http.StatusTooManyRequests {
		t.Fatalf("6th attempt: expected 429 Too Many Requests, got %d", w6.Code)
	}
}

func TestPrintQueueConcurrentStatusSafety(t *testing.T) {
	pq := &PrintQueueManager{jobs: make([]*PrintJob, 0)}
	bill := &db.Bill{ID: "b1", BillNo: "FPO/2026-27/0001"}
	job := pq.Enqueue(bill, "80mm", "127.0.0.1")

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			pq.MarkFailed(job.ID)
		}()
		go func() {
			defer wg.Done()
			pq.MarkCompleted(job.ID)
		}()
		go func() {
			defer wg.Done()
			_ = pq.GetPending()
			_ = pq.GetAll(10)
		}()
	}
	wg.Wait()
}
