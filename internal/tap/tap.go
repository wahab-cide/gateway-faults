// Package tap is a recording reverse proxy placed on one link (client→gateway or gateway→backend).
//
// It forwards traffic unchanged and logs, per request, the request start, the response
// status, every SSE frame and how the response body ended.
package tap

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/token"
)

type ctxKey struct{}

// New returns a handler that proxies to upstream and logs to ev.
func New(upstream string, ev *event.Writer) (http.Handler, error) {
	u, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	p := httputil.NewSingleHostReverseProxy(u)
	p.FlushInterval = -1                    // forward SSE frames immediately
	p.ErrorLog = log.New(io.Discard, "", 0) // failures are recorded as events instead
	base := p.Director
	p.Director = func(r *http.Request) {
		base(r)
		r.Host = u.Host
	}
	p.ModifyResponse = func(resp *http.Response) error {
		nonce, _ := resp.Request.Context().Value(ctxKey{}).(string)
		ev.Emit(nonce, 0, "resp_start", map[string]any{"status": resp.StatusCode, "content_type": resp.Header.Get("Content-Type")})
		resp.Body = &recorder{rc: resp.Body, ev: ev, nonce: nonce}
		return nil
	}
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		nonce, _ := r.Context().Value(ctxKey{}).(string)
		ev.Emit(nonce, 0, "upstream_error", map[string]any{"err": err.Error()})
		w.WriteHeader(http.StatusBadGateway)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var nonce string
		if r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(body))
			nonce = token.NonceFrom(body)
		}
		ev.Emit(nonce, 0, "req_start", map[string]any{"method": r.Method, "path": r.URL.Path})
		go func() {
			<-r.Context().Done()
			ev.Emit(nonce, 0, "downstream_gone", map[string]any{"err": context.Cause(r.Context()).Error()})
		}()
		p.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, nonce)))
	}), nil
}

// recorder logs SSE frames as they pass and how the body ended.
type recorder struct {
	rc    io.ReadCloser
	ev    *event.Writer
	nonce string
	buf   []byte
	once  sync.Once
}

func (r *recorder) Read(p []byte) (int, error) {
	n, err := r.rc.Read(p)
	if n > 0 {
		r.buf = append(r.buf, p[:n]...)
		r.frames()
	}
	if err == io.EOF {
		r.end(map[string]any{"clean": true, "leftover": len(r.buf)})
	} else if err != nil {
		r.end(map[string]any{"clean": false, "err": err.Error(), "leftover": len(r.buf)})
	}
	return n, err
}

func (r *recorder) frames() {
	for {
		i := bytes.Index(r.buf, []byte("\n\n"))
		if i < 0 {
			return
		}
		frame := string(r.buf[:i])
		r.buf = r.buf[i+2:]
		var data []string
		for _, line := range strings.Split(frame, "\n") {
			if rest, ok := strings.CutPrefix(line, "data:"); ok {
				data = append(data, strings.TrimPrefix(rest, " "))
			}
		}
		if len(data) > 0 {
			r.ev.Emit(r.nonce, 0, "frame", map[string]any{"data": strings.Join(data, "\n")})
		}
	}
}

func (r *recorder) end(d map[string]any) {
	r.once.Do(func() { r.ev.Emit(r.nonce, 0, "resp_end", d) })
}

func (r *recorder) Close() error {
	r.end(map[string]any{"clean": false, "closed_early": true})
	return r.rc.Close()
}
