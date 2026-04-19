package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

type ProxyHandler struct {
	AuditChan chan<-string
	Limiter   *Limiter
	Proxy     *httputil.ReverseProxy
}

func NewProxyHandler(targetURL string, auditChan chan<- string, limiter *Limiter) (*ProxyHandler, error) {
	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, err
	}

	return &ProxyHandler{
		AuditChan: auditChan,
		Limiter:   limiter,
		Proxy:     httputil.NewSingleHostReverseProxy(target),
	}, nil
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// get user id 
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		userID = "anonymous"
	}

	// todo ip rate limit?

	// security checks
	if !h.runSecurityChecks(r) {
		http.Error(w, "Security Validation Failed", http.StatusForbidden)
		return
	}

	// user rate limit check
	if !h.Limiter.Allow(userID) {
		http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		return
	}

	// send log to audit channel if its full drop log and continue 
	select {
	case h.AuditChan <- fmt.Sprintf("User: %s | Path: %s | Method: %s", userID, r.URL.Path, r.Method):
	default:
		// increment dropped log metric and expose metric to get scraped 
	}

	// send request to backend
	h.Proxy.ServeHTTP(w, r)
}

func (h *ProxyHandler) runSecurityChecks(r *http.Request) bool {
	var wg sync.WaitGroup
	results := make(chan bool, 2)

	wg.Add(2)
	go func() {
		defer wg.Done()
		results <- checkSignature(r.Header.Get("Authorization"))
	}()
	go func() {
		defer wg.Done()
		results <- checkBlacklist(r.RemoteAddr)
	}()

	// wait for all checks to finish
	wg.Wait()
	close(results)

	// check if passed
	for pass := range results {
		if !pass {
			return false
		}
	}
	return true
}