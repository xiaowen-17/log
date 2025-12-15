package log

import (
	"fmt"
	"io"
	slog "log"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/hashicorp/go-hclog"
	"github.com/natefinch/lumberjack"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"github.com/spf13/cast"
)

var (
	logger    *Logger
	once      sync.Once
	eventPool = &sync.Pool{
		New: func() interface{} {
			// 记录对象池未命中（需要创建新对象）
			poolStats.Lock()
			poolStats.misses++
			poolStats.Unlock()
			return &Event{}
		},
	}
)

type LogLevel string

const (
	TraceLv LogLevel = "trace"
	DebugLv LogLevel = "debug"
	InfoLv  LogLevel = "info"
	WarnLv  LogLevel = "warn"
	ErrorLv LogLevel = "error"
	FatalLv LogLevel = "fatal"
	PanicLv LogLevel = "panic"
)

var parseLvl = map[string]LogLevel{
	"trace": TraceLv,
	"debug": DebugLv,
	"info":  InfoLv,
	"warn":  WarnLv,
	"error": ErrorLv,
	"fatal": FatalLv,
	"panic": PanicLv,
}

type ILogger interface {
	Tracef(format string, args ...any)
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
	Panicf(format string, args ...any)
}

type Logger struct {
	logger zerolog.Logger
	*logOptions
	impliedArgs []any  // 存储 With() 添加的键值对
	name        string // 存储 Named() 设置的名称
}

func (l Logger) ImpliedArgs() []any {
	return l.impliedArgs
}

func (l Logger) Name() string {
	return l.name
}

func (l Logger) GetLevel() hclog.Level {
	switch l.logOptions.level {
	case TraceLv:
		return hclog.Trace
	case DebugLv:
		return hclog.Debug
	case InfoLv:
		return hclog.Info
	case WarnLv:
		return hclog.Warn
	case ErrorLv, FatalLv, PanicLv: // 将 Fatal/Panic 映射到 Error
		return hclog.Error
	default:
		return hclog.Info // 默认值
	}
}

func Setup(c LogConf) {
	once.Do(func() {
		logger = &Logger{
			name:       c.ServiceName,
			logOptions: new(logOptions),
		}
		logger.apply(c)
		level, _ := zerolog.ParseLevel(string(logger.level))

		zerolog.TimeFieldFormat = logger.timeFormat
		zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
		zerolog.CallerMarshalFunc = callerMarshal()
		fileTime := time.Now().Format("2006-01-02.15")
		filename := fmt.Sprintf(path.Join(logger.path, fmt.Sprintf("%s/%s.log", logger.service, fileTime)))
		var writer io.Writer
		fileWriter := &lumberjack.Logger{
			Filename:   filename,
			MaxSize:    logger.maxSize, // megabytes
			MaxBackups: logger.maxBackups,
			MaxAge:     logger.maxAge, //days
			LocalTime:  true,
			Compress:   true,
		}

		writer = fileWriter
		var consoleWriter ConsoleWriter
		if logger.console {
			if logger.noColor {
				consoleWriter = NewConsoleWriter(EnableConsoleWriter(), WithNoColor())
			} else {
				consoleWriter = NewConsoleWriter(EnableConsoleWriter())
			}

			writer = zerolog.MultiLevelWriter(&consoleWriter, fileWriter)
		}
		logger.logger = log.Output(writer).With().Caller().Logger().Level(level)
	})
}

func callerMarshal() func(pc uintptr, file string, line int) string {
	return func(pc uintptr, file string, line int) string {
		idx := strings.LastIndex(file, logger.callerFilter)
		if idx != -1 {
			return file[idx+len(logger.callerFilter):] + ":" + cast.ToString(line)
		}
		return file + ":" + cast.ToString(line)
	}
}

func ParseLevel(lvl string) LogLevel {
	if lv, found := parseLvl[strings.ToLower(lvl)]; found {
		return lv
	}
	return DebugLv
}

// getEvent 从对象池获取Event对象
func getEvent(eventFunc func() *zerolog.Event, service string) *Event {
	e := eventPool.Get().(*Event)
	// 记录池命中（复用了现有对象）
	poolStats.Lock()
	poolStats.hits++
	poolStats.Unlock()

	e.event = eventFunc()
	e.service = service
	return e
}

// 公共方法：创建日志事件并输出
func (l Logger) logEvent(eventFunc func() *zerolog.Event, format string, args ...any) {
	event := getEvent(eventFunc, l.service)
	event.CallerSkipFrame(3).Msgf(format, args...)
}

// 公共方法：创建日志事件（链式调用）
func (l Logger) createEvent(eventFunc func() *zerolog.Event) *Event {
	return getEvent(eventFunc, l.service)
}

func (l Logger) Tracef(format string, args ...any) {
	l.logEvent(l.logger.Trace, format, args...)
}

func (l Logger) Debugf(format string, args ...any) {
	l.logEvent(l.logger.Debug, format, args...)
}

func (l Logger) Infof(format string, args ...any) {
	l.logEvent(l.logger.Info, format, args...)
}

func (l Logger) Warnf(format string, args ...any) {
	l.logEvent(l.logger.Warn, format, args...)
}

func (l Logger) Errorf(format string, args ...any) {
	l.logEvent(l.logger.Error, format, args...)
}

func (l Logger) Fatalf(format string, args ...any) {
	l.logEvent(l.logger.Fatal, format, args...)
}

func (l Logger) Panicf(format string, args ...any) {
	l.logEvent(l.logger.Panic, format, args...)
}

func Tracef(format string, args ...any) {
	logger.Tracef(format, args...)
}

func Trace() *Event {
	return logger.createEvent(logger.logger.Trace)
}

func Debugf(format string, args ...any) {
	logger.Debugf(format, args...)
}

// Sdumpf 打印结构体或其他数据结构的调试信息。
func Sdumpf(format string, args ...any) {
	logger.Debugf(fmt.Sprintf(format, spew.Sdump(args...)))
}

func Debug() *Event {
	return logger.createEvent(logger.logger.Debug)
}

func Infof(format string, args ...any) {
	logger.Infof(format, args...)
}

func Info() *Event {
	return logger.createEvent(logger.logger.Info)
}

func Warnf(format string, args ...any) {
	logger.Warnf(format, args...)
}

func Warn() *Event {
	return logger.createEvent(logger.logger.Warn)
}

func Errorf(format string, args ...any) {
	logger.Errorf(format, args...)
}

func Error() *Event {
	return logger.createEvent(logger.logger.Error)
}

func Fatalf(format string, args ...any) {
	logger.Fatalf(format, args...)
}

func Fatal() *Event {
	return logger.createEvent(logger.logger.Fatal)
}

func Panicf(format string, args ...any) {
	logger.Panicf(format, args...)
}

func Panic() *Event {
	return logger.createEvent(logger.logger.Panic)
}

func Level() LogLevel {
	return logger.level
}

// Logger 实现 hclog.Logger 接口
var _ hclog.Logger = &Logger{}

// 适配 hclog.Logger 的方法
// ------------------------------------------------------------

// Log 实现 hclog.Logger 的核心方法
func (l Logger) Log(level hclog.Level, msg string, args ...any) {
	event := l.getEvent(level)
	if event == nil {
		return
	}

	// 处理键值对参数
	for i := 0; i < len(args); i += 2 {
		if i+1 >= len(args) {
			event.Any("_extra", args[i])
			break
		}
		key, ok := args[i].(string)
		if !ok {
			key = fmt.Sprintf("%v", args[i])
		}
		event.Any(key, args[i+1])
	}

	event.CallerSkipFrame(3).Msg(msg)
}

// 工具函数：根据 hclog 级别获取 zerolog 事件
func (l Logger) getEvent(level hclog.Level) *Event {
	switch level {
	case hclog.Trace:
		return l.createEvent(l.logger.Trace)
	case hclog.Debug:
		return l.createEvent(l.logger.Debug)
	case hclog.Info:
		return l.createEvent(l.logger.Info)
	case hclog.Warn:
		return l.createEvent(l.logger.Warn)
	case hclog.Error:
		return l.createEvent(l.logger.Error)
	default:
		return l.createEvent(l.logger.Info) // Fallback
	}
}

func (l Logger) Trace(msg string, args ...any) {
	l.Log(hclog.Trace, msg, args...)
}

func (l Logger) Debug(msg string, args ...any) {
	l.Log(hclog.Debug, msg, args...)
}

func (l Logger) Info(msg string, args ...any) {
	l.Log(hclog.Info, msg, args...)
}

func (l Logger) Warn(msg string, args ...any) {
	l.Log(hclog.Warn, msg, args...)
}

func (l Logger) Error(msg string, args ...any) {
	l.Log(hclog.Error, msg, args...)
}

func (l Logger) With(args ...any) hclog.Logger {
	newLogger := l.clone()

	// 记录隐含参数
	newLogger.impliedArgs = append(newLogger.impliedArgs, args...)

	// 更新 log 上下文
	newLogger.logger = l.logger.With().Fields(getFields(args...)).Logger()
	return newLogger
}

func (l Logger) Named(name string) hclog.Logger {
	newLogger := l.clone()

	// 更新名称
	if newLogger.name != "" {
		newLogger.name = fmt.Sprintf("%s.%s", newLogger.name, name)
	} else {
		newLogger.name = name
	}

	// 添加子系统字段
	newLogger.logger = newLogger.logger.With().Str("subsystem", newLogger.name).Logger()
	return newLogger
}

func (l Logger) ResetNamed(name string) hclog.Logger {
	newLogger := l.clone()
	newLogger.name = name // 直接重置名称
	newLogger.logger = newLogger.logger.With().Str("subsystem", name).Logger()
	return newLogger
}

// 转换键值对为 zerolog 字段
func getFields(args ...any) map[string]any {
	fields := make(map[string]any)
	for i := 0; i < len(args); i += 2 {
		if i+1 >= len(args) {
			fields["_extra"] = args[i]
			break
		}
		key, ok := args[i].(string)
		if !ok {
			key = fmt.Sprintf("%v", args[i])
		}
		fields[key] = args[i+1]
	}
	return fields
}

// 实现其他必要接口方法
// ------------------------------------------------------------

func (l Logger) IsTrace() bool {
	return Level() == TraceLv
}

func (l Logger) IsDebug() bool {
	return Level() == DebugLv
}

func (l Logger) IsInfo() bool {
	return Level() == InfoLv
}

func (l Logger) IsWarn() bool {
	return Level() == WarnLv
}

func (l Logger) IsError() bool {
	return Level() == ErrorLv
}

func (l Logger) SetLevel(level hclog.Level) {
	l.logOptions.level = LogLevel(level.String())
	l.logger = l.logger.Level(parseZerologLevel(level))
}

func parseZerologLevel(lvl hclog.Level) zerolog.Level {
	switch lvl {
	case hclog.Trace:
		return zerolog.TraceLevel
	case hclog.Debug:
		return zerolog.DebugLevel
	case hclog.Info:
		return zerolog.InfoLevel
	case hclog.Warn:
		return zerolog.WarnLevel
	case hclog.Error:
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}

func (l Logger) StandardLogger(opts *hclog.StandardLoggerOptions) *slog.Logger {
	return slog.New(l.StandardWriter(opts), "", 0)
}

func (l Logger) StandardWriter(opts *hclog.StandardLoggerOptions) io.Writer {
	return l.logger
}

// 克隆 Logger 实例（用于 With/Named 方法）
func (l Logger) clone() *Logger {
	return &Logger{
		logger:      l.logger,
		logOptions:  l.logOptions,                      // 共享配置
		impliedArgs: append([]any{}, l.impliedArgs...), // 深拷贝
		name:        l.name,
	}
}

func Log() *Logger {
	return logger
}

// GetLogger 安全获取logger实例，如果未初始化则使用默认配置初始化
func GetLogger() *Logger {
	if logger == nil {
		Setup(LogConf{
			ServiceName: "default",
			Console:     true,
			Level:       "info",
			Path:        "logs",
			TimeFormat:  defaultTimeFormat,
		})
	}
	return logger
}

// ReloadConfig 重新加载配置（慎用，会重新初始化整个logger）
func ReloadConfig(c LogConf) {
	logger = nil
	once = sync.Once{}
	Setup(c)
}

// ErrorWithStack 记录错误日志并包含堆栈信息
func ErrorWithStack(err error) *Event {
	return Error().Err(err).Stack()
}

// ErrorWithStackf 格式化错误消息并记录堆栈信息
func ErrorWithStackf(format string, args ...any) {
	Error().Stack().Msgf(format, args...)
}
