package main

import (
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"time"
)

type healthResponse struct {
	Status        string            `json:"status"`
	Service       string            `json:"service"`
	PublicBaseURL string            `json:"public_base_url"`
	Endpoints     map[string]string `json:"endpoints"`
}

func newMux(publicBaseURL string) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, healthResponse{
			Status:        "ok",
			Service:       "tlp-bridge",
			PublicBaseURL: publicBaseURL,
			Endpoints: map[string]string{
				"jobber_oauth_callback": publicBaseURL + "/oauth/jobber/callback",
				"qbo_oauth_callback":    publicBaseURL + "/oauth/qbo/callback",
				"twilio_sms_webhook":    publicBaseURL + "/webhooks/twilio/sms",
				"twilio_voice_webhook":  publicBaseURL + "/webhooks/twilio/voice",
			},
		})
	})

	mux.HandleFunc("GET /oauth/jobber/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errCode := q.Get("error"); errCode != "" {
			writeHTML(w, http.StatusBadRequest, "Jobber OAuth Error",
				fmt.Sprintf("Authorization returned an error: <code>%s</code>.", html.EscapeString(errCode)))
			return
		}
		if q.Get("code") == "" || q.Get("state") == "" {
			writeHTML(w, http.StatusBadRequest, "Jobber OAuth Callback",
				"Missing required <code>code</code> or <code>state</code> parameter. Token exchange is not enabled yet.")
			return
		}
		writeHTML(w, http.StatusOK, "Jobber OAuth Callback Reached",
			"Callback endpoint is live. Token exchange will be wired once OAuth state validation and secret storage are authorized.")
	})

	mux.HandleFunc("GET /oauth/qbo/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errCode := q.Get("error"); errCode != "" {
			writeHTML(w, http.StatusBadRequest, "QuickBooks OAuth Error",
				fmt.Sprintf("Authorization returned an error: <code>%s</code>.", html.EscapeString(errCode)))
			return
		}
		if q.Get("code") == "" || q.Get("state") == "" || q.Get("realmId") == "" {
			writeHTML(w, http.StatusBadRequest, "QuickBooks OAuth Callback",
				"Missing required <code>code</code>, <code>state</code>, or <code>realmId</code> parameter.")
			return
		}
		writeHTML(w, http.StatusOK, "QuickBooks OAuth Callback Reached",
			"Callback endpoint is live. Token exchange will be wired once QBO sandbox credentials are authorized.")
	})

	mux.HandleFunc("POST /webhooks/twilio/sms", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Twilio-Signature") == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing X-Twilio-Signature header"})
			return
		}
		// Full HMAC signature validation and draft storage will be wired once Twilio credentials are authorized.
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Response></Response>`))
	})

	mux.HandleFunc("POST /webhooks/twilio/voice", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "voice webhook reserved for Phase 2"})
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeHTML(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>%s</title><style>body{font-family:-apple-system,sans-serif;max-width:560px;margin:64px auto;padding:0 20px;line-height:1.5;color:#111}code{background:#f3f4f6;padding:2px 6px;border-radius:4px}</style></head><body><h1>%s</h1><p>%s</p></body></html>`,
		html.EscapeString(title), html.EscapeString(title), message)
}

func main() {
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3456"
	}
	publicBaseURL := os.Getenv("PUBLIC_BASE_URL")
	if publicBaseURL == "" {
		publicBaseURL = "https://tlp-dev.5dlabs.ai"
	}

	addr := host + ":" + port
	srv := &http.Server{
		Addr:              addr,
		Handler:           newMux(publicBaseURL),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("tlp-bridge listening on http://%s (planned public base: %s)", addr, publicBaseURL)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
