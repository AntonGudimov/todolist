package usecase

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	infrastructurejwt "github.com/AntonGudimov/todolist/services/iam/internal/infrastructure/jwt"
	"github.com/AntonGudimov/todolist/services/iam/internal/testutil/fakes"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

func TestJWKSServiceGetJWKSVerifiesTokensAcrossKeyRotation(t *testing.T) {
	keysDir := t.TempDir()
	rsaPrivate, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ecdsaPrivate, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	writeTestKeyDir(t, keysDir, "rsa-2026-08", domain.AlgorithmRS256, rsaPrivate)
	writeTestKeyDir(t, keysDir, "ecdsa-2026-07", domain.AlgorithmES384, ecdsaPrivate)
	require.NoError(t, os.WriteFile(filepath.Join(keysDir, "active"), []byte("rsa-2026-08"), 0600))

	keyStore, err := infrastructurejwt.NewFileKeyStore(keysDir)
	require.NoError(t, err)
	jwtService := infrastructurejwt.NewJWTService(keyStore, &configs.JWTConfig{
		Issuer:   "iam",
		TokenTTL: 15 * time.Minute,
	})

	userID := uuid.New()
	rsaToken, err := jwtService.CreateAccessToken(userID)
	require.NoError(t, err)

	// Rotate the signing key from RSA to ECDSA while retaining the RSA public key.
	require.NoError(t, os.WriteFile(filepath.Join(keysDir, "active"), []byte("ecdsa-2026-07"), 0600))
	require.NoError(t, keyStore.Reload())
	ecdsaToken, err := jwtService.CreateAccessToken(userID)
	require.NoError(t, err)

	keySet, err := NewJWKSService(keyStore).GetJWKS(context.Background())
	require.NoError(t, err)
	require.Len(t, keySet.Keys, 2)

	for _, tokenString := range []string{rsaToken, ecdsaToken} {
		token, parseErr := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			kid, _ := token.Header["kid"].(string)
			for _, jwk := range keySet.Keys {
				if jwk.Kid == kid && jwk.Alg == token.Method.Alg() {
					return publicKeyFromJWK(t, jwk), nil
				}
			}
			return nil, errors.New("no matching key in JWKS")
		}, jwt.WithIssuer("iam"))
		require.NoError(t, parseErr)
		assert.True(t, token.Valid)
		subject, subErr := token.Claims.GetSubject()
		require.NoError(t, subErr)
		assert.Equal(t, userID.String(), subject)
	}
}

func writeTestKeyDir(t *testing.T, root, id string, alg domain.Algorithm, privateKey crypto.PrivateKey) {
	t.Helper()
	dir := filepath.Join(root, id)
	require.NoError(t, os.Mkdir(dir, 0755))

	privDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "private.key"), pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privDER,
	}), 0600))

	var pub crypto.PublicKey
	switch k := privateKey.(type) {
	case *rsa.PrivateKey:
		pub = &k.PublicKey
	case *ecdsa.PrivateKey:
		pub = &k.PublicKey
	}
	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "public.key"), pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubDER,
	}), 0600))

	meta, err := json.Marshal(map[string]string{"algorithm": string(alg)})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "metadata.json"), meta, 0600))
}

func publicKeyFromJWK(t *testing.T, jwk JWK) crypto.PublicKey {
	t.Helper()
	switch jwk.Kty {
	case "RSA":
		nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
		require.NoError(t, err)
		eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
		require.NoError(t, err)
		return &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: int(new(big.Int).SetBytes(eBytes).Int64()),
		}
	case "EC":
		var curve elliptic.Curve
		switch jwk.Crv {
		case "P-224":
			curve = elliptic.P224()
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		case "P-521":
			curve = elliptic.P521()
		default:
			t.Fatalf("unsupported curve %s", jwk.Crv)
		}
		coordSize := (curve.Params().BitSize + 7) / 8
		xBytes, err := base64.RawURLEncoding.DecodeString(jwk.X)
		require.NoError(t, err)
		yBytes, err := base64.RawURLEncoding.DecodeString(jwk.Y)
		require.NoError(t, err)
		point := make([]byte, 1+2*coordSize)
		point[0] = 4
		copy(point[1+coordSize-len(xBytes):1+coordSize], xBytes)
		copy(point[1+2*coordSize-len(yBytes):], yBytes)
		pub, err := ecdsa.ParseUncompressedPublicKey(curve, point)
		require.NoError(t, err)
		return pub
	default:
		t.Fatalf("unsupported kty %s", jwk.Kty)
		return nil
	}
}
