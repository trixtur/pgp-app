package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
)

const defaultB64Path = "/secret.png.b64" // set SECRET_B64_PATH to override

// Minimal UI
var pageTmpl = template.Must(template.New("idx").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>PGP Encryptor</title>
  <style>
    body{font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;margin:2rem;max-width:900px}
    .card{border:1px solid #e5e7eb;border-radius:12px;padding:1.25rem;box-shadow:0 1px 2px rgba(0,0,0,.04)}
    textarea{width:100%;min-height:240px;padding:.75rem;border-radius:8px;border:1px solid #d1d5db;font-family:ui-monospace,Menlo,Consolas,monospace}
    .actions{display:flex;gap:.5rem;align-items:center}
    button{background:#000;color:#fff;border:0;padding:.75rem 1rem;border-radius:8px;cursor:pointer}
    button:hover{opacity:.9}.muted{color:#6b7280;font-size:.9rem}
  </style>
</head>
<body>
  <h1>PGP Encryptor</h1>
  <p class="muted">Paste your <b>ASCII-armored PGP public key</b>. You’ll get a PGP-encrypted PNG.</p>
  <div class="card">
    <form method="POST" action="/encrypt">
      <label for="pubkey"><b>Your PGP public key</b></label>
      <textarea id="pubkey" name="pubkey" placeholder="-----BEGIN PGP PUBLIC KEY BLOCK-----
...
-----END PGP PUBLIC KEY BLOCK-----"></textarea>
      <div class="actions">
        <button type="submit">Encrypt & Download PNG</button>
        <span class="muted">No keys/files are stored.</span>
      </div>
    </form>
  </div>
</body>
</html>`))

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", index)
	mux.HandleFunc("/encrypt", encryptHandler)

	addr := ":8080"
	log.Printf("PGP Encryptor listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, logMiddleware(mux)))
}

func index(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if err := pageTmpl.Execute(w, nil); err != nil {
		log.Println("template error:", err)
	}
}

func encryptHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	pub := strings.TrimSpace(r.FormValue("pubkey"))
	if pub == "" {
		http.Error(w, "public key is required", http.StatusBadRequest)
		return
	}

	// 1) Read & base64-decode PNG into RAM
	pngBytes, err := readPNGFromBase64()
	if err != nil {
		log.Println("base64 decode error:", err)
		http.Error(w, "server misconfiguration", http.StatusInternalServerError)
		return
	}

	// 2) OpenPGP encrypt to submitted public key
	ct, err := encryptToPublicKey(pngBytes, pub)
	if err != nil {
		log.Println("openpgp encrypt error:", err)
		http.Error(w, fmt.Sprintf("encryption failed: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/pgp-encrypted")
	w.Header().Set("Content-Disposition", "attachment; filename=secret.png.pgp")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(ct)
}

// Read & decode /secret.png.b64 (handles newlines)
func readPNGFromBase64() ([]byte, error) {
	path := os.Getenv("SECRET_B64_PATH")
	if path == "" {
		path = defaultB64Path
	}
	b64, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	dec := base64.NewDecoder(base64.StdEncoding, strings.NewReader(string(b64)))
	plain, err := io.ReadAll(dec)
	if err != nil {
		return nil, fmt.Errorf("base64 decode: %w", err)
	}
	return plain, nil
}

// Encrypt to user's public key (supports modern keys via ProtonMail fork)
func encryptToPublicKey(plain []byte, armoredPub string) ([]byte, error) {
	blk, err := armor.Decode(strings.NewReader(armoredPub))
	if err != nil {
		return nil, fmt.Errorf("failed to parse armored key: %w", err)
	}
	if blk.Type != openpgp.PublicKeyType {
		return nil, fmt.Errorf("provided block is %q, expected %q", blk.Type, openpgp.PublicKeyType)
	}
	keys, err := openpgp.ReadKeyRing(blk.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read keyring: %w", err)
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no keys found in keyring")
	}

	var out bytes.Buffer
	arm, err := armor.Encode(&out, "PGP MESSAGE", nil)
	if err != nil {
		return nil, fmt.Errorf("armor encode: %w", err)
	}
	hints := &openpgp.FileHints{IsBinary: true, FileName: "secret.png", ModTime: time.Now()}
	cfg := &packet.Config{}

	w, err := openpgp.Encrypt(arm, keys, nil, hints, cfg)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}
	if _, err := io.Copy(w, bytes.NewReader(plain)); err != nil {
		return nil, fmt.Errorf("write plaintext: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	if err := arm.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Logging
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
