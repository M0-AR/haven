package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
)

type Keyring struct {
	master  []byte
	version int
}

func New(master []byte) *Keyring {
	return &Keyring{master: master, version: 1}
}

type sealed struct {
	V  int    `json:"v"`
	DN string `json:"dn"`
	DK string `json:"dk"`
	N  string `json:"n"`
	CT string `json:"ct"`
}

// Seal encrypts a value with a fresh data key, then wraps that data key with
// the master key. Ciphertext and wrapped key are bound to aad.
func (k *Keyring) Seal(plaintext, aad []byte) (string, error) {
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return "", err
	}
	block, err := aes.NewCipher(dek)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nil, nonce, plaintext, aad)

	wrapBlock, err := aes.NewCipher(k.master)
	if err != nil {
		return "", err
	}
	wrapGCM, err := cipher.NewGCM(wrapBlock)
	if err != nil {
		return "", err
	}
	dn := make([]byte, wrapGCM.NonceSize())
	if _, err := rand.Read(dn); err != nil {
		return "", err
	}
	dk := wrapGCM.Seal(nil, dn, dek, aad)

	s := sealed{
		V:  k.version,
		DN: b64(dn),
		DK: b64(dk),
		N:  b64(nonce),
		CT: b64(ct),
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (k *Keyring) Open(sealedJSON string, aad []byte) ([]byte, error) {
	var s sealed
	if err := json.Unmarshal([]byte(sealedJSON), &s); err != nil {
		return nil, errors.New("invalid sealed value")
	}
	dn, err := unb64(s.DN)
	if err != nil {
		return nil, err
	}
	dk, err := unb64(s.DK)
	if err != nil {
		return nil, err
	}
	nonce, err := unb64(s.N)
	if err != nil {
		return nil, err
	}
	ct, err := unb64(s.CT)
	if err != nil {
		return nil, err
	}

	wrapBlock, err := aes.NewCipher(k.master)
	if err != nil {
		return nil, err
	}
	wrapGCM, err := cipher.NewGCM(wrapBlock)
	if err != nil {
		return nil, err
	}
	dek, err := wrapGCM.Open(nil, dn, dk, aad)
	if err != nil {
		return nil, errors.New("cannot unwrap data key")
	}
	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	pt, err := gcm.Open(nil, nonce, ct, aad)
	if err != nil {
		return nil, errors.New("cannot decrypt value")
	}
	return pt, nil
}

func (k *Keyring) Token(field string) string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("entropy failure")
	}
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	return "tok_" + sanitize(field) + "_" + strings.ToLower(enc)
}

func (k *Keyring) DeterministicToken(tenantID, field, value string) string {
	mac := hmac.New(sha256.New, k.derive("token:"+tenantID))
	mac.Write([]byte(strings.ToLower(field)))
	mac.Write([]byte{0})
	mac.Write([]byte(Normalize(value)))
	sum := mac.Sum(nil)
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:10])
	return "tok_" + sanitize(field) + "_d_" + strings.ToLower(enc)
}

func (k *Keyring) BlindIndex(tenantID, value string) string {
	mac := hmac.New(sha256.New, k.derive("blind:"+tenantID))
	mac.Write([]byte(Normalize(value)))
	return hex.EncodeToString(mac.Sum(nil))
}

func (k *Keyring) HashAPIKey(key string) string {
	mac := hmac.New(sha256.New, k.derive("apikey"))
	mac.Write([]byte(key))
	return hex.EncodeToString(mac.Sum(nil))
}

func (k *Keyring) Sign(data []byte) string {
	mac := hmac.New(sha256.New, k.derive("checkpoint"))
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}

func (k *Keyring) derive(label string) []byte {
	mac := hmac.New(sha256.New, k.master)
	mac.Write([]byte(label))
	return mac.Sum(nil)
}

func Mask(value, mode string) string {
	r := []rune(value)
	switch strings.ToLower(mode) {
	case "none", "":
		return value
	case "last4":
		if len(r) <= 4 {
			return strings.Repeat("*", len(r))
		}
		return strings.Repeat("*", len(r)-4) + string(r[len(r)-4:])
	case "first2last2":
		if len(r) <= 4 {
			return strings.Repeat("*", len(r))
		}
		return string(r[:2]) + strings.Repeat("*", len(r)-4) + string(r[len(r)-2:])
	case "email":
		parts := strings.SplitN(value, "@", 2)
		if len(parts) == 2 && len([]rune(parts[0])) > 0 {
			return string([]rune(parts[0])[0]) + "***@" + parts[1]
		}
		return strings.Repeat("*", len(r))
	default:
		return strings.Repeat("*", len(r))
	}
}

func MaskForField(field, value string) string {
	switch strings.ToLower(field) {
	case "email":
		return Mask(value, "email")
	case "credit_card", "card", "iban", "phone", "emirates_id", "saudi_id", "qatar_id", "egypt_id", "national_id", "aadhaar", "cpf", "us_ssn", "uk_nino":
		return Mask(value, "last4")
	default:
		return Mask(value, "last4")
	}
}

func Normalize(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(s)), " "))
}

func NormalizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '\u0660' && r <= '\u0669':
			b.WriteRune('0' + (r - '\u0660'))
		case r >= '\u06F0' && r <= '\u06F9':
			b.WriteRune('0' + (r - '\u06F0'))
		case unicode.IsLetter(r):
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	return b.String()
}

func sanitize(field string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(field) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		out = "value"
	}
	if len(out) > 16 {
		out = out[:16]
	}
	return out
}

func b64(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }

func unb64(s string) ([]byte, error) { return base64.RawStdEncoding.DecodeString(s) }
