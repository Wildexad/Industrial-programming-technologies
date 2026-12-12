package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestClip — табличные тесты с t.Run для граничных случаев
func TestClip(t *testing.T) {
	cases := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{"пустая строка", "", 5, ""},
		{"max=0", "abc", 0, ""},
		{"max<0", "abc", -5, ""},
		{"max == len(s)", "abc", 3, "abc"},
		{"max > len(s)", "ab", 10, "ab"},
		{"обрезка", "hello world", 5, "hello"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Clip(c.s, c.max)
			assert.Equal(t, c.want, got)
		})
	}
}

// TestClip_WithRequire — проверка через require (остановка при первой ошибке)
func TestClip_WithRequire(t *testing.T) {
	got := Clip("test", 2)
	require.Equal(t, "te", got)

	got = Clip("", 0)
	require.Equal(t, "", got)
}
