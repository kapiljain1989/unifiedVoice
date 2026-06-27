package auth

import (
	"crypto/rsa"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwt.RegisteredClaims
	TenantID    string   `json:"tenant_id"`
	OrgID       string   `json:"org_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// JWTIssuer creates signed JWT tokens. Single Responsibility: only token creation.
type JWTIssuer struct {
	privateKey *rsa.PrivateKey
	issuer     string
	audience   string
}

func NewJWTIssuer(privateKey *rsa.PrivateKey, issuer, audience string) *JWTIssuer {
	return &JWTIssuer{
		privateKey: privateKey,
		issuer:     issuer,
		audience:   audience,
	}
}

func (j *JWTIssuer) Issue(userID, tenantID, orgID string, roles, permissions []string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   userID,
			Audience:  jwt.ClaimStrings{j.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        fmt.Sprintf("jti_%d", now.UnixNano()),
		},
		TenantID:    tenantID,
		OrgID:       orgID,
		Roles:       roles,
		Permissions: permissions,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(j.privateKey)
}

// LocalJWTValidator validates JWT tokens locally using the RSA public key.
// Implements the TokenValidator interface (Dependency Inversion).
type LocalJWTValidator struct {
	publicKey *rsa.PublicKey
	issuer    string
	audience  string
}

func NewLocalJWTValidator(publicKey *rsa.PublicKey, issuer, audience string) *LocalJWTValidator {
	return &LocalJWTValidator{
		publicKey: publicKey,
		issuer:    issuer,
		audience:  audience,
	}
}

func (v *LocalJWTValidator) ValidateJWT(tokenString string) (*UserContext, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return v.publicKey, nil
	},
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return &UserContext{
		UserID:      claims.Subject,
		TenantID:    claims.TenantID,
		OrgID:       claims.OrgID,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
	}, nil
}

// LoadRSAPrivateKey parses a PEM-encoded RSA private key.
func LoadRSAPrivateKey(pemData []byte) (*rsa.PrivateKey, error) {
	key, err := jwt.ParseRSAPrivateKeyFromPEM(pemData)
	if err != nil {
		return nil, fmt.Errorf("parsing RSA private key: %w", err)
	}
	return key, nil
}

// LoadRSAPublicKey parses a PEM-encoded RSA public key.
func LoadRSAPublicKey(pemData []byte) (*rsa.PublicKey, error) {
	key, err := jwt.ParseRSAPublicKeyFromPEM(pemData)
	if err != nil {
		return nil, fmt.Errorf("parsing RSA public key: %w", err)
	}
	return key, nil
}
