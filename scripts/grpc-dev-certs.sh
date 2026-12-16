#!/bin/bash
# Makes a private CA and the certificates for mutual TLS on the wallet's gRPC
# port, for local runs only (real environments get theirs from the secret
# store). Writes to certs/grpc/ (git-ignored); an existing CA is kept.
#
#   scripts/grpc-dev-certs.sh [extra server names...]   e.g. wallet.internal
#
# Wallet:   GRPC_TLS_CERT=certs/grpc/server.pem GRPC_TLS_KEY=certs/grpc/server-key.pem GRPC_TLS_CLIENT_CA=certs/grpc/ca.pem
# Callers:  WALLET_GRPC_CA=.../ca.pem WALLET_GRPC_CERT=.../<caller>.pem WALLET_GRPC_KEY=.../<caller>-key.pem
set -euo pipefail
cd "$(dirname "$0")/.."
D=certs/grpc
mkdir -p "$D"
umask 077

if [ ! -f "$D/ca.pem" ]; then
  openssl ecparam -name prime256v1 -genkey -noout -out "$D/ca-key.pem"
  openssl req -x509 -new -key "$D/ca-key.pem" -sha256 -days 825 -subj "/CN=wallet-grpc-dev-ca" -out "$D/ca.pem"
fi

# sign NAME EXTENSIONS: a key and a certificate signed by the CA
sign() {
  local name=$1 ext=$2
  openssl ecparam -name prime256v1 -genkey -noout -out "$D/$name-key.pem"
  openssl req -new -key "$D/$name-key.pem" -subj "/CN=$name" -out "$D/$name.csr"
  printf '%s\n' "$ext" > "$D/$name.ext"
  openssl x509 -req -in "$D/$name.csr" -CA "$D/ca.pem" -CAkey "$D/ca-key.pem" -CAcreateserial \
    -days 397 -sha256 -extfile "$D/$name.ext" -out "$D/$name.pem" 2>/dev/null
  rm -f "$D/$name.csr" "$D/$name.ext"
}

SAN="DNS:localhost,IP:127.0.0.1"
for n in "$@"; do SAN="$SAN,DNS:$n"; done
sign server "basicConstraints=CA:FALSE
keyUsage=digitalSignature
extendedKeyUsage=serverAuth
subjectAltName=$SAN"
for caller in middleware-gateway middleware-nestjs; do
  sign "$caller" "basicConstraints=CA:FALSE
keyUsage=digitalSignature
extendedKeyUsage=clientAuth"
done

echo "Written to $(pwd)/$D: ca.pem, server.pem (names: $SAN), middleware-gateway.pem, middleware-nestjs.pem, with their -key.pem files."
