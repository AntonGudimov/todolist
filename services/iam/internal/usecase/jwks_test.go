package usecase

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"math/big"
	"testing"
	"todolist/internal/domain"
	"todolist/internal/testutil/fakes"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWKSServiceGetJWKSRSA(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	key := domain.Key{
		ID:        "rsa-2026-08",
		Algorithm: domain.AlgorithmRS512,
		PublicKey: &privateKey.PublicKey,
	}
	keyStore := fakes.NewFakeKeyStore(key, nil)
	keyStore.SetVerificationKeys([]domain.Key{key}, nil)
	service := NewJWKSService(keyStore)

	jwks, jwksErr := service.GetJWKS(context.Background())
	require.NoError(t, jwksErr)
	require.Len(t, jwks.Keys, 1)

	jwk := jwks.Keys[0]
	assert.Equal(t, "RSA", jwk.Kty)
	assert.Equal(t, key.ID, jwk.Kid)
	assert.Equal(t, "sig", jwk.Use)
	assert.Equal(t, "RS512", jwk.Alg)
	assert.Empty(t, jwk.Crv)
	assert.Empty(t, jwk.X)
	assert.Empty(t, jwk.Y)

	nBytes, nErr := base64.RawURLEncoding.DecodeString(jwk.N)
	require.NoError(t, nErr)
	assert.Equal(t, 0, privateKey.N.Cmp(new(big.Int).SetBytes(nBytes)))

	eBytes, eErr := base64.RawURLEncoding.DecodeString(jwk.E)
	require.NoError(t, eErr)
	assert.Equal(t, privateKey.E, int(new(big.Int).SetBytes(eBytes).Int64()))
}

func TestJWKSServiceGetJWKS_ECDSA(t *testing.T) {
	tests := []struct {
		name     string
		curve    elliptic.Curve
		alg      domain.Algorithm
		wantCrv  string
		wantSize int
	}{
		{"P-224", elliptic.P224(), domain.AlgorithmES224, "P-224", 28},
		{"P-256", elliptic.P256(), domain.AlgorithmES256, "P-256", 32},
		{"P-384", elliptic.P384(), domain.AlgorithmES384, "P-384", 48},
		{"P-521", elliptic.P521(), domain.AlgorithmES512, "P-521", 66},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			privateKey, err := ecdsa.GenerateKey(tt.curve, rand.Reader)
			require.NoError(t, err)
			key := domain.Key{
				ID:        "ecdsa-2026-07",
				Algorithm: tt.alg,
				PublicKey: &privateKey.PublicKey,
			}
			keyStore := fakes.NewFakeKeyStore(key, nil)
			keyStore.SetVerificationKeys([]domain.Key{key}, nil)
			service := NewJWKSService(keyStore)

			jwks, jwksErr := service.GetJWKS(context.Background())
			require.NoError(t, jwksErr)
			require.Len(t, jwks.Keys, 1)

			jwk := jwks.Keys[0]
			assert.Equal(t, "EC", jwk.Kty)
			assert.Equal(t, key.ID, jwk.Kid)
			assert.Equal(t, "sig", jwk.Use)
			assert.Equal(t, string(tt.alg), jwk.Alg)
			assert.Equal(t, tt.wantCrv, jwk.Crv)
			assert.Empty(t, jwk.N)
			assert.Empty(t, jwk.E)

			point, pointErr := privateKey.PublicKey.Bytes()
			require.NoError(t, pointErr)

			xBytes, xErr := base64.RawURLEncoding.DecodeString(jwk.X)
			require.NoError(t, xErr)
			assert.Len(t, xBytes, tt.wantSize)
			assert.Equal(t, point[1:1+tt.wantSize], xBytes)

			yBytes, yErr := base64.RawURLEncoding.DecodeString(jwk.Y)
			require.NoError(t, yErr)
			assert.Len(t, yBytes, tt.wantSize)
			assert.Equal(t, point[1+tt.wantSize:], yBytes)
		})
	}
}

func TestJWKSServiceGetJWKSKeyStoreErr(t *testing.T) {
	keyStoreErr := errors.New("keystore unavailable")
	keyStore := fakes.NewFakeKeyStore(domain.Key{}, nil)
	keyStore.SetVerificationKeys(nil, keyStoreErr)
	service := NewJWKSService(keyStore)

	_, err := service.GetJWKS(context.Background())
	assert.ErrorIs(t, err, keyStoreErr)
}

func TestJWKSServiceGetJWKSUnsupportedPublicKeyErr(t *testing.T) {
	key := domain.Key{
		ID:        "unsupported-2026-07",
		Algorithm: domain.AlgorithmRS256,
		PublicKey: struct{}{},
	}
	keyStore := fakes.NewFakeKeyStore(key, nil)
	keyStore.SetVerificationKeys([]domain.Key{key}, nil)
	service := NewJWKSService(keyStore)

	_, err := service.GetJWKS(context.Background())
	assert.Error(t, err)
}
