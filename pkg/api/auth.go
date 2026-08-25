package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type signinRequest struct {
	Password string `json:"password"`
}

type tokenClaims struct {
	Hash string `json:"hash"`
	Exp  int64  `json:"exp"`
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	pass := authPassword
	if req.Password != pass {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Неверный пароль"})
		return
	}

	token, err := makeToken(pass)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := authPassword
		if pass != "" {
			cookie, err := r.Cookie("token")
			if err != nil || !validToken(cookie.Value, pass) {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Authentification required"})
				return
			}
		}

		next(w, r)
	}
}

func makeToken(pass string) (string, error) {
	header, err := encodeJWTPart(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", err
	}

	payload, err := encodeJWTPart(tokenClaims{
		Hash: passwordHash(pass),
		Exp:  time.Now().Add(8 * time.Hour).Unix(),
	})
	if err != nil {
		return "", err
	}

	unsigned := header + "." + payload
	return unsigned + "." + signToken(unsigned, pass), nil
}

func validToken(token, pass string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}

	unsigned := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(signToken(unsigned, pass))) {
		return false
	}

	var claims tokenClaims
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return false
	}

	return claims.Hash == passwordHash(pass) && claims.Exp >= time.Now().Unix()
}

func encodeJWTPart(data any) (string, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func signToken(unsigned, pass string) string {
	mac := hmac.New(sha256.New, []byte(pass))
	mac.Write([]byte(unsigned))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func passwordHash(pass string) string {
	sum := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(sum[:])
}
