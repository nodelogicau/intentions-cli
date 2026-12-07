package mcp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// firmState is what intention_firm carries between asking the person and
// their answer: the terminus and the version and message they were shown.
type firmState struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Message string `json:"message"` // sha256 of the message shown
	// Purpose is the channel that asked: an elicitation's state is answered
	// by the client, a view's by the view, and neither stands in for the other.
	Purpose string `json:"purpose"`
}

// The channels through which the server asks the person.
const (
	purposeElicitation = "elicitation"
	purposeView        = "view"
)

// newStateKey is the per-process key signing request state, so that a client
// cannot present a confirmation for a question this server never asked.
func newStateKey() []byte {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		panic(err)
	}
	return k
}

func digest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (s *Server) mac(body string) string {
	m := hmac.New(sha256.New, s.stateKey)
	m.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// signState encodes st as body.mac.
func (s *Server) signState(st firmState) string {
	b, _ := json.Marshal(st)
	body := base64.RawURLEncoding.EncodeToString(b)
	return body + "." + s.mac(body)
}

// openState verifies and decodes a state signState issued.
func (s *Server) openState(v string) (firmState, bool) {
	var st firmState
	body, sig, ok := strings.Cut(v, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.mac(body))) {
		return st, false
	}
	b, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || json.Unmarshal(b, &st) != nil {
		return st, false
	}
	return st, true
}
