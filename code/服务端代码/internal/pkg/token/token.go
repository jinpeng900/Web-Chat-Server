package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Claims struct {
	UserID uint64 `json:"uid"`
	Exp    int64  `json:"exp"`
}

func Generate(userID uint64, secret string, ttlSeconds int64) (string, error) {
	claims := Claims{
		UserID: userID,
		Exp:    time.Now().Add(time.Duration(ttlSeconds) * time.Second).Unix(),
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := base64.RawURLEncoding.EncodeToString(payload)
	sig := sign(body, secret)
	return body + "." + sig, nil
}

func Parse(raw string, secret string) (*Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 2 {
		return nil, errors.New("invalid token")
	}
	if !hmac.Equal([]byte(sign(parts[0], secret)), []byte(parts[1])) {
		return nil, errors.New("invalid token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}
	if claims.UserID == 0 || claims.Exp < time.Now().Unix() {
		return nil, errors.New("token expired")
	}
	return &claims, nil
}

func sign(body string, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	mac.Write([]byte(":"))
	mac.Write([]byte(strconv.Itoa(len(body))))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func Bearer(raw string) string {
	const prefix = "Bearer "
	if strings.HasPrefix(raw, prefix) {
		return strings.TrimSpace(strings.TrimPrefix(raw, prefix))
	}
	return strings.TrimSpace(raw)
}

func Debug(userID uint64, exp int64) string {
	return fmt.Sprintf("uid=%d exp=%d", userID, exp)
}
