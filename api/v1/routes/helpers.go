package authgateway

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const (
	jwtSecret = "your_secret_key_here"
	issuer    = "your_issuer_here"
	audience  = "your_audience_here"
)

func generateToken(claims map[string]interface{}) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func validateToken(tokenString string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC);!ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	if err!= nil {
		return nil, err
	}
	if!token.Valid {
		return nil, err
	}
	return token.Claims.(jwt.MapClaims), nil
}

func generateNonce() (string, error) {
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err!= nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(nonce), nil
}

func validateNonce(nonceString string, expectedNonce string) error {
	if nonceString!= expectedNonce {
		return http.StatusUnauthorized
	}
	return nil
}

func getTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func getAuthHeader(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts)!= 2 || parts[0]!= "Bearer" {
		return ""
	}
	return parts[1]
}