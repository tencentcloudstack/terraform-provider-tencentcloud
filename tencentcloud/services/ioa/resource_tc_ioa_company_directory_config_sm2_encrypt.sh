#!/usr/bin/env bash
#
# sm2_encrypt.sh -- SM2 (Chinese national cryptographic standard) public-key encryption.
#
# DESCRIPTION
#   Reads a JSON object on stdin, encrypts the plaintext with the given SM2 public
#   key using OpenSSL's pkeyutl, and prints a JSON object on stdout:
#
#       input  (stdin): {"public_key": "<hex>", "plaintext": "<string>",
#                        "add_04": "false", "output_format": "asn1"}
#       output (stdout): {"ciphertext_hex": "<lowercase hex>"}
#
# Designed for the Terraform `external` data source (see main.tf), but can also be
# invoked manually:
#
#       echo '{"public_key":"04...","plaintext":"secret"}' | bash sm2_encrypt.sh
#
# PARAMETERS (all fields except plaintext/public_key are optional)
#   public_key    SM2 public key as hex. Whitespace, colons and a leading "0x" are
#                 stripped. Accepted forms:
#                   - 130 hex chars starting with "04" (uncompressed point: 04||X||Y)
#                   - 128 hex chars (bare X||Y, the "04" prefix is added automatically)
#   plaintext     The string to encrypt (UTF-8). Must not be empty.
#   add_04         "true" to prepend the "04" prefix to the ciphertext hex
#                 (c1c3c2 format only). Default: "false".
#   output_format Ciphertext encoding, one of:
#                   - "asn1" (default): DER-encoded SM2CipherText
#                     (SEQUENCE {x, y, hash, data}) as lowercase hex, straight from
#                     OpenSSL. Verified interoperable with @tencent/tencentsm >= 3.x
#                     (its encrypt/decrypt use this very format), Go tjfoc/gmsm
#                     DecryptAsn1, and Go emmansun/gmsm. When consuming in Go,
#                     hex.DecodeString the value first; passing the hex string itself
#                     causes "asn1: structure error".
#                   - "c1c3c2": raw C1(X+Y) + C3(hash) + C2(data) hex, no DER structure,
#                     for legacy decoders expecting the flat 128+64+N hex layout
#                     (note: tjfoc/gmsm raw Decrypt needs the 04 prefix in this mode,
#                     i.e. set add_04=true).
#
# COMPATIBILITY MATRIX (verified by cross-decryption tests on this machine)
#   consumer                                  | output_format to use
#   ------------------------------------------+----------------------
#   @tencent/tencentsm >= 3.x encrypt/decrypt | asn1
#   Go tjfoc/gmsm DecryptAsn1                 | asn1
#   Go emmansun/gmsm                          | asn1
#   tjfoc/gmsm raw Decrypt(..., C1C3C2)       | c1c3c2 + add_04=true
#   OpenSSL pkeyutl -decrypt                  | asn1
#
# ENVIRONMENT
#   Dependencies: jq, xxd, and an SM2-capable OpenSSL.
#   OpenSSL discovery order: $OPENSSL_BIN > /usr/local/openssl3/bin/openssl > PATH.
#   NOTE: SM2 requires OpenSSL 1.1.1+ or 3.x; OpenSSL 1.0.x and FIPS-trimmed builds
#   do not support it (a FIPS 1.1.1k build lists no SM2 curve and is rejected too).
#   Build one without touching the system copy:
#       ./config --prefix=/usr/local/openssl3 no-shared && make && make install_sw
#
# HOW IT WORKS
#   1. Finds an OpenSSL binary that actually supports the SM2 curve.
#   2. Wraps the raw public key point in a standard SPKI PEM public key by prepending
#      the fixed DER header 3059...034200 (SEQUENCE {ecPublicKey 1.2.840.10045.2.1,
#      SM2 curve 1.2.156.10197.1.301, BIT STRING}) -- OpenSSL cannot load bare points.
#   3. Encrypts with: openssl pkeyutl -encrypt -pubin -inkey <pem>
#   4. Re-encodes OpenSSL's DER output into the requested format (see output_format).
#
# OUTPUT SIZE
#   c1c3c2 (no 04 prefix): (64 + 64 + 32 + N) bytes -> 128 + 64 + 2N hex chars.
#   asn1 (DER):            65 + N + ~40..46 bytes of DER headers -> ~2*(N+107) hex chars,
#                          varies slightly with INTEGER leading-zero handling.
#
# EXIT CODES
#   0 success; 1 on any error (dependency missing, bad key, bad parameters, or
#   OpenSSL failure). Error diagnostics go to stderr, so stdout stays valid JSON.
#
set -eo pipefail

# Dependencies: jq, xxd
for cmd in jq xxd; do
  command -v "$cmd" >/dev/null 2>&1 || {
    echo "Error: required command '$cmd' is not installed." >&2
    exit 1
  }
done

# Locate an SM2-capable OpenSSL (priority: $OPENSSL_BIN > /usr/local/openssl3 > PATH).
# OpenSSL < 1.1.1 and FIPS-trimmed builds do not support SM2.
OPENSSL=""
for cand in "$OPENSSL_BIN" /usr/local/openssl3/bin/openssl "$(command -v openssl 2>/dev/null)"; do
  if [ -n "$cand" ] && "$cand" ecparam -list_curves 2>/dev/null | grep -qw SM2; then
    OPENSSL="$cand"
    break
  fi
done

if [ -z "$OPENSSL" ]; then
  echo "Error: no SM2-capable OpenSSL found (requires OpenSSL 1.1.1+/3.x, non-FIPS build)." >&2
  echo "Hint: install OpenSSL 3 to /usr/local/openssl3, or set OPENSSL_BIN to a valid binary." >&2
  exit 1
fi

# Parse the JSON query from the Terraform external provider.
# add_04: prepend the 04 prefix to the ciphertext (@tencent/tencentsm omits it by default).
# output_format: c1c3c2 (raw hex, tencentsm-compatible) or asn1 (DER SM2CipherText hex,
# for ASN.1-based decryptors such as Go gmsm).
INPUT=$(cat)
RAW_PUBKEY=$(echo "$INPUT" | jq -r '.public_key // empty')
PLAINTEXT=$(echo "$INPUT" | jq -r '.plaintext // empty')
ADD_04=$(echo "$INPUT" | jq -r '.add_04 // "false"')
OUTPUT_FORMAT=$(echo "$INPUT" | jq -r '.output_format // "asn1"')

if [ "$OUTPUT_FORMAT" != "c1c3c2" ] && [ "$OUTPUT_FORMAT" != "asn1" ]; then
  echo "Error: invalid output_format '${OUTPUT_FORMAT}'; expected 'c1c3c2' or 'asn1'." >&2
  exit 1
fi

if [ -z "$RAW_PUBKEY" ]; then
  echo "Error: public_key must not be empty." >&2
  exit 1
fi
if [ -z "$PLAINTEXT" ]; then
  echo "Error: plaintext must not be empty." >&2
  exit 1
fi

# Normalize the public key: strip whitespace/colons/0x; accept 128 hex chars,
# or 130 hex chars starting with 04 (uncompressed point).
CLEAN_HEX=$(echo "$RAW_PUBKEY" | tr -d '[:space:]:' | sed 's/^0[xX]//')
LEN=${#CLEAN_HEX}

if [ "$LEN" -eq 128 ]; then
  PUB_POINT="04${CLEAN_HEX}"
elif [ "$LEN" -eq 130 ] && [ "${CLEAN_HEX:0:2}" = "04" ]; then
  PUB_POINT="$CLEAN_HEX"
else
  echo "Error: invalid public key length (${LEN} hex chars after cleanup); expected 128 chars, or 130 chars starting with 04." >&2
  exit 1
fi

# Wrap the raw point in a standard SM2 PEM public key
# (DER header: ecPublicKey + SM2 curve OID 1.2.156.10197.1.301).
PEM_FILE=$(mktemp)
trap 'rm -f "$PEM_FILE"' EXIT
{
  echo "-----BEGIN PUBLIC KEY-----"
  echo "3059301306072a8648ce3d020106082a811ccf5501822d034200${PUB_POINT}" | xxd -r -p | base64 | tr -d '\n' | fold -w 64
  echo ""
  echo "-----END PUBLIC KEY-----"
} > "$PEM_FILE"

# Encrypt; pipefail surfaces pkeyutl failures (e.g. invalid curve point) here.
CIPHER_DER=$(printf "%s" "$PLAINTEXT" | "$OPENSSL" pkeyutl -encrypt -pubin -inkey "$PEM_FILE" | xxd -p -c 10000 | tr -d '\n') || {
  echo "Error: SM2 encryption failed (is the public key a valid SM2 curve point?)." >&2
  exit 1
}

if [ "$OUTPUT_FORMAT" = "asn1" ]; then
  # DER-encoded SM2CipherText as lowercase hex, straight from OpenSSL.
  CIPHER_HEX=$(echo "$CIPHER_DER" | tr 'A-F' 'a-f')
else
  # Parse the DER output and rebuild it as C1C3C2 hex (tencentsm-compatible).
  ASN1_OUT=$(echo "$CIPHER_DER" | xxd -r -p | "$OPENSSL" asn1parse -inform DER)

  X_HEX=$(echo "$ASN1_OUT" | awk -F':' '/INTEGER/ {print $4}' | sed -n '1p' | awk '{printf "%064s\n", $0}' | tr ' ' '0')
  Y_HEX=$(echo "$ASN1_OUT" | awk -F':' '/INTEGER/ {print $4}' | sed -n '2p' | awk '{printf "%064s\n", $0}' | tr ' ' '0')
  C3_HEX=$(echo "$ASN1_OUT" | awk -F'\\[HEX DUMP\\]:' '/OCTET STRING/ {print $2}' | sed -n '1p')
  C2_HEX=$(echo "$ASN1_OUT" | awk -F'\\[HEX DUMP\\]:' '/OCTET STRING/ {print $2}' | sed -n '2p')

  # Concatenate as C1(X+Y) + C3 + C2, lowercase (consistent with @tencent/tencentsm).
  CIPHER_HEX=$(echo "${X_HEX}${Y_HEX}${C3_HEX}${C2_HEX}" | tr 'A-F' 'a-f')

  if [ "$ADD_04" = "true" ]; then
    CIPHER_HEX="04${CIPHER_HEX}"
  fi
fi

jq -n --arg cipher "$CIPHER_HEX" '{"ciphertext_hex": $cipher}'
