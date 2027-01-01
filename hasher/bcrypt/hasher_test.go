package bcrypt

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHasher_Verify(t *testing.T) {
	h := NewHasher()

	t.Run("it should verify correct hash as matched", func(t *testing.T) {
		str := "some string that will be hashed"

		hash, err := h.Hash(str)
		t.Log(hash)

		require.NoError(t, err)

		matched, err := h.Verify(str, hash)

		require.NoError(t, err)
		require.Truef(t, matched, "hash should match")
	})

	t.Run("it should verify incorrect hash as not matched", func(t *testing.T) {
		str := "some string that will be hashed"
		hash := "$2a$10$IBQChfK4DW8S.JnuIZHCHuqc5kDpAPLifeH0WV0Dk6IWpbDgY3Fne"

		matched, err := h.Verify(str, hash)

		require.NoError(t, err)
		require.Falsef(t, matched, "hash should not match")
	})
}
