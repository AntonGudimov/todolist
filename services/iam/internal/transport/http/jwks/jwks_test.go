package jwks

import (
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
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
	"todolist/internal/configs"
	"todolist/internal/domain"
	infrastructurejwt "todolist/internal/infrastructure/jwt"
	"todolist/internal/testutil/fakes"
	"todolist/internal/transport/http/middleware"
	"todolist/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWKSHandlerServesVerifiableRSAAndECDSAKeys(t *testing.T) {
	keysDir := t.TempDir()
	rsaPrivate := generateRSAKey(t)
	ecdsaPrivate := generateECDSAKey(t, elliptic.P384())
	writeKeyDir(t, keysDir, "rsa-2026-08", domain.AlgorithmRS256, rsaPrivate)
	writeKeyDir(t, keysDir, "ecdsa-2026-07", domain.AlgorithmES384, ecdsaPrivate)
	writeActiveKey(t, keysDir, "rsa-2026-08")

	keyStore, err := infrastructurejwt.NewFileKeyStore(keysDir)
	require.NoError(t, err)
	jwtService := infrastructurejwt.NewJWTService(keyStore, &configs.JWTConfig{
		Issuer:   "iam",
		TokenTTL: 15 * time.Minute,
	})

	userID := uuid.New()
	rsaToken, err := jwtService.CreateAccessToken(userID)
	require.NoError(t, err)

	// Rotate signing key from RSA to ECDSA while keeping the RSA public key loaded.
	writeActiveKey(t, keysDir, "ecdsa-2026-07")
	require.NoError(t, keyStore.Reload())
	ecdsaToken, err := jwtService.CreateAccessToken(userID)
	require.NoError(t, err)

	router := newTestRouter(NewJWKSHandler(usecase.NewJWKSService(keyStore), slog.New(slog.NewTextHandler(io.Discard, nil))))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("X-Request-ID"))
	assert.Empty(t, rec.Header().Get("Cache-Control"))

	var rawBody struct {
		Keys []map[string]any `json:"keys"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &rawBody))
	require.Len(t, rawBody.Keys, 2)
	assert.Equal(t, "ecdsa-2026-07", rawBody.Keys[0]["kid"])
	assert.Equal(t, "rsa-2026-08", rawBody.Keys[1]["kid"])
	for _, rawKey := range rawBody.Keys {
		for _, privateField := range []string{"d", "p", "q", "dp", "dq", "qi", "oth"} {
			assert.NotContains(t, rawKey, privateField)
		}
	}

	var keySet usecase.JWKS
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &keySet))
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

func TestJWKSHandlerServesStandardES512Algorithm(t *testing.T) {
	privateKey := generateECDSAKey(t, elliptic.P521())
	keyStore := fakes.NewFakeKeyStore(domain.Key{}, nil)
	keyStore.SetVerificationKeys([]domain.Key{{
		ID:        "ecdsa-2026-09",
		Algorithm: domain.AlgorithmES512,
		PublicKey: &privateKey.PublicKey,
	}}, nil)

	router := newTestRouter(NewJWKSHandler(usecase.NewJWKSService(keyStore), slog.New(slog.NewTextHandler(io.Discard, nil))))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var keySet usecase.JWKS
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &keySet))
	require.Len(t, keySet.Keys, 1)
	assert.Equal(t, "ES512", keySet.Keys[0].Alg)
	assert.Equal(t, "P-521", keySet.Keys[0].Crv)
}

func TestJWKSHandlerReturns500OnError(t *testing.T) {
	keyStore := fakes.NewFakeKeyStore(domain.Key{}, nil)
	keyStore.SetVerificationKeys(nil, errors.New("boom"))

	router := newTestRouter(NewJWKSHandler(usecase.NewJWKSService(keyStore), slog.New(slog.NewTextHandler(io.Discard, nil))))

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"error": "Something went wrong"}`, rec.Body.String())
}

func newTestRouter(handler *JWKSHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router.GET(
		"/.well-known/jwks.json",
		middleware.RequestIDMiddleware(),
		middleware.SlogMiddleware(logger),
		handler.JWKS,
	)
	return router
}

func generateRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return key
}

func generateECDSAKey(t *testing.T, curve elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	require.NoError(t, err)
	return key
}

func writeKeyDir(t *testing.T, root, id string, alg domain.Algorithm, privateKey crypto.PrivateKey) {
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

func writeActiveKey(t *testing.T, root, id string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, "active"), []byte(id), 0600))
}

func publicKeyFromJWK(t *testing.T, jwk usecase.JWK) crypto.PublicKey {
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
