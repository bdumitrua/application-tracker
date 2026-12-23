package account

import (
	"context"
	"net/http"

	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

const cookieName = "tracker_session"

type contextKey struct{}

// Current returns the signed-in account of a request; every handler behind Guard has one.
func Current(ctx context.Context) User {
	user, _ := ctx.Value(contextKey{}).(User)
	return user
}

// HTTP serves sign-in and guards the other routes.
type HTTP struct {
	Accounts *Service
	// Secure marks the cookie for HTTPS only: set when the instance is opened over HTTPS.
	Secure bool
	// Client names who asks by the address, for the sign-in limits.
	Client func(r *http.Request) string
}

// Guard lets only a signed-in account through.
func (h *HTTP) Guard(next httpx.Handler) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		cookie, err := r.Cookie(cookieName)
		if err != nil {
			return ErrSignedOut
		}
		user, renewed, err := h.Accounts.BySession(r.Context(), cookie.Value)
		if err != nil {
			return err
		}
		if renewed {
			h.setCookie(w, cookie.Value, int(SessionLife.Seconds()))
		}
		return next(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, user)))
	}
}

// SignIn handles POST /login.
func (h *HTTP) SignIn(w http.ResponseWriter, r *http.Request) error {
	client := h.Client(r)
	if !h.Accounts.signIns.Take(client) {
		return ErrTooMany
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	email := in.Line("email", "Email")
	in.Required("password", "Пароль")
	// Read as sent: spaces around a password are part of it
	password, _ := in.Raw("password").(string)
	if err := in.Err(); err != nil {
		return err
	}
	token, user, err := h.Accounts.SignIn(r.Context(), email, password, client)
	if err != nil {
		return err
	}
	h.setCookie(w, token, int(SessionLife.Seconds()))
	return httpx.OK(w, user)
}

// SignOut handles POST /logout.
func (h *HTTP) SignOut(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ErrSignedOut
	}
	if err := h.Accounts.SignOut(r.Context(), cookie.Value); err != nil {
		return err
	}
	h.setCookie(w, "", -1)
	return httpx.NoContent(w)
}

// Me handles GET /user.
func (h *HTTP) Me(w http.ResponseWriter, r *http.Request) error {
	return httpx.OK(w, Current(r.Context()))
}

// setCookie sends the session cookie; only an instance opened over plain HTTP, in a private network, gets it without
// the Secure mark, which a browser would refuse there.
func (h *HTTP) setCookie(w http.ResponseWriter, token string, maxAge int) {
	cookie := &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
	cookie.Secure = h.Secure
	http.SetCookie(w, cookie)
}
