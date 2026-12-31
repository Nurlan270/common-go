package jwt

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManager struct {
	cfg Config
}

func NewTokenManager(cfg Config) (*TokenManager, error) {
	defCfg := buildDefaultConfig()

	if cfg.Issuer != "" {
		defCfg.Issuer = cfg.Issuer
	}

	if cfg.Secret != "" {
		defCfg.Secret = cfg.Secret
	}

	if cfg.AccessTTL != 0 {
		defCfg.AccessTTL = cfg.AccessTTL
	}

	if cfg.RefreshTTL != 0 {
		defCfg.RefreshTTL = cfg.RefreshTTL
	}

	if defCfg.Secret == "" {
		return nil, ErrMissingSecret
	}

	return &TokenManager{cfg: defCfg}, nil
}

var signingMethod = jwt.SigningMethodHS256

type Claims = jwt.MapClaims

type AccessToken struct {
	Value     string
	ExpiresIn time.Duration
}

type RefreshToken struct {
	Value     string
	Hash      string
	ExpiresIn time.Duration
}

type TokenPair struct {
	AccessToken  AccessToken
	RefreshToken RefreshToken
}

// Generate generates token pair containing access token with provided claims and refresh token.
//
// This method can be called without specifying any claims, in which case only default claims
// will be applied to final access token. Default claims to be applied: "exp", "nbf", "iat", "iss".
func (m *TokenManager) Generate(c ...Claims) (TokenPair, error) {
	//	default claims
	claims := jwt.MapClaims{
		"exp": time.Now().Add(m.cfg.AccessTTL).Unix(),
		"nbf": time.Now().Unix(),
		"iat": time.Now().Unix(),
		"iss": m.cfg.Issuer,
	}

	//	add custom claims if any
	if len(c) > 0 {
		for k, v := range c[0] {
			claims[k] = v
		}
	}

	token := jwt.NewWithClaims(signingMethod, claims)

	accessToken, err := token.SignedString([]byte(m.cfg.Secret))
	if err != nil {
		return TokenPair{}, fmt.Errorf("jwt: failed to sign access token: %w", err)
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return TokenPair{}, fmt.Errorf("jwt: failed to generate refresh token: %w", err)
	}

	return TokenPair{
		AccessToken: AccessToken{
			Value:     accessToken,
			ExpiresIn: m.cfg.AccessTTL,
		},
		RefreshToken: RefreshToken{
			Value:     refreshToken,
			Hash:      m.HashToken(refreshToken),
			ExpiresIn: m.cfg.RefreshTTL,
		},
	}, nil
}

// Parse parses provided tokenString and fetches its claims.
func (m *TokenManager) Parse(tokenString string) (Claims, error) {
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{signingMethod.Alg()}),
		jwt.WithIssuer(m.cfg.Issuer),
		jwt.WithExpirationRequired(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuedAt(),
	}

	keyFunc := func(token *jwt.Token) (any, error) {
		return []byte(m.cfg.Secret), nil
	}

	token, err := jwt.Parse(tokenString, keyFunc, opts...)
	if err != nil {
		return nil, ErrTokenInvalid
	} else if !token.Valid {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(Claims)
	if !ok {
		return nil, ErrMalformedClaims
	}

	return claims, nil
}

// HashToken hashes provided token using SHA256 hashing algorithm.
func (m *TokenManager) HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func generateRefreshToken() (string, error) {
	// 32 random bytes = 256 bits of entropy.
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}
