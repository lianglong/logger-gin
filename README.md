
# logger-gin

Gin 框架的日志中间件，基于 [github.com/lianglong/logger](https://github.com/lianglong/logger)。

## 安装

```bash
go get github.com/lianglong/logger-gin
go get github.com/lianglong/logger
go get github.com/lianglong/logger-zap  # 或其他驱动
```

## 快速开始

```go
package main

import (
    "os"
    "github.com/gin-gonic/gin"
    "github.com/lianglong/logger"
    _ "github.com/lianglong/logger-zap"
    loggergin "github.com/lianglong/logger-gin"
)

func main() {
    r := gin.Default()

    log := logger.MustNew("zap", logger.Config{
        Level:  logger.InfoLevel,
        Output: os.Stdout,
    })
    defer log.Sync()

    r.Use(loggergin.New(log))

    r.GET("/", func(c *gin.Context) {
        log := loggergin.FromContext(c)
        log.Info("hello")
        c.JSON(200, gin.H{"message": "ok"})
    })

    r.Run(":8080")
}