package auth

import (
	"errors"
	"net/http"
	"strings"

	"git.myservermanager.com/varakh/upda/internal/server/constant"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

const (
	contextKeyOidcProfile = "OIDC_PROFILE"
	headerAuthorization   = "Authorization"
	bearerPrefix          = "bearer "
)

var errOidcNoRoute = errors.New("signing in and out happens at the identity provider")

// OidcRoleValues maps each role to the value an identity provider puts into the roles claim
type OidcRoleValues map[constant.Role]string

// OidcProvider authenticates requests by a bearer access token, which the web interface obtains from the
// identity provider itself. Nothing is stored server side, so a role change applies with the next token.
type OidcProvider struct {
	config        *ProviderConfig
	verifier      *oidc.IDTokenVerifier
	usernameClaim string
	rolesClaim    string
	roleValues    OidcRoleValues
}

// NewOidcProvider takes a verifier which checks signature, issuer, audience and expiry of a token
func NewOidcProvider(verifier *oidc.IDTokenVerifier, usernameClaim string, rolesClaim string, roleValues OidcRoleValues) Provider {
	return &OidcProvider{config: &ProviderConfig{
		HasProfileRoute: true,
		ProfilePath:     routeProfile,
		ProfileMethod:   http.MethodGet,
	}, verifier: verifier, usernameClaim: usernameClaim, rolesClaim: rolesClaim, roleValues: roleValues}
}

func (p *OidcProvider) Config() *ProviderConfig {
	return p.config
}

func (p *OidcProvider) PublicMiddleware() []gin.HandlerFunc {
	return nil
}

func (p *OidcProvider) ProtectedMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{func(c *gin.Context) {
		header := c.GetHeader(headerAuthorization)
		if len(header) <= len(bearerPrefix) || !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
			c.Next()
			return
		}

		if profile, err := p.verify(c, header[len(bearerPrefix):]); err != nil {
			log.Ctx(c.Request.Context()).Debug().Err(err).Msg("Rejecting access token")
		} else {
			c.Set(contextKeyOidcProfile, profile)
		}

		c.Next()
	}}
}

// IsAuthenticated holds for a user without any role too, so the web interface can tell them apart
func (p *OidcProvider) IsAuthenticated(c *gin.Context, passThroughFunc ...ProviderPassThroughFunc) bool {
	for _, passFn := range passThroughFunc {
		if passFn(c) {
			return true
		}
	}

	_, err := p.RouteContext(c)
	return err == nil
}

func (p *OidcProvider) Login(_ *gin.Context) (int, error) {
	return http.StatusNotFound, errOidcNoRoute
}

func (p *OidcProvider) Logout(_ *gin.Context) (int, error) {
	return http.StatusNotFound, errOidcNoRoute
}

func (p *OidcProvider) Profile(c *gin.Context) (*Profile, int, error) {
	profile, err := p.RouteContext(c)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return profile, http.StatusOK, nil
}

func (p *OidcProvider) RouteContext(c *gin.Context) (*Profile, error) {
	value, _ := c.Get(contextKeyOidcProfile)
	profile, ok := value.(*Profile)
	if !ok || profile == nil {
		return nil, errProfileEmpty
	}

	return profile, nil
}

func (p *OidcProvider) verify(c *gin.Context, rawToken string) (*Profile, error) {
	token, err := p.verifier.Verify(c.Request.Context(), rawToken)
	if err != nil {
		return nil, err
	}

	var claims map[string]any
	if err = token.Claims(&claims); err != nil {
		return nil, err
	}

	// access tokens of some identity providers carry no profile claims, the subject is the best name left
	username, _ := claims[p.usernameClaim].(string)
	if username == "" {
		username = token.Subject
	}

	return &Profile{Subject: token.Subject, PreferredUsername: username, Roles: p.mapRoles(claims)}, nil
}

// mapRoles grants the highest configured role found in the roles claim together with the roles it includes
func (p *OidcProvider) mapRoles(claims map[string]any) []constant.Role {
	values := claimValues(lookupClaim(claims, p.rolesClaim))

	roles := constant.RoleValues()
	for i := len(roles) - 1; i >= 0; i-- {
		if _, found := values[p.roleValues[roles[i]]]; found {
			return RolesUpTo(roles[i])
		}
	}

	return []constant.Role{}
}

// lookupClaim prefers a claim named exactly like path, because claim names may contain dots themselves
func lookupClaim(claims map[string]any, path string) any {
	if value, found := claims[path]; found {
		return value
	}

	var current any = claims
	for _, part := range strings.Split(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = object[part]
	}

	return current
}

// claimValues accepts a list of strings, an object whose keys are the values (Zitadel) and a single string
func claimValues(claim any) map[string]struct{} {
	values := make(map[string]struct{})

	switch v := claim.(type) {
	case string:
		values[v] = struct{}{}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				values[s] = struct{}{}
			}
		}
	case map[string]any:
		for key := range v {
			values[key] = struct{}{}
		}
	}

	delete(values, "")
	return values
}
