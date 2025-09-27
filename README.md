# PGP Encryptor (Base64 Asset)

This service accepts an ASCII-armored **PGP public key** and returns a **PGP-encrypted** copy of a secret PNG.

## How It Works
- The secret PNG is stored as `secret.png.b64` (a base64-encoded text file).
- At runtime, the app decodes the base64 back to PNG bytes **in RAM**.
- The PNG is then encrypted with the student’s public key and returned as a download.

> **Note (local runs):** The app looks for the asset at `SECRET_B64_PATH` (recommended).  
> If unset, it defaults to `/secret.png.b64` (which only makes sense in the container).

---

## Prerequisites
- Go 1.25.1+
- (Optional) Docker + Docker Compose
- A `secret.png.b64` file (see below to create it)

Create the base64 file from your PNG (Included):
```bash
base64 secret.png > secret.png.b64
```

---

## Makefile Commands

### Tidy & Format
```bash
make tidy   # go mod tidy
make fmt    # gofmt -s -w .
```

### Run Locally
```bash
# Ensure the app can find your base64 asset:
SECRET_B64_PATH=./secret.png.b64 make run
# then open http://localhost:8080
```

### Build a Local Binary
```bash
make build
# Run it with the asset path:
SECRET_B64_PATH=./secret.png.b64 ./pgp-encryptor
```

### Docker (Build & Run)
```bash
make docker
docker run --rm -p 8080:8080 pgp-encryptor:latest
# The Dockerfile copies secret.png.b64 to /secret.png.b64 during build.
```

### Docker Compose
```bash
make up    # builds and starts the service
make down  # stops and removes
```

---

## Student Assignment

### Objectives
- Learn how asymmetric encryption works: the server encrypts to **your public key**; only **your private key** can decrypt.
- Practice generating and exporting PGP keys.
- Build a decryptor application that uses your private key.

### Steps

1. **Generate a keypair**
   ```bash
   gpg --full-generate-key
   gpg --armor --export you@example.com > public.asc
   ```

2. **Use the app**
   - Open the web UI and paste your **public key** (the contents of `public.asc`).
   - Download `secret.png.pgp`.

3. **Decrypt the file (CLI)**
   ```bash
   gpg --output secret.png --decrypt secret.png.pgp
   ```

4. **Write a decryptor application**
   - Input: your private key (and passphrase if set), and the downloaded `secret.png.pgp`.
   - Output: the decrypted `secret.png`.
   - Include the decrypted image and your code as evidence of completion.

---

## Troubleshooting

- **`read /secret.png.b64: no such file or directory` (local run)**  
  Set the environment variable so the app finds the asset:
  ```bash
  SECRET_B64_PATH=./secret.png.b64 make run
  ```

- **Key not recognized / unsupported key type**  
  Ensure you’re pasting a valid ASCII-armored **PGP public key** (starts with `-----BEGIN PGP PUBLIC KEY BLOCK-----`).

---
