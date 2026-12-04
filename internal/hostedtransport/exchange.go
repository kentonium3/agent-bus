//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const ReadGrant, OperateGrant = "orchestration:read", "orchestration:operate"
const accessType = "urn:ietf:params:oauth:token-type:access_token"

var pairingCode = regexp.MustCompile(`^[23456789ABCDEFGHJKLMNPQRSTUVWXYZ]{12}$`)
var safeBearer = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)

type Credential struct {
	EnvironmentID, accessToken string
	ExpiresAt                  time.Time
}

func (c Credential) String() string      { return "T3 pairing credential" }
func (c Credential) GoString() string    { return c.String() }
func (c Credential) AccessToken() string { return c.accessToken }
func (c Credential) Scopes() [2]string   { return [2]string{ReadGrant, OperateGrant} }

// NewCredential validates loaded pairing fields, including their canonical scope order.
func NewCredential(id, bearer string, scopes [2]string, expires time.Time) (Credential, error) {
	if id == "" || !safeBearer.MatchString(bearer) || scopes != [2]string{ReadGrant, OperateGrant} {
		return Credential{}, AuthRefused
	}
	c := Credential{id, bearer, expires.UTC()}
	return c, c.check(id)
}
func (c Credential) check(id string) error {
	switch {
	case c.EnvironmentID != id:
		return EnvironmentChanged
	case c.accessToken == "":
		return AuthRefused
	case !time.Now().UTC().Before(c.ExpiresAt):
		return Expired
	}
	return nil
}
func (e Environment) Exchange(ctx context.Context, code string) (Credential, error) {
	if !pairingCode.MatchString(code) {
		return Credential{}, AuthRefused
	}
	if err := e.Verify(ctx); err != nil {
		return Credential{}, err
	}
	start := time.Now().UTC()
	form := url.Values{
		"grant_type":           {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token":        {code},
		"subject_token_type":   {"urn:t3:params:oauth:token-type:environment-bootstrap"},
		"requested_token_type": {accessType},
		"scope":                {ReadGrant + " " + OperateGrant},
	}
	var body struct {
		Bearer  string `json:"access_token"`
		Issued  string `json:"issued_token_type"`
		Type    string `json:"token_type"`
		Seconds int64  `json:"expires_in"`
		Scope   string `json:"scope"`
	}
	if err := e.readJSON(ctx, "POST", "/oauth/token", strings.NewReader(form.Encode()), shortLimit, &body); err != nil { // hygiene:allow T3 HTTP route, not a credential file
		return Credential{}, err
	}
	if body.Issued != accessType || body.Type != "Bearer" || !safeBearer.MatchString(body.Bearer) ||
		body.Seconds <= 0 || body.Seconds > (1<<63-1)/int64(time.Second) ||
		(body.Scope != ReadGrant+" "+OperateGrant && body.Scope != OperateGrant+" "+ReadGrant) {
		return Credential{}, ResponseInvalid
	}
	c := Credential{e.id, body.Bearer, start.Add(time.Duration(body.Seconds) * time.Second)}
	return c, c.check(e.id)
}
