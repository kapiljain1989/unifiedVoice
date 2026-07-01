//go:build ignore

package main

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Generates a long-lived service JWT for gateway→agent-engine auth.
// Usage: go run gen-service-token.go <private-key-path> <service-name>
func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: %s <private-key.pem> <service-name>\n", os.Args[0])
		os.Exit(1)
	}

	keyData, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "read key: %v\n", err)
		os.Exit(1)
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		fmt.Fprintf(os.Stderr, "no PEM block found\n")
		os.Exit(1)
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse key: %v\n", err)
		os.Exit(1)
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		fmt.Fprintf(os.Stderr, "key is not RSA\n")
		os.Exit(1)
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"sub":       "service:" + os.Args[2],
		"tenant_id": "_system",
		"org_id":    "_system",
		"roles":     []string{"service"},
		"iss":       "unifiedvoice",
		"aud":       "unifiedvoice-api",
		"iat":       now.Unix(),
		"exp":       now.Add(365 * 24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(rsaKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sign: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(signed)
}
