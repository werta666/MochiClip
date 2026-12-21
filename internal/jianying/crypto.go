package jianying

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"unicode"
)

var (
	utf8BOM = []byte{0xEF, 0xBB, 0xBF}

	// ErrUnknownCipher indicates an encrypted Jianying draft whose version/key scheme is unsupported.
	ErrUnknownCipher = errors.New("unknown Jianying draft encryption scheme")
)

const (
	aes256KeyLen = 32
	gcmNonceLen  = 12
	gcmTagLen    = 16
)

// trimBOMAndSpace strips an optional UTF-8 BOM and leading ASCII whitespace.
func trimBOMAndSpace(data []byte) []byte {
	data = bytes.TrimPrefix(data, utf8BOM)
	return bytes.TrimLeftFunc(data, unicode.IsSpace)
}

// DetectEncryption reports whether raw draft bytes are encrypted and names the detected format.
func DetectEncryption(raw []byte) (bool, string) {
	trimmed := trimBOMAndSpace(raw)
	if len(trimmed) == 0 {
		return false, "empty"
	}
	if (trimmed[0] == '{' || trimmed[0] == '[') && json.Valid(trimmed) {
		return false, "plaintext_json"
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		return false, "invalid_json"
	}
	if _, err := decodeBase64Flexible(trimmed); err == nil {
		return true, "base64_encrypted"
	}
	return true, "binary_encrypted"
}

// IsEncrypted reports whether raw draft bytes appear to be encrypted rather than plaintext JSON.
func IsEncrypted(raw []byte) bool {
	enc, _ := DetectEncryption(raw)
	return enc
}

// EncryptAES256GCM encrypts plaintext with AES-256-GCM.
// When prependNonce is true, the returned slice is nonce||ciphertext||tag.
func EncryptAES256GCM(plaintext, key, nonce []byte) ([]byte, error) {
	if len(key) != aes256KeyLen {
		return nil, fmt.Errorf("aes-256-gcm key must be %d bytes, got %d", aes256KeyLen, len(key))
	}
	if len(nonce) != gcmNonceLen {
		return nil, fmt.Errorf("aes-256-gcm nonce must be %d bytes, got %d", gcmNonceLen, len(nonce))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Seal(nil, nonce, plaintext, nil), nil
}

// DecryptAES256GCM decrypts an AES-256-GCM ciphertext.
// If nonce is nil, the first 12 bytes of ciphertext are treated as the nonce.
func DecryptAES256GCM(ciphertext, key, nonce []byte) ([]byte, error) {
	if len(key) != aes256KeyLen {
		return nil, fmt.Errorf("aes-256-gcm key must be %d bytes, got %d", aes256KeyLen, len(key))
	}
	if len(nonce) == 0 {
		if len(ciphertext) < gcmNonceLen+gcmTagLen {
			return nil, fmt.Errorf("ciphertext too short (%d bytes) to contain 12-byte nonce and tag", len(ciphertext))
		}
		nonce = ciphertext[:gcmNonceLen]
		ciphertext = ciphertext[gcmNonceLen:]
	}
	if len(nonce) != gcmNonceLen {
		return nil, fmt.Errorf("aes-256-gcm nonce must be %d bytes, got %d", gcmNonceLen, len(nonce))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// DecryptDraftBytes auto-detects plaintext JSON vs encrypted Jianying 6.x draft payloads.
// Plaintext JSON is returned untouched (aside from stripping a UTF-8 BOM).
// Encrypted payloads are tried against base64 wrapping and standard Jianying 6.x
// interleaved key/IV layouts. Unknown cipher/version salts return ErrUnknownCipher
// with explicit diagnostics so callers never corrupt an unreadable file.
func DecryptDraftBytes(raw []byte) ([]byte, bool, error) {
	trimmed := trimBOMAndSpace(raw)
	if len(trimmed) == 0 {
		return nil, false, errors.New("draft file is empty")
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		if !json.Valid(trimmed) {
			return nil, false, errors.New("draft starts with JSON delimiter but is not valid JSON")
		}
		return trimmed, false, nil
	}

	candidates := [][]byte{bytes.TrimSpace(raw)}
	if decoded, err := decodeBase64Flexible(bytes.TrimSpace(raw)); err == nil && len(decoded) > 0 {
		candidates = append([][]byte{decoded}, candidates...)
	}

	for _, buf := range candidates {
		if plain, ok := tryJianying6xDecrypt(buf); ok {
			return plain, true, nil
		}
	}

	// Build concise, safe diagnostics without leaking full file content.
	_, format := DetectEncryption(raw)
	previewLen := min(len(trimmed), 8)
	return nil, true, fmt.Errorf(
		"%w: format=%s size=%d header_hex=%x (refusing to overwrite; open and re-save in Jianying Pro or use a plaintext draft)",
		ErrUnknownCipher, format, len(raw), trimmed[:previewLen],
	)
}

func decodeBase64Flexible(data []byte) ([]byte, error) {
	clean := bytes.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, data)
	if len(clean) < 16 {
		return nil, errors.New("too short for base64")
	}
	for _, b := range clean {
		ok := (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') ||
			b == '+' || b == '/' || b == '=' || b == '-' || b == '_'
		if !ok {
			return nil, errors.New("non-base64 byte")
		}
	}
	if out, err := base64.StdEncoding.DecodeString(string(clean)); err == nil {
		return out, nil
	}
	if out, err := base64.RawStdEncoding.DecodeString(string(clean)); err == nil {
		return out, nil
	}
	return base64.URLEncoding.DecodeString(string(clean))
}

// tryJianying6xDecrypt attempts standard interleaved AES-256-GCM key/IV layouts
// used by Jianying 6.x wrappers:
//  1. Interleaved layout A: [key(32)][nonce(12)][ciphertext+tag]
//  2. Interleaved layout B: [nonce(12)][key(32)][ciphertext+tag]
//  3. Interleaved layout C (4-byte header): [hdr(4)][key(32)][nonce(12)][ciphertext+tag]
//  4. Interleaved layout D (byte-interleaved key/nonce + body): first 24 bytes alternate
//     key[0..11] and nonce[0..11], next 20 bytes key[12..31], rest ciphertext+tag.
func tryJianying6xDecrypt(buf []byte) ([]byte, bool) {
	minBody := aes256KeyLen + gcmNonceLen + gcmTagLen
	if len(buf) < minBody {
		return nil, false
	}

	type candidate struct {
		key   []byte
		nonce []byte
		body  []byte
	}
	cands := []candidate{
		{key: buf[:32], nonce: buf[32:44], body: buf[44:]},
		{nonce: buf[:12], key: buf[12:44], body: buf[44:]},
	}
	if len(buf) >= 4+minBody {
		cands = append(cands, candidate{key: buf[4:36], nonce: buf[36:48], body: buf[48:]})
	}
	// Layout D: interleaved 12 pairs of (key[i], nonce[i]) followed by remaining 20 key bytes.
	interleavedKey := make([]byte, aes256KeyLen)
	interleavedNonce := make([]byte, gcmNonceLen)
	for i := 0; i < gcmNonceLen; i++ {
		interleavedKey[i] = buf[i*2]
		interleavedNonce[i] = buf[i*2+1]
	}
	copy(interleavedKey[gcmNonceLen:], buf[24:44])
	cands = append(cands, candidate{key: interleavedKey, nonce: interleavedNonce, body: buf[44:]})

	for _, c := range cands {
		plain, err := DecryptAES256GCM(c.body, c.key, c.nonce)
		if err != nil {
			continue
		}
		trimmed := trimBOMAndSpace(plain)
		if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') && json.Valid(trimmed) {
			return trimmed, true
		}
	}
	return nil, false
}

// BackupFile writes a copy of path to "<path>.mochi.bak" and returns the backup path.
func BackupFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	bakPath := path + ".mochi.bak"
	if err := os.WriteFile(bakPath, data, info.Mode().Perm()); err != nil {
		return "", err
	}
	return bakPath, nil
}
