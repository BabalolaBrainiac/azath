// gen_keypair generates an Ed25519 keypair for Azath license signing.
// Run once offline: go run ./internal/licensing/gen_keypair/
// Store the private key in CCI context "azath-signing" as COSIGN_LICENSE_PRIVATE_KEY.
// Commit only pubkey.pem.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate key: %v\n", err)
		os.Exit(1)
	}

	// Encode public key as PKIX PEM
	pubBytes, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal public key: %v\n", err)
		os.Exit(1)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})

	// Encode private key as PKCS8 PEM
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal private key: %v\n", err)
		os.Exit(1)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privBytes})

	// Write pubkey to disk (committed to repo)
	if err := os.WriteFile("internal/licensing/pubkey.pem", pubPEM, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write pubkey.pem: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("pubkey.pem written to internal/licensing/pubkey.pem (commit this)")
	fmt.Println()
	fmt.Println("=== PRIVATE KEY (store in CCI context azath-signing as LICENSE_SIGNING_KEY) ===")
	fmt.Println("Do NOT commit this key.")
	fmt.Println()
	fmt.Print(string(privPEM))
}
