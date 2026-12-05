package api

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
)

var secretTextRE = regexp.MustCompile(`(?i)((?:\?|&|\\u0026)(?:value|token|password|source_token|source_password|client_secret|code_verifier|refresh_token|access_token)=)[^&\\\s"]+`)

// secretQueryKeys are query parameters whose values must never reach a log
// or an error string. GitVerse puts an Actions secret in the "value" query
// parameter, so a raw URL is a credential.
var secretQueryKeys = map[string]struct{}{
	"value":           {},
	"token":           {},
	"source_token":    {},
	"password":        {},
	"source_password": {},
	"client_secret":   {},
	"code":            {},
	"code_verifier":   {},
	"refresh_token":   {},
	"access_token":    {},
}

// secretJSONKeys are the same idea for JSON bodies, including a migration
// request that carries the source host's token.
var secretJSONKeys = map[string]struct{}{
	"value":           {},
	"token":           {},
	"source_token":    {},
	"password":        {},
	"source_password": {},
	"client_secret":   {},
	"code_verifier":   {},
	"refresh_token":   {},
	"access_token":    {},
}

// RedactText strips secret query values that a server echoed inside a message.
func RedactText(s string) string {
	return secretTextRE.ReplaceAllString(s, "${1}***")
}

// RedactURL returns raw with secret query values replaced. A URL that does
// not parse is returned unchanged: it is not a request we built.
func RedactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery == "" {
		return raw
	}
	q := u.Query()
	changed := false
	for key := range q {
		if _, ok := secretQueryKeys[strings.ToLower(key)]; ok {
			q.Set(key, "***")
			changed = true
		}
	}
	if !changed {
		return raw
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// RedactBody returns body with secret JSON fields replaced. Non-JSON is
// returned as-is so an error page is still readable.
func RedactBody(body []byte) []byte {
	body = bytes.TrimSpace(body)
	if len(body) == 0 || (body[0] != '{' && body[0] != '[') {
		return body
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return body
	}
	redactValue(v)
	out, err := json.Marshal(v)
	if err != nil {
		return body
	}
	return out
}

func redactValue(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if s, ok := child.(string); ok {
				if _, secret := secretJSONKeys[strings.ToLower(k)]; secret {
					t[k] = "***"
					continue
				}
				t[k] = RedactText(s)
				continue
			}
			redactValue(child)
		}
	case []any:
		for _, child := range t {
			redactValue(child)
		}
	}
}
