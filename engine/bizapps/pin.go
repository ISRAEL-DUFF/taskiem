package bizapps

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// The company's own PIN (docs/contracts/app-v1.md, "Your PIN"; spec §9.4).
// A person's PIN with a company is made, kept and checked by that company.
// Taskiem draws the screen; the phone locks what is typed with the
// company's public key, for one request alone, and Taskiem's servers pass
// on what they cannot open: a JWE (RFC 7516), ECDH-ES with A256GCM, whose
// apv is the request's number.

// Pin is what an app says of its own PIN, in its document.
type Pin struct {
	// Why the company has one, as Taskiem's people and those who add the
	// app read it.
	Why string `json:"why"`
	// Digits: 4 to 8.
	Digits int `json:"digits"`
	// Key opens it at the company: only its public half is here.
	Key PinKey `json:"key"`
	// Forgot is where a person goes who has forgotten it: one of the app's
	// commands, or a page of the company's own.
	Forgot *Forgot `json:"forgot,omitempty"`
}

// Forgot is one of the two.
type Forgot struct {
	Command string `json:"command,omitempty"`
	Link    string `json:"link,omitempty"`
}

// PinKey is a P-256 public key, as a JWK.
type PinKey struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

const (
	pinAlg = "ECDH-ES"
	pinEnc = "A256GCM"
	maxPIN = 2048
)

var b64 = base64.RawURLEncoding

// Public is the key itself.
func (k PinKey) Public() (*ecdh.PublicKey, error) {
	bad := errors.New("not a P-256 public key")
	if k.Kty != "EC" || k.Crv != "P-256" {
		return nil, bad
	}
	x, errX := b64.DecodeString(k.X)
	y, errY := b64.DecodeString(k.Y)
	if errX != nil || errY != nil || len(x) != 32 || len(y) != 32 {
		return nil, bad
	}
	p, err := ecdh.P256().NewPublicKey(append(append([]byte{4}, x...), y...))
	if err != nil {
		return nil, bad
	}
	return p, nil
}

// PinKeyOf is a public key as a document holds it.
func PinKeyOf(p *ecdh.PublicKey) PinKey {
	b := p.Bytes()
	return PinKey{Kty: "EC", Crv: "P-256", X: b64.EncodeToString(b[1:33]), Y: b64.EncodeToString(b[33:])}
}

// ID is the key's thumbprint (RFC 7638), which a locked PIN names, so a
// company changing its key knows which one opens it.
func (k PinKey) ID() string {
	sum := sha256.Sum256(fmt.Appendf(nil, `{"crv":%q,"kty":%q,"x":%q,"y":%q}`, k.Crv, k.Kty, k.X, k.Y))
	return b64.EncodeToString(sum[:])
}

type pinHeader struct {
	Alg string `json:"alg"`
	Enc string `json:"enc"`
	Kid string `json:"kid"`
	Apv string `json:"apv"`
	Epk PinKey `json:"epk"`
}

// ErrPIN is a locked PIN that is not one, or not for this request.
var ErrPIN = errors.New("bizapps: not a PIN locked for this request")

var fiveParts = regexp.MustCompile(`^[A-Za-z0-9_-]+\.\.[A-Za-z0-9_-]{16}\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]{22}$`)

func readPIN(jwe string) (pinHeader, []string, error) {
	var h pinHeader
	if len(jwe) > maxPIN || !fiveParts.MatchString(jwe) {
		return h, nil, ErrPIN
	}
	parts := strings.Split(jwe, ".")
	raw, err := b64.DecodeString(parts[0])
	if err != nil || json.Unmarshal(raw, &h) != nil || h.Alg != pinAlg || h.Enc != pinEnc {
		return h, nil, ErrPIN
	}
	return h, parts, nil
}

// PinFor is the number of the request a locked PIN says it is for; false
// when it is not a locked PIN.
func PinFor(jwe string) (string, bool) {
	h, _, err := readPIN(jwe)
	if err != nil {
		return "", false
	}
	raw, err := b64.DecodeString(h.Apv)
	return string(raw), err == nil
}

// CheckPIN reports whether jwe is locked with key for request, as far as
// one who cannot open it can tell: nothing in the clear is passed on, and
// one made for another request, or another company, goes nowhere.
func CheckPIN(jwe string, key PinKey, request string) error {
	h, _, err := readPIN(jwe)
	if err != nil {
		return err
	}
	if _, err := h.Epk.Public(); err != nil || h.Kid != key.ID() || h.Apv != b64.EncodeToString([]byte(request)) {
		return ErrPIN
	}
	return nil
}

// LockPIN is what a phone does with a PIN: here for the tests, a try by the
// company, and to compare the phone's and the web's own against.
func LockPIN(pin string, key PinKey, request string) (string, error) {
	pub, err := key.Public()
	if err != nil {
		return "", err
	}
	own, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	z, err := own.ECDH(pub)
	if err != nil {
		return "", err
	}
	head, _ := json.Marshal(pinHeader{Alg: pinAlg, Enc: pinEnc, Kid: key.ID(), Apv: b64.EncodeToString([]byte(request)), Epk: PinKeyOf(own.PublicKey())})
	aad := b64.EncodeToString(head)
	g, err := pinCipher(z, request)
	if err != nil {
		return "", err
	}
	iv := make([]byte, 12)
	_, _ = rand.Read(iv)
	plain, _ := json.Marshal(map[string]string{"pin": pin, "request": request})
	out := g.Seal(nil, iv, plain, []byte(aad))
	n := len(out) - 16
	return strings.Join([]string{aad, "", b64.EncodeToString(iv), b64.EncodeToString(out[:n]), b64.EncodeToString(out[n:])}, "."), nil
}

// OpenPIN is what a company does with one: its private key, and the number
// of the request it came with. Here for the sample service and the tests.
func OpenPIN(jwe string, own *ecdh.PrivateKey, request string) (string, error) {
	h, parts, err := readPIN(jwe)
	if err != nil {
		return "", err
	}
	epk, err := h.Epk.Public()
	if err != nil {
		return "", ErrPIN
	}
	z, err := own.ECDH(epk)
	if err != nil {
		return "", ErrPIN
	}
	g, err := pinCipher(z, request)
	if err != nil {
		return "", err
	}
	iv, _ := b64.DecodeString(parts[2])
	body, errBody := b64.DecodeString(parts[3])
	tag, errTag := b64.DecodeString(parts[4])
	if errBody != nil || errTag != nil || len(iv) != 12 {
		return "", ErrPIN
	}
	plain, err := g.Open(nil, iv, append(body, tag...), []byte(parts[0]))
	if err != nil {
		return "", ErrPIN
	}
	var in struct{ PIN, Request string }
	if json.Unmarshal(plain, &in) != nil || in.Request != request {
		return "", ErrPIN
	}
	return in.PIN, nil
}

// pinCipher derives the key of one locked PIN (RFC 7518 §4.6.2) from what
// the two keys share and the request's number.
func pinCipher(z []byte, request string) (cipher.AEAD, error) {
	h := sha256.New()
	word := func(b []byte) {
		h.Write(binary.BigEndian.AppendUint32(nil, uint32(len(b)))) //nolint:gosec // a request's number, never long
		h.Write(b)
	}
	h.Write([]byte{0, 0, 0, 1})
	h.Write(z)
	word([]byte(pinEnc))
	word(nil)
	word([]byte(request))
	h.Write(binary.BigEndian.AppendUint32(nil, 256))
	block, err := aes.NewCipher(h.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
