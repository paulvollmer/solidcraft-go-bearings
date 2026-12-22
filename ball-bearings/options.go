package ballbearings

// Option changes how BearingGeneric builds a bearing.
type Option func(*options)

type options struct {
	balls   bool
	chamfer bool
}

func newOptions(opts ...Option) options {
	cfg := options{chamfer: true}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// WithBalls includes the ball spheres when enabled.
// Balls are omitted unless this option is passed with true.
func WithBalls(enabled bool) Option {
	return func(o *options) {
		o.balls = enabled
	}
}

// WithChamfer cuts the ring bevel when enabled.
// The bevel is cut unless this option is passed with false.
func WithChamfer(enabled bool) Option {
	return func(o *options) {
		o.chamfer = enabled
	}
}
