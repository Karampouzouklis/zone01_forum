#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CERT_DIR="$ROOT_DIR/certs"
CERT_FILE="$CERT_DIR/cert.pem"
KEY_FILE="$CERT_DIR/key.pem"

mkdir -p "$CERT_DIR"

if command -v mkcert >/dev/null 2>&1; then
  echo "Generating localhost certificate with mkcert..."
  mkcert -cert-file "$CERT_FILE" -key-file "$KEY_FILE" localhost 127.0.0.1 ::1
  cat <<'EOF'

Created certs/cert.pem and certs/key.pem with mkcert.
If your browser still shows a warning, run `mkcert -install` once to trust the local CA.
EOF
  exit 0
fi

tmp_config="$(mktemp)"
trap 'rm -f "$tmp_config"' EXIT

cat >"$tmp_config" <<'EOF'
[req]
default_bits = 4096
prompt = no
default_md = sha256
distinguished_name = dn
x509_extensions = v3_req

[dn]
CN = localhost

[v3_req]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = localhost
IP.1 = 127.0.0.1
IP.2 = ::1
EOF

echo "Generating self-signed localhost certificate with OpenSSL..."
openssl req -x509 -nodes -newkey rsa:4096 \
  -keyout "$KEY_FILE" \
  -out "$CERT_FILE" \
  -days 365 \
  -config "$tmp_config" \
  -extensions v3_req

cat <<'EOF'

Created certs/cert.pem and certs/key.pem with OpenSSL.
This certificate includes localhost SANs, but browsers will still warn until you trust it or use mkcert.
EOF
