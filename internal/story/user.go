package story

import (
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// User is a user account in the story.
type User struct {
	w       *World
	login   string
	profile orgdomain.UserCreated
}

// User creates a user account, who signs themselves up. Configure it (Name,
// Email) straight away; the account is created at the next step.
func (w *World) User(login string) *User {
	u := &User{w: w, login: login, profile: orgdomain.UserCreated{Login: login}}
	w.stage(u)
	return u
}

func (u *User) create() { u.w.emit(u.login, u.profile) }

// Login is the account's login.
func (u *User) Login() string { return u.login }

// Name sets the display name the account is created with.
func (u *User) Name(name string) *User {
	if u.w.staged(u, "User.Name") {
		u.profile.Name = name
	}
	return u
}

// Email sets the email the account is created with.
func (u *User) Email(email string) *User {
	if u.w.staged(u, "User.Email") {
		u.profile.Email = email
	}
	return u
}

// At sets the time of the user's next event, the creation if it is still
// waiting.
func (u *User) At(t time.Time) *User {
	u.w.setCursor(t)
	return u
}

// TwoFactor has the user set their two-factor authentication method.
func (u *User) TwoFactor(method orgdomain.TwoFactor) *User {
	u.w.settle()
	u.w.emit(u.login, orgdomain.UserTwoFactorSet{Login: u.login, Method: method})
	return u
}

// Token has the user issue themselves a classic token with the given OAuth
// scopes, none if none are given, so a request that presents it acts as them
// (docs/server.md). Tokens are fixtures, never real credentials.
func (u *User) Token(token string, scopes ...string) *User {
	u.w.settle()
	u.w.emit(u.login, orgdomain.TokenIssued{Token: token, Login: u.login, Scopes: append([]string{}, scopes...)})
	return u
}

// Repo creates a repository in the user's own account, public unless Private
// says otherwise. The user acts for it.
func (u *User) Repo(name string) *Repo {
	return newRepo(u.w, u.login, name, u.login)
}
