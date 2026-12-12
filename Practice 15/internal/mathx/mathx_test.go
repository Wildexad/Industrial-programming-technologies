package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSum_Table — табличные тесты (включая отрицательные числа) на чистом testing
func TestSum_Table(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 5},
		{10, -5, 5},
		{0, 0, 0},
		{-3, -7, -10},
		{100, 200, 300},
	}

	for _, c := range cases {
		got := Sum(c.a, c.b)
		if got != c.want {
			t.Fatalf("Sum(%d,%d)=%d; want %d", c.a, c.b, got, c.want)
		}
	}
}

// TestSum_Table_Testify — тот же набор через testify/assert
func TestSum_Table_Testify(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 5},
		{10, -5, 5},
		{0, 0, 0},
		{-3, -7, -10},
		{100, 200, 300},
	}

	for _, c := range cases {
		assert.Equal(t, c.want, Sum(c.a, c.b))
	}
}

// TestDivide_OkAndError — успешное деление и ошибка деления на ноль (чистый testing)
func TestDivide_OkAndError(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 5 {
		t.Errorf("Divide(10,2)=%d; want 5", got)
	}

	_, err = Divide(10, 0)
	if err == nil {
		t.Fatal("expected error for division by zero")
	}
}

// TestDivide_Testify — то же через testify (require/assert)
func TestDivide_Testify(t *testing.T) {
	got, err := Divide(10, 2)
	require.NoError(t, err)
	assert.Equal(t, 5, got)

	_, err = Divide(10, 0)
	assert.Error(t, err)
}
