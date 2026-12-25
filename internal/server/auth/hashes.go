package auth

import (
	"context"
	"fmt"
)

// maxHashes is how many password hashes run at a time (amendment A65). One
// takes 64 MiB (DefaultParams), and the memory of the hashes before it stays
// in use until the garbage collector runs. The deploy files cap the control
// plane at 256 MiB, which two at a time could reach: the kernel would then
// kill it.
const maxHashes = 1

// hasher makes and checks the password hashes, maxHashes at a time. Nothing
// calls it inside a store transaction: the store has one connection, so a
// hash there would hold up every heartbeat and page.
type hasher struct {
	params Params
	slots  chan struct{}
	// hashFn and verifyFn are HashPassword and VerifyPassword; tests watch
	// them.
	hashFn   func(password string, p Params) string
	verifyFn func(encoded, password string, want Params) (ok, rehash bool, err error)
}

func newHasher(p Params) *hasher {
	return &hasher{params: p, slots: make(chan struct{}, maxHashes), hashFn: HashPassword, verifyFn: VerifyPassword}
}

// signIn checks a sign-in's password. Anyone can send one, so while every
// slot is taken it refuses with ErrBusy at once instead of letting them queue.
// renewed is the password's new hash when the stored one was made under other
// parameters, else "".
func (h *hasher) signIn(encoded, password string) (ok bool, renewed string, err error) {
	select {
	case h.slots <- struct{}{}:
	default:
		return false, "", ErrBusy
	}
	defer h.release()
	ok, rehash, err := h.verifyFn(encoded, password, h.params)
	if err != nil || !ok || !rehash {
		return ok, "", err
	}
	return true, h.hashFn(password, h.params), nil
}

// verify checks a password outside the sign-in. It waits for a slot, and so
// does hash: only a signed-in user, the setup code's holder and the host's
// own commands reach them.
func (h *hasher) verify(ctx context.Context, encoded, password string) (bool, error) {
	if err := h.wait(ctx); err != nil {
		return false, err
	}
	defer h.release()
	ok, _, err := h.verifyFn(encoded, password, h.params)
	return ok, err
}

// hash returns a new password's hash; see verify.
func (h *hasher) hash(ctx context.Context, password string) (string, error) {
	if err := h.wait(ctx); err != nil {
		return "", err
	}
	defer h.release()
	return h.hashFn(password, h.params), nil
}

func (h *hasher) wait(ctx context.Context) error {
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for other password checks to end: %w", ctx.Err())
	}
}

func (h *hasher) release() { <-h.slots }
