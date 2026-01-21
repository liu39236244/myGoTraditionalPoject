package handler

import (
	"io"
	"net/http"
	"strings"

	"api-gateway/internal/svc"
)

func adminProxyHandler(svc *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		targetURL := "http://127.0.0.1:8880"

		path := strings.TrimPrefix(r.URL.Path, "/api")
		fullURL := targetURL + path

		if r.URL.RawQuery != "" {
			fullURL += "?" + r.URL.RawQuery
		}

		proxyReq, err := http.NewRequest(r.Method, fullURL, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		for key, values := range r.Header {
			for _, value := range values {
				proxyReq.Header.Add(key, value)
			}
		}

		for key, values := range r.URL.Query() {
			for _, value := range values {
				proxyReq.URL.Query().Add(key, value)
			}
		}

		client := &http.Client{}
		resp, err := client.Do(proxyReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}
