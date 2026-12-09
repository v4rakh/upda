package auth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testIssuer   = "https://idp.example.com"
	testAudience = "upda"
)

var testRoleValues = OidcRoleValues{
	constant.RoleViewer:   "upda-viewer",
	constant.RoleOperator: "upda-operator",
	constant.RoleAdmin:    "upda-admin",
}

func newTestSigner(t *testing.T) (*rsa.PrivateKey, jose.Signer) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	require.NoError(t, err)

	return key, signer
}

func signClaims(t *testing.T, signer jose.Signer, claims map[string]any) string {
	payload, err := json.Marshal(claims)
	require.NoError(t, err)

	signed, err := signer.Sign(payload)
	require.NoError(t, err)

	token, err := signed.CompactSerialize()
	require.NoError(t, err)

	return token
}

func validClaims(extra map[string]any) map[string]any {
	claims := map[string]any{
		"iss": testIssuer,
		"aud": testAudience,
		"sub": "subject-1",
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	for k, v := range extra {
		claims[k] = v
	}
	return claims
}

func newOidcEngine(key *rsa.PrivateKey) *gin.Engine {
	gin.SetMode(gin.TestMode)

	verifier := oidc.NewVerifier(testIssuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}, &oidc.Config{ClientID: testAudience})
	p := NewOidcProvider(verifier, "preferred_username", "groups", testRoleValues)

	r := gin.New()
	for _, m := range p.ProtectedMiddleware() {
		r.Use(m)
	}
	r.GET("/profile", func(c *gin.Context) {
		if !p.IsAuthenticated(c) {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		profile, status, _ := p.Profile(c)
		c.JSON(status, profile)
	})

	return r
}

func requestProfile(r *gin.Engine, authorization string) (*httptest.ResponseRecorder, *Profile) {
	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	if authorization != "" {
		req.Header.Set(headerAuthorization, authorization)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var profile Profile
	_ = json.Unmarshal(w.Body.Bytes(), &profile)
	return w, &profile
}

func TestOidcProviderAuthenticates(t *testing.T) {
	key, signer := newTestSigner(t)
	_, foreign := newTestSigner(t)
	r := newOidcEngine(key)

	tests := []struct {
		name          string
		authorization string
		want          int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"other scheme", "Basic " + signClaims(t, signer, validClaims(nil)), http.StatusUnauthorized},
		{"garbage", "Bearer garbage", http.StatusUnauthorized},
		{"foreign key", "Bearer " + signClaims(t, foreign, validClaims(nil)), http.StatusUnauthorized},
		{"wrong issuer", "Bearer " + signClaims(t, signer, validClaims(map[string]any{"iss": "https://evil.example.com"})), http.StatusUnauthorized},
		{"wrong audience", "Bearer " + signClaims(t, signer, validClaims(map[string]any{"aud": "other"})), http.StatusUnauthorized},
		{"expired", "Bearer " + signClaims(t, signer, validClaims(map[string]any{"exp": time.Now().Add(-time.Hour).Unix()})), http.StatusUnauthorized},
		{"valid", "Bearer " + signClaims(t, signer, validClaims(nil)), http.StatusOK},
		{"audience in a list", "Bearer " + signClaims(t, signer, validClaims(map[string]any{"aud": []string{"account", testAudience}})), http.StatusOK},
		{"lower case scheme", "bearer " + signClaims(t, signer, validClaims(nil)), http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, _ := requestProfile(r, tt.authorization)
			assert.Equal(t, tt.want, w.Code)
		})
	}
}

func TestOidcProviderProfile(t *testing.T) {
	key, signer := newTestSigner(t)
	r := newOidcEngine(key)

	_, profile := requestProfile(r, "Bearer "+signClaims(t, signer, validClaims(map[string]any{
		"preferred_username": "alice",
		"groups":             []string{"unrelated", "upda-operator"},
	})))
	assert.Equal(t, "subject-1", profile.Subject)
	assert.Equal(t, "alice", profile.PreferredUsername)
	assert.Equal(t, []constant.Role{constant.RoleViewer, constant.RoleOperator}, profile.Roles)

	// a user without a role is still authenticated, so the web interface can explain why nothing is shown
	w, profile := requestProfile(r, "Bearer "+signClaims(t, signer, validClaims(nil)))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "subject-1", profile.PreferredUsername, "falls back to the subject")
	assert.Empty(t, profile.Roles)
}

func TestOidcProviderMapRoles(t *testing.T) {
	tests := []struct {
		name       string
		rolesClaim string
		claims     string
		want       []constant.Role
	}{
		{"list", "groups", `{"groups":["upda-viewer"]}`, []constant.Role{constant.RoleViewer}},
		{"highest wins", "groups", `{"groups":["upda-viewer","upda-admin"]}`, []constant.Role{constant.RoleViewer, constant.RoleOperator, constant.RoleAdmin}},
		{"single string", "role", `{"role":"upda-operator"}`, []constant.Role{constant.RoleViewer, constant.RoleOperator}},
		{"zitadel object", "urn:zitadel:iam:org:project:roles", `{"urn:zitadel:iam:org:project:roles":{"upda-admin":{"123":"example.com"}}}`, []constant.Role{constant.RoleViewer, constant.RoleOperator, constant.RoleAdmin}},
		{"keycloak nested", "resource_access.upda.roles", `{"resource_access":{"upda":{"roles":["upda-viewer"]}}}`, []constant.Role{constant.RoleViewer}},
		{"dotted name", "https://example.com/roles", `{"https://example.com/roles":["upda-viewer"]}`, []constant.Role{constant.RoleViewer}},
		{"missing", "groups", `{}`, []constant.Role{}},
		{"broken path", "resource_access.upda.roles", `{"resource_access":"upda"}`, []constant.Role{}},
		{"unmapped", "groups", `{"groups":["admins"]}`, []constant.Role{}},
		{"wrong type", "groups", `{"groups":42}`, []constant.Role{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var claims map[string]any
			require.NoError(t, json.Unmarshal([]byte(tt.claims), &claims))

			p := &OidcProvider{rolesClaim: tt.rolesClaim, roleValues: testRoleValues}
			assert.Equal(t, tt.want, p.mapRoles(claims))
		})
	}
}
