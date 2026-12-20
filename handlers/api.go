/* ==========================================================================
   Package handlers — HTTP Response Utilities & Security Middlewares
   
   WHAT IT IS:
     This module provides standardized HTTP helper functions (JSON serialization,
     error formatting, CORS header management) and the Master vs Client Staff
     terminal access control middleware.

   HOW IT WORKS:
     1. JSON() & ErrorJSON() ensure all API responses use consistent UTF-8 JSON payloads.
     2. CORSMiddleware() permits local network requests from mobile phones, tablets,
        and other counter PCs on the same shop Wi-Fi without browser CORS blocks.
     3. MasterRoleMiddleware() inspects the incoming client IP and authorization tokens:
        - Local requests (127.0.0.1, ::1) or requests with a valid X-Admin-Token
          have unrestricted Master access to all accounting, inventory, and exports.
        - Remote Wi-Fi clients (e.g. staff smartphones on http://<ip>:8080) are
          strictly limited to the billing workflow (/api/products GET and /api/bills POST).
        - Any unauthorized attempt by a mobile terminal to alter stock, delete bills,
          view expenses, or export financial data is rejected with HTTP 403 Forbidden.

   FLOW:
     Incoming HTTP Request -> CORSMiddleware -> MasterRoleMiddleware -> Target Handler -> JSON Response
   ========================================================================== */

package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"farm2bill/db"
	"farm2bill/printer"
)

// MasterAdminPIN is the default authorization token for master mode
const MasterAdminPIN = "1234"

const (
	sessionTTL        = 12 * time.Hour
	maxPinAttempts    = 5
	pinLockoutWindow  = 5 * time.Minute
)

type sessionStore struct {
	mu     sync.RWMutex
	tokens map[string]time.Time
}

type pinAttemptTracker struct {
	mu       sync.Mutex
	attempts map[string]*pinAttempt
}

type pinAttempt struct {
	failures    int
	lockedUntil time.Time
}

var (
	masterSessions = &sessionStore{tokens: make(map[string]time.Time)}
	pinLimiter     = &pinAttemptTracker{attempts: make(map[string]*pinAttempt)}
)

func createSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	masterSessions.mu.Lock()
	defer masterSessions.mu.Unlock()
	now := time.Now()
	for k, exp := range masterSessions.tokens {
		if now.After(exp) {
			delete(masterSessions.tokens, k)
		}
	}
	masterSessions.tokens[token] = now.Add(sessionTTL)
	return token, nil
}

func isValidSessionToken(token string) bool {
	token = strings.TrimSpace(token)
	if token == "" {
		return false
	}
	masterSessions.mu.RLock()
	exp, ok := masterSessions.tokens[token]
	masterSessions.mu.RUnlock()
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		masterSessions.mu.Lock()
		delete(masterSessions.tokens, token)
		masterSessions.mu.Unlock()
		return false
	}
	return true
}

func revokeSessionToken(token string) {
	token = strings.TrimSpace(token)
	if token == "" {
		return
	}
	masterSessions.mu.Lock()
	delete(masterSessions.tokens, token)
	masterSessions.mu.Unlock()
}

// RevokeAllSessions invalidates every active LAN Master session token (called when Master PIN changes).
func RevokeAllSessions() {
	masterSessions.mu.Lock()
	masterSessions.tokens = make(map[string]time.Time)
	masterSessions.mu.Unlock()
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func isLoopbackIP(ip string) bool {
	return ip == "127.0.0.1" || ip == "::1" || ip == "localhost"
}

func checkPinRateLimit(ip string) (bool, int) {
	pinLimiter.mu.Lock()
	defer pinLimiter.mu.Unlock()
	a, ok := pinLimiter.attempts[ip]
	if !ok {
		return true, 0
	}
	now := time.Now()
	if !a.lockedUntil.IsZero() && now.Before(a.lockedUntil) {
		secs := int(time.Until(a.lockedUntil).Seconds()) + 1
		return false, secs
	}
	if !a.lockedUntil.IsZero() && now.After(a.lockedUntil) {
		a.failures = 0
		a.lockedUntil = time.Time{}
	}
	return true, 0
}

func recordPinAttempt(ip string, ok bool) {
	pinLimiter.mu.Lock()
	defer pinLimiter.mu.Unlock()
	if ok {
		delete(pinLimiter.attempts, ip)
		return
	}
	a, exists := pinLimiter.attempts[ip]
	if !exists {
		a = &pinAttempt{}
		pinLimiter.attempts[ip] = a
	}
	a.failures++
	if a.failures >= maxPinAttempts {
		a.lockedUntil = time.Now().Add(pinLockoutWindow)
	}
}

func verifyMasterPinConstantTime(entered string) bool {
	active := []byte(strings.TrimSpace(db.GetMasterPin()))
	cand := []byte(strings.TrimSpace(entered))
	if len(active) == 0 || len(cand) != len(active) {
		return false
	}
	return subtle.ConstantTimeCompare(cand, active) == 1
}

// JSON writes a standardized JSON response with specified HTTP status code.
// Flow: sets Content-Type header -> sets Status Code -> encodes data struct to JSON stream.
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Printf("JSON encode error: %v", err)
		}
	}
}

// ErrorJSON formats an error message into a standardized JSON response: {"error": "..."}.
// Flow: constructs map -> forwards to JSON() with appropriate HTTP error code.
func ErrorJSON(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

func isAllowedOrigin(origin, reqHost string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	// Exact same-origin match (works for localhost and LAN IP access)
	if strings.EqualFold(u.Host, reqHost) {
		return true
	}
	// Allow loopback variants on the same port only
	oHost, oPort, oErr := net.SplitHostPort(u.Host)
	if oErr != nil {
		oHost = u.Host
	}
	rHost, rPort, rErr := net.SplitHostPort(reqHost)
	if rErr != nil {
		rHost = reqHost
	}
	if isLoopbackIP(oHost) && isLoopbackIP(rHost) && oPort == rPort {
		return true
	}
	return false
}

// CORSMiddleware permits same-origin and matching loopback requests only,
// blocking cross-site browser requests from external websites.
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Add("Vary", "Origin")

		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin != "" {
			if isAllowedOrigin(origin, r.Host) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Admin-Token")
			} else if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusForbidden)
				return
			}
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// HasMasterAuth checks whether the incoming request originates from localhost
// or carries a valid opaque session token issued by POST /api/auth/verify.
func HasMasterAuth(r *http.Request) bool {
	if isLoopbackIP(clientIP(r)) {
		return true
	}
	return isValidSessionToken(r.Header.Get("X-Admin-Token"))
}

// HandleAuthVerify handles POST /api/auth/verify with per-IP brute-force protection
// and returns an opaque random session token (never echoing the raw PIN).
func HandleAuthVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	ip := clientIP(r)
	if allowed, retrySecs := checkPinRateLimit(ip); !allowed {
		ErrorJSON(w, http.StatusTooManyRequests, fmt.Sprintf("Too many failed PIN attempts. Try again in %d seconds.", retrySecs))
		return
	}
	var req struct {
		PIN string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ErrorJSON(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if verifyMasterPinConstantTime(req.PIN) {
		recordPinAttempt(ip, true)
		token, err := createSessionToken()
		if err != nil {
			ErrorJSON(w, http.StatusInternalServerError, "Failed to issue session token")
			return
		}
		JSON(w, http.StatusOK, map[string]interface{}{
			"ok":        true,
			"token":     token,
			"expiresIn": int(sessionTTL.Seconds()),
		})
		return
	}
	recordPinAttempt(ip, false)
	ErrorJSON(w, http.StatusUnauthorized, "Invalid Master PIN")
}

// HandleAuthStatus handles GET /api/auth/status so clients verify master session without reading masterPin.
func HandleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	JSON(w, http.StatusOK, map[string]bool{
		"isMaster":  HasMasterAuth(r),
		"localhost": isLoopbackIP(clientIP(r)),
	})
}

// HandleAuthLogout handles POST /api/auth/logout to revoke the caller's session token.
func HandleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	revokeSessionToken(r.Header.Get("X-Admin-Token"))
	JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// isStaffAllowedRoute defines the explicit default-deny allow-list for unauthenticated LAN staff terminals.
func isStaffAllowedRoute(method, path string) bool {
	if !strings.HasPrefix(path, "/api/") {
		return true // static assets & logos
	}
	switch {
	case method == http.MethodPost && (path == "/api/auth/verify" || path == "/api/auth/logout"):
		return true
	case method == http.MethodGet && path == "/api/auth/status":
		return true
	case method == http.MethodGet && (path == "/api/settings" || path == "/api/network-info"):
		return true
	case method == http.MethodGet && (path == "/api/products" || strings.HasPrefix(path, "/api/products/barcode/")):
		return true
	case method == http.MethodGet && path == "/api/categories":
		return true
	case method == http.MethodGet && path == "/api/customers/lookup":
		return true
	case method == http.MethodPost && (path == "/api/bills" || path == "/api/print-queue"):
		return true
	default:
		return false
	}
}

// MasterRoleMiddleware enforces a default-deny authorization policy:
// remote LAN terminals can only call the explicit staff billing allow-list
// unless they present a valid session token from POST /api/auth/verify.
func MasterRoleMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !HasMasterAuth(r) && !isStaffAllowedRoute(r.Method, r.URL.Path) {
			ErrorJSON(w, http.StatusForbidden, "Access Denied: This operation is restricted to the Master System host. Enter Master PIN to unlock.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// HandleDiagnostics handles GET /api/diagnostics to report DB, backup, printer, and security health.
func HandleDiagnostics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	diag := db.GetDiagnostics()
	printers, pErr := printer.GetInstalledPrinters()
	diag["printersCount"] = len(printers)
	if pErr != nil {
		diag["printerError"] = pErr.Error()
	}
	defPrinter, _ := printer.GetDefaultPrinterName()
	diag["defaultPrinter"] = defPrinter
	JSON(w, http.StatusOK, diag)
}
