package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var (
	ErrMalformedToken = errors.New("malformed token")
	ErrBadSignature   = errors.New("bad token signature")
	ErrExpiredToken   = errors.New("token expired")
)

// Claims is the JWT payload for an access token.
type Claims struct {
	Sub    string `json:"sub"`    // account id
	Handle string `json:"handle"` // pseudonymous handle
	Iat    int64  `json:"iat"`
	Exp    int64  `json:"exp"`
}

// fixed HS256 header, base64url-encoded once.
var jwtHeader = b64(`{"alg":"HS256","typ":"JWT"}`)

// SignAccess issues an HS256 JWT valid for ttl.
func SignAccess(secret, accountID, handle string, ttl time.Duration, now time.Time) (string, error) {
	c := Claims{
		Sub:    accountID,
		Handle: handle,
		Iat:    now.Unix(),
		Exp:    now.Add(ttl).Unix(),
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	signingInput := jwtHeader + "." + base64.RawURLEncoding.EncodeToString(payload)
	sig := sign(signingInput, secret)
	return signingInput + "." + sig, nil
}

// ParseAccess verifies signature + expiry and returns the claims.
func ParseAccess(secret, token string, now time.Time) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrMalformedToken
	}
	signingInput := parts[0] + "." + parts[1]
	expected := sign(signingInput, secret)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(parts[2])) != 1 {
		return nil, ErrBadSignature
	}

	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrMalformedToken
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, ErrMalformedToken
	}
	if now.Unix() >= c.Exp {
		return nil, ErrExpiredToken
	}
	return &c, nil
}

func sign(input, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func b64(s string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(s))
}
