package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateUser(t *testing.T) {
	require.NoError(t, ValidateUser("login123", "Pass123!"))
	require.NoError(t, ValidateUser("login123", "Пароль1!"))

	for _, login := range []string{"short", "логин123", "bad_name"} {
		require.ErrorIs(t, ValidateUser(login, "Pass123!"), ErrLogin)
	}
	for _, password := range []string{"Aa1!", "password1!", "PASSWORD1!", "Password!", "Password1", "Aa1!" + strings.Repeat("x", 69)} {
		require.ErrorIs(t, ValidateUser("login123", password), ErrPassword)
	}
}
