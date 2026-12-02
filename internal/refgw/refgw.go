// Package refgw contains tiny reference gateways used to validate the harness itself.
//
// Passthrough forwards a stream and lets failures reach the client. NaiveRetry
// reproduces a common bug: on a mid-stream upstream failure it silently re-sends the
// request and keeps streaming, so the client receives the replayed prefix twice.
// The checker must pass the first and flag the second.
package refgw

import (
	"bufio"
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// Passthrough returns a plain streaming reverse proxy to upstream.
func Passthrough(upstream string) (http.Handler, error) {
	u, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	p := httputil.NewSingleHostReverseProxy(u)
	p.FlushInterval = -1
	p.ErrorLog = log.New(io.Discard, "", 0)
	return p, nil
}

// NaiveRetry returns a gateway that retries failed upstream streams up to maxRetries
// times while continuing to write to the same client response.
func NaiveRetry(upstream string, maxRetries int) http.Handler {
	hc := &http.Client{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		flusher, _ := w.(http.Flusher)
		started := false
		for attempt := 0; attempt <= maxRetries; attempt++ {
			req, _ := http.NewRequestWithContext(r.Context(), r.Method, upstream+r.URL.Path, bytes.NewReader(body))
			req.Header = r.Header.Clone()
			resp, err := hc.Do(req)
			if err != nil {
				continue
			}
			if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
				resp.Body.Close()
				continue
			}
			if !started {
				for k, v := range resp.Header {
					w.Header()[k] = v
				}
				w.WriteHeader(resp.StatusCode)
				started = true
			}
			br := bufio.NewReader(resp.Body)
			ok := false
			for {
				line, err := br.ReadBytes('\n')
				if len(line) > 0 {
					w.Write(line)
					if flusher != nil {
						flusher.Flush()
					}
					if bytes.HasPrefix(line, []byte("data: [DONE]")) {
						ok = true
					}
				}
				if err != nil {
					break
				}
			}
			resp.Body.Close()
			if ok || r.Context().Err() != nil {
				return
			}
		}
		if !started {
			http.Error(w, `{"error":{"message":"upstream failed"}}`, http.StatusBadGateway)
		}
	})
}
