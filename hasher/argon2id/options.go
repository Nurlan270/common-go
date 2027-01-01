package argon2id

// Option is an option used by argon2id hashing algorithm.
type Option func(*Options)

// Options used by argon2id hashing algorithm.
type Options struct {
	// The amount of memory used by the algorithm (in kibibytes).
	//	Default: 32 MiB (32 * 1024)
	Memory uint32

	// The number of iterations over the memory.
	//  Default: 3
	Iterations uint32

	// The number of threads (or lanes) used by the algorithm.
	// The Recommended value is between 1 and runtime.NumCPU().
	//	Default: 2
	Parallelism uint8

	// Length of the random salt. 16 bytes is recommended for password hashing.
	//  Default: 16
	SaltLength uint32

	// Length of the generated key. 16 bytes or more is recommended.
	//	Default: 32
	KeyLength uint32

	// Semaphore capacity. It's used to prevent memory overflow.
	// You can disable semaphore entirely by setting its value to zero.
	//	Default: 3
	SemCap uint16
}

func buildDefaultOptions() Options {
	return Options{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
		SemCap:      3,
	}
}

////////////////////////
//	Option Functions  //
////////////////////////

// WithMemory defines the amount of memory used by the algorithm (in kibibytes).
func WithMemory(mem uint32) Option {
	return func(o *Options) {
		o.Memory = mem
	}
}

// WithIterations defines the number of iterations over the memory.
func WithIterations(num uint32) Option {
	return func(o *Options) {
		o.Iterations = num
	}
}

// WithParallelism defines the number of threads (or lanes) used by the algorithm.
func WithParallelism(num uint8) Option {
	return func(o *Options) {
		o.Parallelism = num
	}
}

// WithSaltLength defines the length of the random salt.
func WithSaltLength(len uint32) Option {
	return func(o *Options) {
		o.SaltLength = len
	}
}

// WithKeyLength defines the length of the generated key.
func WithKeyLength(len uint32) Option {
	return func(o *Options) {
		o.KeyLength = len
	}
}

// WithSemCapacity defines the semaphore capacity. It can be disabled by setting it to zero.
func WithSemCapacity(cap uint16) Option {
	return func(o *Options) {
		o.SemCap = cap
	}
}
