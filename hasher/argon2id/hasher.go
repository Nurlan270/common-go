package argon2id

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

type Hasher struct {
	params *argon2id.Params
	sem    chan struct{}
}

func NewHasher(opt ...Option) *Hasher {
	opts := buildDefaultOptions()

	for _, o := range opt {
		o(&opts)
	}

	var sem chan struct{}
	if opts.SemCap == 0 { // semaphore disabled
		sem = nil
	} else {
		sem = make(chan struct{}, opts.SemCap)
	}

	return &Hasher{
		params: &argon2id.Params{
			Memory:      opts.Memory,
			Iterations:  opts.Iterations,
			Parallelism: opts.Parallelism,
			SaltLength:  opts.SaltLength,
			KeyLength:   opts.KeyLength,
		},
		sem: sem,
	}
}

func (h *Hasher) Hash(v string) (string, error) {
	defer h.acquireSem()()

	hash, err := argon2id.CreateHash(v, h.params)
	if err != nil {
		return "", fmt.Errorf("hasher: argon2id: failed to create hash: %w", err)
	}

	return hash, nil
}

func (h *Hasher) Verify(v, hash string) (bool, error) {
	defer h.acquireSem()()

	match, err := argon2id.ComparePasswordAndHash(v, hash)
	if err != nil {
		return false, fmt.Errorf("hasher: argon2id: failed to verify value against hash: %w", err)
	}

	return match, nil
}

// acquireSem first checks whether semaphore is enabled, then if it's enabled it will try to acquire it
// if it is not acquirable yet, it will wait for it to become free and will acquire it.
func (h *Hasher) acquireSem() func() {
	if h.sem == nil {
		return func() {} // no-op
	}

	h.sem <- struct{}{}

	return func() { <-h.sem }
}
