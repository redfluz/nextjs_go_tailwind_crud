package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const developmentKey = "local-development-key-change-me"

// Sign creates the signed cookie value used by the HTTP API and realtime server.
func Sign(userID, expiresAt int64) string {
	payload := fmt.Sprintf("%d:%d", userID, expiresAt)
	key := os.Getenv("APP_KEY")
	if key == "" {
		key = developmentKey
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(payload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload + ":" + signature))
}

// UserID validates a signed session cookie and returns its unexpired user ID.
func UserID(value string) (int64, bool) {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(string(decoded), ":")
	if len(parts) != 3 {
		return 0, false
	}
	userID, userIDError := strconv.ParseInt(parts[0], 10, 64)
	expiresAt, expirationError := strconv.ParseInt(parts[1], 10, 64)
	if userIDError != nil || expirationError != nil || userID < 1 || expiresAt < time.Now().Unix() {
		return 0, false
	}
	return userID, hmac.Equal([]byte(value), []byte(Sign(userID, expiresAt)))
}
