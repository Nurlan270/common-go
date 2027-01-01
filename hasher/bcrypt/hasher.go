package bcrypt

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type Hasher struct {
	// cost used to generate hash, if no value was provided
	// on Hasher initialization it will equal to bcrypt.DefaultCost
	cost int
}

func NewHasher(cost ...int) *Hasher {
	var cst int

	if len(cost) > 0 {
		cst = cost[0]
	} else {
		cst = bcrypt.DefaultCost
	}

	return &Hasher{cost: cst}
}

func (h *Hasher) Hash(v string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(v), h.cost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return "", ErrValueTooLong
		}

		return "", err
	}

	return string(hash), nil
}

func (h *Hasher) Verify(v, hash string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(v))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}
