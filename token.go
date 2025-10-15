package auth

import (
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	FirebaseCertURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"
	FirebaseIssuer  = "https://securetoken.google.com"
)

var (
	cachedKeys  map[string]*rsa.PublicKey
	cacheExpiry time.Time
	cacheMutex  sync.RWMutex
)

type Claims struct {
	jwt.RegisteredClaims
	UserID           string `json:"user_document_id"`
	Email            string `json:"email"`
	FirebaseUserID   string `json:"user_id"`
	Role             string `json:"role"`
	EmailVerified    bool   `json:"email_verified"`
	OnboardingStatus string `json:"onboarding_status"`
}

func VerifyToken(r *http.Request, firebaseProjectID string) (*jwt.Token, *Claims, error) {
	segments := strings.Split(r.Header.Get("Authorization"), " ")
	if len(segments) < 2 {
		return nil, nil, errors.New("unexpected bearer token")
	}

	unverifiedToken, _ := jwt.Parse(segments[1], nil, jwt.WithoutClaimsValidation())
	if unverifiedToken == nil {
		return nil, nil, errors.New("unexpected bearer token")
	}
	kid, ok := unverifiedToken.Header["kid"].(string)
	if !ok || kid == "" {
		return nil, nil, errors.New("missing kid in token header")
	}

	keys, err := getFirebasePublicKeys()
	if err != nil {
		return nil, nil, err
	}

	pubKey, ok := keys[kid]
	if !ok {
		return nil, nil, fmt.Errorf("no key found for kid: %s", kid)
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(segments[1], claims, func(t *jwt.Token) (interface{}, error) {
		return pubKey, nil
	}, jwt.WithAudience(firebaseProjectID), jwt.WithIssuer(FirebaseIssuer+"/"+firebaseProjectID))
	if err != nil || !token.Valid {
		return nil, nil, fmt.Errorf("invalid token: %w", err)
	}

	return token, claims, nil
}

// getFirebasePublicKeys fetches and caches Firebase JWT public keys
func getFirebasePublicKeys() (map[string]*rsa.PublicKey, error) {
	cacheMutex.RLock()
	if time.Now().Before(cacheExpiry) && cachedKeys != nil {
		defer cacheMutex.RUnlock()
		return cachedKeys, nil
	}
	cacheMutex.RUnlock()

	// Upgrade to write lock
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	// Double-check if another goroutine refreshed the keys while we waited
	if time.Now().Before(cacheExpiry) && cachedKeys != nil {
		return cachedKeys, nil
	}

	resp, err := http.Get(FirebaseCertURL)
	if err != nil {
		return nil, fmt.Errorf("fetching public keys: %w", err)
	}
	defer resp.Body.Close()

	var keyMap map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&keyMap); err != nil {
		return nil, fmt.Errorf("decoding key set: %w", err)
	}

	newKeys := make(map[string]*rsa.PublicKey)
	for kid, pem := range keyMap {
		pubKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(pem))
		if err != nil {
			return nil, fmt.Errorf("parsing public key for kid %s: %w", kid, err)
		}
		newKeys[kid] = pubKey
	}

	cachedKeys = newKeys
	cacheExpiry = time.Now().Add(1 * time.Hour)

	return cachedKeys, nil
}
