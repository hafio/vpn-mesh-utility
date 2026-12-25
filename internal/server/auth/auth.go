// Package auth is the web UI's authentication (spec S8.4): argon2id
// passwords, TOTP as the second factor, server-side sessions, CSRF tokens and
// login lockout, plus the client-address and rate-limit helpers the agent API
// shares. The UI (M2b) drives the sign-in flow through Service; the `meshctl
// user` commands manage accounts through it.
//
// Sign-in is two steps. Login checks the password and opens a session that
// may only finish the second factor, for TOTPWindow. SecondFactor (or, for a
// user without TOTP yet, BeginEnrollment and ConfirmEnrollment) promotes it to
// a full session. Authorize accepts only full sessions.
package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/pquerna/otp"

	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/validate"
)

// DB is the part of *store.Store auth needs.
type DB interface {
	Tx(ctx context.Context, fn func(*store.Tx) error) error
}

// Config configures a Service.
type Config struct {
	DB DB
	// Sealer opens and seals TOTP secrets; nil limits the service to account
	// management (the CLI).
	Sealer *Sealer
	Now    func() time.Time
	// Params is the argon2id cost; zero means DefaultParams. Tests use a
	// cheap one.
	Params Params
	// Issuer names the mesh in authenticator apps; "" means "meshctl".
	Issuer string
	// Log gets the failed sign-ins and the lockouts; nil discards them.
	Log *slog.Logger
}

// Service signs users in and manages their accounts.
type Service struct {
	db     DB
	sealer *Sealer
	now    func() time.Time
	log    *slog.Logger
	issuer string
	lock   *Lockout
	hashes *hasher
	// dummy is verified when the username does not exist, so the answer
	// takes as long as a wrong password.
	dummy string
	// setup is the sha256 of the setup code while the setup page is open
	// (setup.go).
	setupMu sync.Mutex
	setup   []byte
}

// Errors a sign-in can end with. ErrBadLogin is the same for an unknown
// user, a wrong password and a disabled account, so it does not tell an
// attacker which usernames exist.
var (
	ErrBadLogin   = errors.New("wrong username or password")
	ErrNoSession  = errors.New("not signed in, or the session expired; sign in again")
	ErrNeedsTOTP  = errors.New("this account has no authenticator yet; enroll one first")
	ErrNoSealer   = errors.New("this command cannot handle TOTP secrets; use the web UI")
	ErrHasTOTP    = errors.New("this account already has an authenticator; an administrator can reset it with `meshctl user reset-totp`")
	ErrUserExists = errors.New("a user with this name already exists")
	ErrNoUser     = errors.New("user does not exist")
	// ErrWrongPassword is a password change with the wrong current password.
	ErrWrongPassword = errors.New("the current password is wrong")
	// ErrNoEnrollment is a code sent for an enrolment that was never started.
	ErrNoEnrollment = errors.New("no enrolment in progress; start it again")
	// ErrBusy refuses a sign-in step at once while others are being checked;
	// it is no failed sign-in (amendment A65).
	ErrBusy = errors.New("the control plane is checking other sign-ins; try again in a few seconds")
)

// New returns a service.
func New(c Config) *Service {
	if c.Now == nil {
		c.Now = time.Now
	}
	if c.Params == (Params{}) {
		c.Params = DefaultParams()
	}
	if c.Issuer == "" {
		c.Issuer = "meshctl"
	}
	if c.Log == nil {
		c.Log = slog.New(slog.DiscardHandler)
	}
	return &Service{db: c.DB, sealer: c.Sealer, now: c.Now, log: c.Log, issuer: c.Issuer, lock: NewLockout(), hashes: newHasher(c.Params),
		dummy: HashPassword("not a real password", c.Params)}
}

// Pending is a session that passed the password and waits for the second
// factor.
type Pending struct {
	Cookie  string
	Session Session
	// NeedsEnrollment means the user has no authenticator yet: the UI shows
	// BeginEnrollment's QR code instead of asking for a code.
	NeedsEnrollment bool
}

// Login checks the first factor. It is counted as a failed sign-in while it
// is checked and taken back when the password is right; the failures before it
// stay until the second factor passes (amendment A65).
func (s *Service) Login(ctx context.Context, ip, username, password string) (Pending, error) {
	now := s.now()
	try, err := s.lock.Begin(ip, username, now)
	if err != nil {
		return Pending{}, err
	}
	u, renewed, err := s.checkPassword(ctx, username, password)
	if errors.Is(err, ErrBadLogin) {
		s.failed(try, "password", u.Username)
		return Pending{}, err
	}
	s.lock.TakeBack(try)
	if err != nil {
		return Pending{}, err
	}
	return s.create(ctx, u, renewed, now)
}

// checkPassword returns the user a password belongs to; an unknown user, a
// wrong password and a disabled account are the same ErrBadLogin, with the
// user of that name, if there is one, for the log. The hash runs between
// transactions, never inside one (hasher). renewed is the password's new hash
// when the stored one was made under other parameters.
func (s *Service) checkPassword(ctx context.Context, username, password string) (u store.User, renewed string, err error) {
	found := false
	err = s.db.Tx(ctx, func(tx *store.Tx) error {
		var err error
		u, err = tx.UserByName(username)
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		if err != nil {
			// The store's error quotes the name, which may be a password in the
			// wrong field; the web UI logs this one, so it keeps the cause only.
			return fmt.Errorf("read the user who signs in: %w", errors.Unwrap(err))
		}
		found = true
		return nil
	})
	if err != nil {
		return store.User{}, "", err
	}
	stored := s.dummy // equal time for unknown users
	if found {
		stored = u.PasswordHash
	}
	ok, renewed, err := s.hashes.signIn(stored, password)
	if err != nil {
		return store.User{}, "", err
	}
	if !found || !ok || u.Disabled {
		return u, "", ErrBadLogin
	}
	return u, renewed, nil
}

// failed ends an attempt that failed and logs it, and the lockout it starts:
// from where, and for which user. user is the name of an existing one, else "":
// people type passwords into the username field, so nothing that was sent
// reaches the log.
func (s *Service) failed(try *Attempt, step, user string) {
	if user == "" {
		user = "(unknown)" // never a username
	}
	byIP, byUser := s.lock.Fail(try)
	s.log.Warn("failed sign-in", "step", step, "user", user, "ip", try.ip)
	if !byIP.IsZero() {
		s.log.Warn("sign-in lockout: too many failures from one address", "user", user, "ip", try.ip, "until", byIP)
	}
	if !byUser.IsZero() {
		s.log.Warn("sign-in lockout: too many failures for one username", "user", user, "ip", try.ip, "until", byUser)
	}
}

// create opens the session of a user who passed the password and stores the
// password's renewed hash, if any. The account is read again: it may have
// changed while the password was checked.
func (s *Service) create(ctx context.Context, u store.User, renewed string, now time.Time) (Pending, error) {
	cookie := newSecret()
	row := store.Session{IDHash: hashCookie(cookie), UserID: u.ID, CreatedAt: now.Unix(), LastSeen: now.Unix(),
		ExpiresAt: now.Add(TOTPWindow).Unix(), CSRF: newSecret()}
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		checked := u.PasswordHash
		var err error
		if u, err = tx.UserByID(u.ID); err != nil {
			return err
		}
		if u.Disabled {
			return ErrBadLogin
		}
		if u.PasswordHash != checked {
			return ErrBusy // reset, or renewed by a sign-in beside this one: another try tells
		}
		if renewed != "" {
			if err := tx.SetPassword(u.ID, renewed); err != nil {
				return err
			}
		}
		return tx.InsertSession(row)
	})
	if err != nil {
		return Pending{}, err
	}
	return Pending{Cookie: cookie, Session: session(row, u), NeedsEnrollment: !u.TOTPEnrolled}, nil
}

func session(row store.Session, u store.User) Session {
	return Session{UserID: u.ID, Username: u.Username, CSRF: row.CSRF, TOTPOK: row.TOTPOK, ExpiresAt: time.Unix(row.ExpiresAt, 0),
		Admin: u.Admin}
}

// load reads a live session and its user inside tx.
func load(tx *store.Tx, cookie string, now time.Time) (store.Session, store.User, error) {
	if !reCookie.MatchString(cookie) {
		return store.Session{}, store.User{}, ErrNoSession
	}
	row, err := tx.SessionByHash(hashCookie(cookie))
	if errors.Is(err, store.ErrNotFound) {
		return store.Session{}, store.User{}, ErrNoSession
	}
	if err != nil {
		return store.Session{}, store.User{}, err
	}
	if now.Unix() >= row.ExpiresAt {
		return store.Session{}, store.User{}, ErrNoSession
	}
	u, err := tx.UserByID(row.UserID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && u.Disabled) {
		return store.Session{}, store.User{}, ErrNoSession
	}
	return row, u, err
}

// fullExpiry is when a full session expires if it is not used again: the idle
// limit, capped by the absolute one.
func fullExpiry(row store.Session, now time.Time) int64 {
	return min(now.Add(IdleTimeout).Unix(), time.Unix(row.CreatedAt, 0).Add(AbsoluteTimeout).Unix())
}

// SecondFactor checks a TOTP code for a pending session and promotes it.
func (s *Service) SecondFactor(ctx context.Context, ip, cookie, code string) (Session, error) {
	if s.sealer == nil {
		return Session{}, ErrNoSealer
	}
	now := s.now()
	var (
		out Session
		try *Attempt
	)
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		row, u, err := load(tx, cookie, now)
		if err != nil {
			return err
		}
		if row.TOTPOK {
			out = session(row, u)
			return nil
		}
		if !u.TOTPEnrolled {
			return ErrNeedsTOTP
		}
		secret, err := s.sealer.Open(u.ID, u.TOTPSecret)
		if err != nil {
			return err
		}
		if try, err = s.lock.Begin(ip, u.Username, now); err != nil {
			return err
		}
		step, err := matchStep(secret, code, now)
		if err != nil {
			return err
		}
		if err := tx.UseTOTPStep(u.ID, step); err != nil {
			return err
		}
		row.TOTPOK, row.LastSeen, row.ExpiresAt = true, now.Unix(), fullExpiry(row, now)
		if err := tx.UpdateSession(row); err != nil {
			return err
		}
		out = session(row, u)
		return nil
	})
	s.settle(try, err)
	if err != nil {
		return Session{}, err
	}
	return out, nil
}

// settle ends the attempt that checked an authenticator code: a right one
// completes the sign-in and clears the counts, a wrong or used one goes on
// counting, and any other error was no guess. try is nil when no code was
// checked.
func (s *Service) settle(try *Attempt, err error) {
	switch {
	case try == nil:
		// refused before, or signed in already
	case err == nil:
		s.lock.Succeed(try)
	case errors.Is(err, ErrBadCode), errors.Is(err, store.ErrTOTPReplay):
		s.failed(try, "code", try.user)
	default:
		s.lock.TakeBack(try)
	}
}

// BeginEnrollment returns the authenticator secret a pending session's user
// is enrolling, creating one if there is none yet. Reloading the enrolment
// page therefore shows the same QR code the user may already have scanned.
func (s *Service) BeginEnrollment(ctx context.Context, cookie string) (*otp.Key, error) {
	if s.sealer == nil {
		return nil, ErrNoSealer
	}
	var key *otp.Key
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		_, u, err := load(tx, cookie, s.now())
		if err != nil {
			return err
		}
		if u.TOTPEnrolled {
			return ErrHasTOTP
		}
		if u.TOTPSecret != nil {
			key, err = s.keyOf(u)
			return err
		}
		if key, err = newTOTPKey(s.issuer, u.Username, ""); err != nil {
			return err
		}
		return tx.SetTOTP(u.ID, s.sealer.Seal(u.ID, key.Secret()), false)
	})
	if err != nil {
		return nil, err
	}
	return key, nil
}

// keyOf rebuilds the otpauth key of a user's sealed, unconfirmed secret.
func (s *Service) keyOf(u store.User) (*otp.Key, error) {
	secret, err := s.sealer.Open(u.ID, u.TOTPSecret)
	if err != nil {
		return nil, err
	}
	return newTOTPKey(s.issuer, u.Username, secret)
}

// ConfirmEnrollment checks the first code from the new authenticator,
// completes the enrolment and promotes the session.
func (s *Service) ConfirmEnrollment(ctx context.Context, ip, cookie, code string) (Session, error) {
	if s.sealer == nil {
		return Session{}, ErrNoSealer
	}
	now := s.now()
	var (
		out Session
		try *Attempt
	)
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		row, u, err := load(tx, cookie, now)
		if err != nil {
			return err
		}
		if u.TOTPEnrolled {
			return ErrHasTOTP
		}
		if u.TOTPSecret == nil {
			return ErrNoEnrollment
		}
		secret, err := s.sealer.Open(u.ID, u.TOTPSecret)
		if err != nil {
			return err
		}
		if try, err = s.lock.Begin(ip, u.Username, now); err != nil {
			return err
		}
		step, err := matchStep(secret, code, now)
		if err != nil {
			return err
		}
		if err := tx.SetTOTP(u.ID, u.TOTPSecret, true); err != nil {
			return err
		}
		if err := tx.UseTOTPStep(u.ID, step); err != nil {
			return err
		}
		row.TOTPOK, row.LastSeen, row.ExpiresAt = true, now.Unix(), fullExpiry(row, now)
		if err := tx.UpdateSession(row); err != nil {
			return err
		}
		u.TOTPEnrolled = true
		out = session(row, u)
		return tx.Audit("user:"+u.Username, u.ID, "user.totp_enrolled", u.Username, nil)
	})
	s.settle(try, err)
	if err != nil {
		return Session{}, err
	}
	return out, nil
}

// Current returns the live session behind a cookie -- full or still waiting
// for its second factor -- without extending it. The sign-in pages use it.
func (s *Service) Current(ctx context.Context, cookie string) (Session, error) {
	var out Session
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		row, u, err := load(tx, cookie, s.now())
		if err != nil {
			return err
		}
		out = session(row, u)
		out.Meshes, err = tx.UserMeshes(u.ID)
		return err
	})
	return out, err
}

// Peek returns the full session behind a cookie without extending it, for
// requests a page makes on its own (the dashboard's refresh): only what the
// user does keeps a session alive.
func (s *Service) Peek(ctx context.Context, cookie string) (Session, error) {
	out, err := s.Current(ctx, cookie)
	if err == nil && !out.TOTPOK {
		return Session{}, ErrNoSession
	}
	return out, err
}

// Authorize returns the full session behind a cookie and slides its idle
// expiry. A pending, expired or unknown session, or a disabled user, is
// ErrNoSession.
func (s *Service) Authorize(ctx context.Context, cookie string) (Session, error) {
	now := s.now()
	var out Session
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		row, u, err := load(tx, cookie, now)
		if err != nil {
			return err
		}
		if !row.TOTPOK {
			return ErrNoSession
		}
		row.LastSeen, row.ExpiresAt = now.Unix(), fullExpiry(row, now)
		if err := tx.UpdateSession(row); err != nil {
			return err
		}
		out = session(row, u)
		out.Meshes, err = tx.UserMeshes(u.ID)
		return err
	})
	return out, err
}

// Logout ends the session behind a cookie.
func (s *Service) Logout(ctx context.Context, cookie string) error {
	if !reCookie.MatchString(cookie) {
		return nil
	}
	return s.db.Tx(ctx, func(tx *store.Tx) error { return tx.DeleteSession(hashCookie(cookie)) })
}

// Access is what a new user may manage (amendment A49): everything (Admin),
// or one mesh, by name, granted at once.
type Access struct {
	Admin bool
	Mesh  string
}

// AddUser creates an account with its access; the user enrolls an
// authenticator at their first sign-in. The first user (the control plane
// has no enabled admin yet) is always an admin, so one asked to manage a
// single mesh is refused with ErrFirstAdmin. A mesh needs no user of its
// own: the admins, or the control plane's host, manage it. The answer's
// Admin says which the user became.
func (s *Service) AddUser(ctx context.Context, actor, username, password string, a Access) (store.User, error) {
	name, err := validate.Username("username", username)
	if err != nil {
		return store.User{}, err
	}
	if err := CheckPassword(password); err != nil {
		return store.User{}, err
	}
	if a.Mesh != "" {
		if a.Admin {
			return store.User{}, &validate.Error{Field: "mesh", Reason: "an admin manages every mesh; give the admin role or a mesh, not both"}
		}
		if _, err := validate.Name("mesh", a.Mesh); err != nil {
			return store.User{}, err
		}
	}
	hash, err := s.hashes.hash(ctx, password)
	if err != nil {
		return store.User{}, err
	}
	u := store.User{Username: name, PasswordHash: hash, Admin: a.Admin}
	err = s.db.Tx(ctx, func(tx *store.Tx) error {
		n, err := tx.Admins()
		if err != nil {
			return err
		}
		if n == 0 {
			if a.Mesh != "" {
				return ErrFirstAdmin
			}
			u.Admin = true
		}
		var m store.Mesh
		if a.Mesh != "" {
			if m, err = tx.MeshByName(a.Mesh); errors.Is(err, store.ErrNotFound) {
				return fmt.Errorf("%w: %q", ErrNoMesh, a.Mesh)
			} else if err != nil {
				return err
			}
		}
		if err := insertUser(tx, actor, &u); err != nil {
			return err
		}
		if m.ID == 0 {
			return nil
		}
		if _, err := tx.GrantMesh(u.ID, m.ID); err != nil {
			return err
		}
		return tx.In(m.ID).Audit(actor, 0, "user.grant", name, map[string]any{"mesh": m.Name})
	})
	if err != nil {
		return store.User{}, err
	}
	return u, nil
}

// insertUser adds u and audits it as actor's.
func insertUser(tx *store.Tx, actor string, u *store.User) error {
	if err := tx.InsertUser(u); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return fmt.Errorf("%w: %q", ErrUserExists, u.Username)
		}
		return fmt.Errorf("add the user: %w", errors.Unwrap(err)) // without the name, see checkPassword
	}
	return tx.Audit(actor, 0, "user.add", u.Username, map[string]any{"admin": u.Admin})
}

// ErrFirstAdmin refuses a first user who would manage one mesh: the first
// user is the control plane's admin.
var ErrFirstAdmin = errors.New("the control plane has no admin yet and its first user becomes one, who manages every mesh; add them without a mesh (`meshctl user add <name>`)")

// ErrLastAdmin refuses a change that would leave the control plane without
// an enabled admin.
var ErrLastAdmin = errors.New("the control plane needs at least one admin; make another user an admin first (`meshctl user grant <name> --admin`)")

// keepAdmin refuses to take away the last enabled admin.
func keepAdmin(tx *store.Tx) error {
	n, err := tx.Admins()
	if err != nil {
		return err
	}
	if n <= 1 {
		return ErrLastAdmin
	}
	return nil
}

// SetAdmin makes a user an admin or takes it away; the last enabled admin
// stays one. It applies at the user's next request.
func (s *Service) SetAdmin(ctx context.Context, actor, username string, admin bool) error {
	action := "user.admin"
	if !admin {
		action = "user.unadmin"
	}
	return s.access(ctx, actor, username, func(tx *store.Tx, u store.User) (string, any, error) {
		if !admin && u.Admin && !u.Disabled {
			if err := keepAdmin(tx); err != nil {
				return "", nil, err
			}
		}
		return action, nil, tx.SetUserAdmin(u.ID, admin)
	})
}

// Grant lets a user manage a mesh; Revoke takes it away. Both are audited in
// the mesh when they change something, and apply at the user's next
// request.
func (s *Service) Grant(ctx context.Context, actor, username, mesh string) error {
	return s.grant(ctx, actor, username, mesh, true)
}

// Revoke takes a mesh away from a user; see Grant.
func (s *Service) Revoke(ctx context.Context, actor, username, mesh string) error {
	return s.grant(ctx, actor, username, mesh, false)
}

// ErrNoMesh means a grant names a mesh the control plane does not have.
var ErrNoMesh = errors.New("this control plane has no such mesh; `meshctl mesh list` shows its meshes")

func (s *Service) grant(ctx context.Context, actor, username, mesh string, on bool) error {
	if _, err := validate.Name("mesh", mesh); err != nil {
		return err
	}
	return s.access(ctx, actor, username, func(tx *store.Tx, u store.User) (string, any, error) {
		m, err := tx.MeshByName(mesh)
		if errors.Is(err, store.ErrNotFound) {
			return "", nil, fmt.Errorf("%w: %q", ErrNoMesh, mesh)
		}
		if err != nil {
			return "", nil, err
		}
		var done bool
		if on {
			done, err = tx.GrantMesh(u.ID, m.ID)
		} else {
			done, err = tx.RevokeMesh(u.ID, m.ID)
		}
		if err != nil || !done {
			return "", nil, err
		}
		action := map[bool]string{true: "user.grant", false: "user.revoke"}[on]
		return "", nil, tx.In(m.ID).Audit(actor, 0, action, u.Username, map[string]any{"mesh": m.Name})
	})
}

// access changes what a user may manage. change returns the audit action
// to record as the control plane's, or "" when it audited on its own.
func (s *Service) access(ctx context.Context, actor, username string, change func(*store.Tx, store.User) (string, any, error)) error {
	name, err := validate.Username("username", username)
	if err != nil {
		return err
	}
	return s.db.Tx(ctx, func(tx *store.Tx) error {
		u, err := tx.UserByName(name)
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNoUser, name)
		}
		if err != nil {
			return err
		}
		action, detail, err := change(tx, u)
		if err != nil || action == "" {
			return err
		}
		return tx.Audit(actor, 0, action, name, detail)
	})
}

// Grants are the names of the meshes granted to each user, by user id.
func (s *Service) Grants(ctx context.Context) (map[int64][]string, error) {
	var out map[int64][]string
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		var err error
		out, err = tx.Grants()
		return err
	})
	return out, err
}

// ChangePassword replaces the signed-in user's password after checking the
// current one, and ends all of their sessions, this one included. A wrong
// current password counts as a failed sign-in from ip (amendment A65), so a
// session somebody else got hold of is no way to guess it.
func (s *Service) ChangePassword(ctx context.Context, ip string, who Session, current, next string) error {
	if err := CheckPassword(next); err != nil {
		return err
	}
	var stored string
	if err := s.db.Tx(ctx, func(tx *store.Tx) error {
		u, err := tx.UserByID(who.UserID)
		stored = u.PasswordHash
		return err
	}); err != nil {
		return err
	}
	try, err := s.lock.Begin(ip, who.Username, s.now())
	if err != nil {
		return err
	}
	ok, err := s.hashes.verify(ctx, stored, current)
	if err == nil && !ok {
		s.failed(try, "current password", who.Username)
		return ErrWrongPassword
	}
	s.lock.TakeBack(try)
	if err != nil {
		return err
	}
	hash, err := s.hashes.hash(ctx, next)
	if err != nil {
		return err
	}
	return s.updateUser(ctx, "user:"+who.Username, who.Username, "user.passwd", func(tx *store.Tx, u store.User) error {
		if u.PasswordHash != stored {
			return ErrWrongPassword // set to another one meanwhile, which stays
		}
		return tx.SetPassword(u.ID, hash)
	})
}

// Users lists the accounts.
func (s *Service) Users(ctx context.Context) ([]store.User, error) {
	var out []store.User
	err := s.db.Tx(ctx, func(tx *store.Tx) error {
		var err error
		out, err = tx.Users()
		return err
	})
	return out, err
}

// SetPassword replaces a user's password and ends their sessions.
func (s *Service) SetPassword(ctx context.Context, actor, username, password string) error {
	if err := CheckPassword(password); err != nil {
		return err
	}
	hash, err := s.hashes.hash(ctx, password)
	if err != nil {
		return err
	}
	return s.updateUser(ctx, actor, username, "user.passwd", func(tx *store.Tx, u store.User) error {
		return tx.SetPassword(u.ID, hash)
	})
}

// ResetTOTP removes a user's authenticator (they enroll a new one at their
// next sign-in) and ends their sessions.
func (s *Service) ResetTOTP(ctx context.Context, actor, username string) error {
	return s.updateUser(ctx, actor, username, "user.reset_totp", func(tx *store.Tx, u store.User) error {
		return tx.SetTOTP(u.ID, nil, false)
	})
}

// SetDisabled disables or enables a user; disabling ends their sessions.
// The last enabled admin stays enabled.
func (s *Service) SetDisabled(ctx context.Context, actor, username string, disabled bool) error {
	action := "user.enable"
	if disabled {
		action = "user.disable"
	}
	return s.updateUser(ctx, actor, username, action, func(tx *store.Tx, u store.User) error {
		if disabled && u.Admin && !u.Disabled {
			if err := keepAdmin(tx); err != nil {
				return err
			}
		}
		return tx.SetUserDisabled(u.ID, disabled)
	})
}

func (s *Service) updateUser(ctx context.Context, actor, username, action string, change func(*store.Tx, store.User) error) error {
	name, err := validate.Username("username", username)
	if err != nil {
		return err
	}
	return s.db.Tx(ctx, func(tx *store.Tx) error {
		u, err := tx.UserByName(name)
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: %q", ErrNoUser, name)
		}
		if err != nil {
			return err
		}
		if err := change(tx, u); err != nil {
			return err
		}
		if err := tx.DeleteUserSessions(u.ID); err != nil {
			return err
		}
		return tx.Audit(actor, 0, action, name, nil)
	})
}
