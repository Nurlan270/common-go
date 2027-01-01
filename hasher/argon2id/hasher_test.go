package argon2id

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHasher(t *testing.T) {
	t.Run("it should disable semaphore when zero capacity provided", func(t *testing.T) {
		h1 := NewHasher() // semaphore enabled

		require.NotNilf(t, h1.sem, "semaphore should not be nil")
		require.Equalf(t, 3, cap(h1.sem), "semaphore default capacity should be 3")

		h2 := NewHasher(WithSemCapacity(0)) // semaphore disabled

		require.Nilf(t, h2.sem, "semaphore should be nil")
	})
}

func TestHasher_Verify(t *testing.T) {
	//	Default parameters
	// Memory: 64 * 1024,
	// Iterations:  3,
	// Parallelism: 2,
	// SaltLength:  16,
	// KeyLength:   32,
	// SemCap:      3,
	h := NewHasher(
		WithMemory(16*1024), // 16 MiB
		WithIterations(1),
		WithParallelism(1),
		WithKeyLength(16),
		WithSemCapacity(0),
	)

	t.Run("it should verify correct hash as matched", func(t *testing.T) {
		str := "some string that will be hashed"

		hash, err := h.Hash(str)

		require.NoError(t, err)

		matched, err := h.Verify(str, hash)

		require.NoError(t, err)
		require.Truef(t, matched, "hash should match")
	})

	t.Run("it should verify incorrect hash as not matched", func(t *testing.T) {
		str := "some string that will be hashed"
		incorrectHash := "$argon2id$v=19$m=16384,t=1,p=1$9F/hk7JjTbwhy1/5UhH5vQ$IANAcpQCqlcAcjBIAx4Kvw"

		matched, err := h.Verify(str, incorrectHash)

		require.NoError(t, err)
		require.Falsef(t, matched, "hash should not match")
	})
}

func TestHasher_Semaphore(t *testing.T) {
	h := NewHasher(
		WithSemCapacity(2),
	)

	// Acquire both available slots.
	release1 := h.acquireSem()
	release2 := h.acquireSem()

	// Verify both slots are occupied.
	assert.Equal(t, 2, len(h.sem))

	acquired := make(chan struct{})

	// Third acquisition should block.
	go func() {
		release3 := h.acquireSem()

		close(acquired)

		release3()
	}()

	// Verify third acquisition is blocked.
	select {
	case <-acquired:
		t.Fatal("expected third acquisition to block")
	case <-time.After(100 * time.Millisecond):
		// Expected behavior.
	}

	// Release one slot.
	release1()

	// Third acquisition should now succeed.
	select {
	case <-acquired:
		// Success.
	case <-time.After(time.Second):
		t.Fatal("expected third acquisition to succeed")
	}

	release2()
}
