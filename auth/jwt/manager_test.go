package jwt

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewTokenManager(t *testing.T) {
	t.Run("it should return an error if secret is not provided", func(t *testing.T) {
		_, err := NewTokenManager(Config{})

		require.Error(t, err)
		require.ErrorIs(t, err, ErrMissingSecret)
	})
}

func TestTokenManager_GenerateToken(t *testing.T) {
	t.Run("it should generate an access token with passed claims", func(t *testing.T) {
		m, err := NewTokenManager(Config{
			Secret: "test-secret", // set explicitly to not return any error
		})

		require.NoError(t, err)

		claims := Claims{"foo": "bar"}

		tp, err := m.Generate(claims)

		require.NoError(t, err)

		parsedClaims, err := m.Parse(tp.AccessToken.Value)

		require.NoError(t, err)
		require.Containsf(t, parsedClaims, "foo", "Should have the claim 'foo'")
	})

	t.Run(
		"it should generate access token with following default claims: nbf, iss, iat, exp",
		func(t *testing.T) {
			m, err := NewTokenManager(Config{
				Secret: "test-secret", // set explicitly to not return any error
			})

			require.NoError(t, err)

			tp, err := m.Generate() // no custom claim was passed

			require.NoError(t, err)

			parsedClaims, err := m.Parse(tp.AccessToken.Value)

			require.NoError(t, err)

			// default claims that must exist: "exp", "nbf", "iat", "iss"
			require.Contains(t, parsedClaims, "exp", "Should have the default claim 'exp'")
			require.Contains(t, parsedClaims, "nbf", "Should have the default claim 'nbf'")
			require.Contains(t, parsedClaims, "iat", "Should have the default claim 'iat'")
			require.Contains(t, parsedClaims, "iss", "Should have the default claim 'iss'")
		},
	)
}
