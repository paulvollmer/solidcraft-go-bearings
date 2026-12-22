package ballbearings

import "testing"

func applyOptions(opts ...Option) options {
	cfg := options{}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

func TestWithBalls(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name     string
		opts     []Option
		expected bool
	}{
		{
			name:     "default",
			expected: false,
		},
		{
			name:     "enabled",
			opts:     []Option{WithBalls(true)},
			expected: true,
		},
		{
			name:     "disabled",
			opts:     []Option{WithBalls(false)},
			expected: false,
		},
		{
			name:     "later false wins",
			opts:     []Option{WithBalls(true), WithBalls(false)},
			expected: false,
		},
		{
			name:     "later true wins",
			opts:     []Option{WithBalls(false), WithBalls(true)},
			expected: true,
		},
	}

	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()

			result := applyOptions(testcase.opts...)
			if result.balls != testcase.expected {
				t.Errorf("balls = %v, expected %v", result.balls, testcase.expected)
			}
		})
	}
}
