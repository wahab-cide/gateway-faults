// Package token defines the self-describing tokens the mock backend emits.
//
// Every generated token encodes which request, which upstream attempt and which
// position it is, e.g. "<r1-0007:2:13> ". Any duplication, loss, reordering or
// cross-talk is therefore visible in the text a client receives, even if a
// gateway re-chunks the stream.
package token

import (
	"fmt"
	"regexp"
	"strconv"
)

// Tok is one decoded token.
type Tok struct {
	Nonce   string
	Attempt int
	Index   int
}

var (
	tokRe   = regexp.MustCompile(`<([A-Za-z0-9_-]+):(\d+):(\d+)>`)
	nonceRe = regexp.MustCompile(`nonce=([A-Za-z0-9_-]+)`)
)

// Format renders the text of token index for (nonce, attempt).
func Format(nonce string, attempt, index int) string {
	return fmt.Sprintf("<%s:%d:%d> ", nonce, attempt, index)
}

// Parse extracts all tokens from s in order.
func Parse(s string) []Tok {
	var out []Tok
	for _, m := range tokRe.FindAllStringSubmatch(s, -1) {
		a, _ := strconv.Atoi(m[2])
		i, _ := strconv.Atoi(m[3])
		out = append(out, Tok{Nonce: m[1], Attempt: a, Index: i})
	}
	return out
}

// Prompt is the user message the load generator sends; it carries the nonce in-band
// so it survives gateways that drop custom headers.
func Prompt(nonce string) string {
	return "nonce=" + nonce + " Generate tokens."
}

// NonceFrom finds the nonce in a raw request body.
func NonceFrom(body []byte) string {
	if m := nonceRe.FindSubmatch(body); m != nil {
		return string(m[1])
	}
	return ""
}
