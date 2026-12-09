// Package legacyauth signs session tokens for the legacy dashboard.
package legacyauth

import (
	jwt "github.com/dgrijalva/jwt-go"
)

// SignSession returns a signed HS256 token for the given subject.
func SignSession(subject, key string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": subject,
	})
	return token.SignedString([]byte(key))
}
