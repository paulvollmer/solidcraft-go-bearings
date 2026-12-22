package ballbearings

// Option changes how BearingGeneric builds a bearing.
type Option func(*options)

type options struct {
	balls bool
}

// WithBalls includes the ball spheres when enabled.
// Balls are omitted unless this option is passed with true.
func WithBalls(enabled bool) Option {
	return func(o *options) {
		o.balls = enabled
	}
}
