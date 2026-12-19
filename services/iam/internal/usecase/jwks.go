package usecase

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"math/big"
)

const jwkUseSignature = "sig"

type JWK struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
	Crv string `json:"crv,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
}

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type JWKSService interface {
	GetJWKS(ctx context.Context) (JWKS, error)
}

type jwksService struct {
	keyStore domain.KeyStore
}

func NewJWKSService(keyStore domain.KeyStore) JWKSService {
	return &jwksService{keyStore: keyStore}
}

func (s *jwksService) GetJWKS(_ context.Context) (JWKS, error) {
	keys, keysErr := s.keyStore.GetVerificationKeys()
	if keysErr != nil {
		return JWKS{}, fmt.Errorf("get verification keys: %w", keysErr)
	}
	jwks := JWKS{Keys: make([]JWK, 0, len(keys))}
	for _, key := range keys {
		jwk, jwkErr := toJWK(key)
		if jwkErr != nil {
			return JWKS{}, fmt.Errorf("encode key %s: %w", key.ID, jwkErr)
		}
		jwks.Keys = append(jwks.Keys, jwk)
	}
	return jwks, nil
}

func toJWK(key domain.Key) (JWK, error) {
	switch pub := key.PublicKey.(type) {
	case *rsa.PublicKey:
		return JWK{
			Kty: "RSA",
			Kid: key.ID,
			Use: jwkUseSignature,
			Alg: string(key.Algorithm),
			N:   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}, nil
	case *ecdsa.PublicKey:
		crv, crvErr := ecdsaCurveName(pub.Curve)
		if crvErr != nil {
			return JWK{}, crvErr
		}
		point, pointErr := pub.Bytes()
		if pointErr != nil {
			return JWK{}, fmt.Errorf("encode ECDSA public key: %w", pointErr)
		}
		coordSize := (pub.Curve.Params().BitSize + 7) / 8
		if len(point) != 1+2*coordSize {
			return JWK{}, fmt.Errorf("unexpected ECDSA point length %d", len(point))
		}
		return JWK{
			Kty: "EC",
			Kid: key.ID,
			Use: jwkUseSignature,
			Alg: string(key.Algorithm),
			Crv: crv,
			X:   base64.RawURLEncoding.EncodeToString(point[1 : 1+coordSize]),
			Y:   base64.RawURLEncoding.EncodeToString(point[1+coordSize:]),
		}, nil
	default:
		return JWK{}, fmt.Errorf("unsupported public key type %T", key.PublicKey)
	}
}

func ecdsaCurveName(curve elliptic.Curve) (string, error) {
	switch curve {
	case elliptic.P224():
		return "P-224", nil
	case elliptic.P256():
		return "P-256", nil
	case elliptic.P384():
		return "P-384", nil
	case elliptic.P521():
		return "P-521", nil
	default:
		return "", fmt.Errorf("unsupported elliptic curve")
	}
}
