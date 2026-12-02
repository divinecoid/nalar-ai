// keygen prints fresh secrets for deployment: the master encryption key, the session secret,
// and a URL-safe database password.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"nalar-ai/backend/internal/crypto"
)

func main() {
	pw := make([]byte, 24)
	_, _ = rand.Read(pw)
	fmt.Println("NALAR_ENCRYPTION_KEY=" + crypto.GenerateKey())
	fmt.Println("NALAR_JWT_SECRET=" + crypto.GenerateKey())
	fmt.Println("POSTGRES_PASSWORD=" + hex.EncodeToString(pw)) // hex: safe inside DATABASE_URL
}
