package loggergin

import (
	"github.com/gin-gonic/gin"
	"github.com/lianglong/logger"
)

// Config 中间件配置
type Config struct {
	Logger         logger.Logger
	SkipPaths      []string
	ExtractUserID  func(c *gin.Context) string
	ExtractTraceID func(c *gin.Context) string
	CustomFields   func(c *gin.Context) map[string]interface{}
}

// New 创建 Gin 日志中间件
func New(baseLogger logger.Logger) gin.HandlerFunc {
	return NewWithConfig(Config{
		Logger: baseLogger,
	})
}

// NewWithConfig 创建 Gin 日志中间件（自定义配置）
func NewWithConfig(cfg Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 跳过指定路径
		path := c.Request.URL.Path
		for _, skip := range cfg.SkipPaths {
			if path == skip {
				c.Next()
				return
			}
		}

		ctx := c.Request.Context()

		// 1. 提取 request_id（兼容常见的 requestid 中间件）
		if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
			ctx = logger.WithRequestID(ctx, requestID)
		} else if requestID := c.GetString("RequestID"); requestID != "" {
			ctx = logger.WithRequestID(ctx, requestID)
		}

		// 2. 提取 user_id
		if cfg.ExtractUserID != nil {
			if userID := cfg.ExtractUserID(c); userID != "" {
				ctx = logger.WithUserID(ctx, userID)
			}
		}

		// 3. 提取 trace_id
		if cfg.ExtractTraceID != nil {
			if traceID := cfg.ExtractTraceID(c); traceID != "" {
				ctx = logger.WithTraceID(ctx, traceID)
			}
		}

		// 4. 创建带字段的 logger
		contextLogger := cfg.Logger.WithContext(ctx)

		// 5. 添加自定义字段
		if cfg.CustomFields != nil {
			if fields := cfg.CustomFields(c); len(fields) > 0 {
				contextLogger = contextLogger.WithFields(fields)
			}
		}

		// 6. 将 logger 存入 context
		ctx = logger.WithLogger(ctx, contextLogger)

		// 7. 更新 request context
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// FromContext 从 Gin Context 获取 logger
func FromContext(c *gin.Context) logger.Logger {
	return logger.FromContext(c.Request.Context())
}

// GetLogger 从 Gin Context 获取 logger（别名）
func GetLogger(c *gin.Context) logger.Logger {
	return FromContext(c)
}
