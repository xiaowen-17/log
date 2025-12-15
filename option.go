package log

import (
	"io"
)

const (
	defaultTimeFormat = "2006/01/02 15:04:05"
)

type LogOption func(options *logOptions)

type logOptions struct {
	maxSize      int // mb
	maxBackups   int
	maxAge       int // day
	console      bool
	gzipEnabled  bool
	level        LogLevel
	writer       io.Writer
	timeFormat   string
	service      string
	path         string
	callerFilter string
	noColor      bool
}

func (o *logOptions) apply(c LogConf) {

	var opts []LogOption

	if c.MaxSize > 0 {
		opts = append(opts, WithMaxSize(c.MaxSize))
	}

	if c.MaxBackups > 0 {
		opts = append(opts, WithMaxBackups(c.MaxBackups))
	}

	if c.MaxAge > 0 {
		opts = append(opts, WithMaxAge(c.MaxAge))
	}

	if c.Console {
		opts = append(opts, WithConsole())
	}

	if c.Level != "" {
		opts = append(opts, WithLogLevel(c.Level))
	}

	if c.TimeFormat != "" {
		opts = append(opts, WithTimeFormat(c.TimeFormat))
	}

	if c.ServiceName != "" {
		opts = append(opts, WithService(c.ServiceName))
	}

	if c.Path != "" {
		opts = append(opts, WithPath(c.Path))
	}

	if c.CallerFilter != "" {
		opts = append(opts, WithCallerFilter(c.CallerFilter))
	}

	if c.NoColor {
		opts = append(opts, WithLogOptNoColor())
	}

	for _, opt := range opts {
		opt(o)
	}
}

func WithLogOptNoColor() LogOption {
	return func(opts *logOptions) {
		opts.noColor = true
	}
}

func WithMaxAge(days int) LogOption {
	return func(opts *logOptions) {
		opts.maxAge = days
	}
}

// WithGzip todo 实现gzip压缩
func WithGzip() LogOption {
	return func(opts *logOptions) {
		opts.gzipEnabled = true
	}
}

func WithMaxBackups(count int) LogOption {
	return func(opts *logOptions) {
		opts.maxBackups = count
	}
}

func WithMaxSize(size int) LogOption {
	return func(opts *logOptions) {
		opts.maxSize = size
	}
}

func WithConsole() LogOption {
	return func(opts *logOptions) {
		opts.console = true
	}
}

func WithLogLevel(level string) LogOption {
	return func(opts *logOptions) {
		opts.level = ParseLevel(level)
	}
}

func WithWriter(writer io.Writer) LogOption {
	return func(opts *logOptions) {
		opts.writer = writer
	}
}

func WithTimeFormat(timeFormat string) LogOption {
	return func(opts *logOptions) {
		opts.timeFormat = timeFormat
	}
}

func WithService(svc string) LogOption {
	return func(opts *logOptions) {
		opts.service = svc
	}
}

func WithPath(path string) LogOption {
	return func(opts *logOptions) {
		opts.path = path
	}
}

func WithCallerFilter(prefix string) LogOption {
	return func(opts *logOptions) {
		opts.callerFilter = prefix
	}
}
