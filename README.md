# Log Package

`log` 是一个基于 `zerolog` 封装的高性能结构化日志库。它提供了分级日志、日志轮转、对象池优化以及与 `hclog` 接口的兼容性。

## 特性

*   **高性能**: 基于 `zerolog`，零内存分配（Zero Allocation）设计。
*   **对象池**: 使用 `sync.Pool` 复用日志事件对象，进一步降低 GC 压力。
*   **日志轮转**: 集成 `lumberjack`，支持按大小、时间自动切割和保留日志文件。
*   **多输出**: 支持同时输出到控制台（Console）和文件。
*   **结构化**: 强制使用结构化日志，便于日志收集和分析。
*   **堆栈追踪**: 提供 `ErrorWithStack` 方法，方便记录错误堆栈。
*   **标准接口**: 实现了 `hclog.Logger` 接口，易于集成到其他系统中。

## 安装

```go
import "github.com/xiaowen-17/log"
```

## 配置

```go
conf := log.LogConf{
ServiceName: "my-service",
Level:       "info",
Path:        "./logs",
Console:     true,
MaxSize:     100, // MB
MaxBackups:  10,
MaxAge:      30,  // Days
}
log.Setup(conf)
```

## 使用示例

### 基本日志

```go
log.Info("Server started")
log.Infof("Listening on port %d", 8080)

log.Debug("Debugging info")
log.Warn("Warning message")
log.Error("Error occurred")
```

### 结构化日志 (推荐)

使用链式调用添加字段：

```go
log.Info().
Str("module", "auth").
Int("user_id", 123).
Msg("User logged in")
```

### 错误处理与堆栈

```go
if err != nil {
// 记录错误并附带堆栈信息
log.ErrorWithStack(err).Msg("Database connection failed")
}
```

### 上下文日志 (With/Named)

```go
// 创建带有公共字段的 Logger
reqLogger := log.Log().With("request_id", "req-123")

reqLogger.Info("Processing request") // 输出包含 request_id="req-123"

// 创建命名 Logger
dbLogger := log.Log().Named("database")
dbLogger.Info("Query executed") // 输出包含 subsystem="database"
```

### 兼容性

可以直接作为 `hclog.Logger` 使用：

```go
var logger hclog.Logger = log.GetLogger()
logger.Info("hclog style message", "key", "value")
```
