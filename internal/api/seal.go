package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Scellement des données lues par le serveur (cartes CPS et Vitale, ADRi).
//
// L'API étant sans état, le client renvoie ces données pour l'évaluation et la
// facturation. Le sceau garantit qu'elles viennent bien d'une lecture faite par
// ce serveur et qu'elles n'ont pas été modifiées entre-temps : seules les données
// contenues dans le jeton sont utilisées, jamais une copie fournie par le client.
//
//	jeton = base64url(charge JSON) "." base64url(HMAC-SHA256(clé, charge))
//
// La clé est tirée au hasard au démarrage : un redémarrage invalide les jetons.

var errSeal = errors.New("jeton invalide ou expiré : relire la carte")

// Nature des données scellées : un jeton d'un type ne vaut pas pour un autre
type sealKind string

const (
	sealPractitioner sealKind = "ps"
	sealBeneficiary  sealKind = "benef"
)

// Durée de validité d'un jeton
const sealTTL = 12 * time.Hour

type sealPayload struct {
	Kind sealKind        `json:"k"`
	Exp  int64           `json:"e"` // expiration, secondes Unix
	Data json.RawMessage `json:"d"`
}

type sealer struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

func newSealer() *sealer {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err) // pas d'aléa système : impossible de sécuriser l'API
	}
	return &sealer{key: key, ttl: sealTTL, now: time.Now}
}

// Scelle v sous la nature kind
func (s *sealer) seal(kind sealKind, v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(sealPayload{Kind: kind, Exp: s.now().Add(s.ttl).Unix(), Data: data})
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(payload) + "." + enc.EncodeToString(s.mac(payload)), nil
}

// Vérifie le jeton et en extrait les données dans v
func (s *sealer) open(kind sealKind, token string, v any) error {
	enc := base64.RawURLEncoding
	p64, m64, ok := strings.Cut(token, ".")
	if !ok {
		return errSeal
	}
	payload, err1 := enc.DecodeString(p64)
	mac, err2 := enc.DecodeString(m64)
	if err1 != nil || err2 != nil || !hmac.Equal(mac, s.mac(payload)) {
		return errSeal
	}
	var p sealPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return errSeal
	}
	if p.Kind != kind || s.now().Unix() > p.Exp {
		return errSeal
	}
	if err := json.Unmarshal(p.Data, v); err != nil {
		return errSeal
	}
	return nil
}

func (s *sealer) mac(payload []byte) []byte {
	h := hmac.New(sha256.New, s.key)
	h.Write(payload)
	return h.Sum(nil)
}
