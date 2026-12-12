package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubRepo — тест-дабл репозитория (изоляция от реальной БД)
type stubRepo struct {
	users map[string]User
}

func (r stubRepo) ByEmail(email string) (User, error) {
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// TestService_FindIDByEmail — тестирование сервиса с даблом репозитория
func TestService_FindIDByEmail(t *testing.T) {
	users := map[string]User{
		"admin@example.com": {ID: 1, Email: "admin@example.com"},
		"user@example.com":  {ID: 2, Email: "user@example.com"},
	}

	repo := stubRepo{users: users}
	s := New(repo)

	// ケース 1: пользователь найден
	id, err := s.FindIDByEmail("admin@example.com")
	require.NoError(t, err)
	assert.Equal(t, int64(1), id)

	// ケース 2: пользователь не найден
	_, err = s.FindIDByEmail("nonexistent@example.com")
	assert.ErrorIs(t, err, ErrNotFound)
}
