package hasher

// Hasher is an interface for hash algorithm which can Hash and Verify value against hash.
type Hasher interface {
	//	Hash returns hashed result of passed value
	Hash(v string) (string, error)

	//	Verify verifies passed value against hash
	//	and returns true if hashes match, false otherwise
	Verify(v, hash string) (bool, error)
}
