package config

import (
	"fmt"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	RedisAddr string
	Secret    string
	Addr      string
	DSN       string
	Level     zap.AtomicLevel
}

// 连接和监听地址只在启动时读取，避免运行中替换依赖。
func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigFile("config.yaml")
	v.SetDefault("log.level", "info")
	for key, env := range map[string]string{"redis.addr": "REDIS_ADDR", "jwt.secret": "JWT_SECRET", "server.addr": "FORUM_ADDR", "mysql.dsn": "FORUM_DSN", "log.level": "LOG_LEVEL"} {
		if err := v.BindEnv(key, env); err != nil {
			return nil, err
		}
	}
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取 config.yaml 失败")
	}
	cfg := &Config{Addr: v.GetString("server.addr"), DSN: v.GetString("mysql.dsn"), Level: zap.NewAtomicLevel()}
	cfg.RedisAddr = v.GetString("redis.addr")
	cfg.Secret = v.GetString("jwt.secret")
	if cfg.RedisAddr == "" || len(cfg.Secret) < 32 {
		return nil, fmt.Errorf("请设置 REDIS_ADDR 和至少 32 字节的 JWT_SECRET")
	}
	if cfg.DSN == "" || cfg.Addr == "" {
		return nil, fmt.Errorf("请检查 FORUM_DSN 和监听地址")
	}
	if err := cfg.Level.UnmarshalText([]byte(v.GetString("log.level"))); err != nil {
		return nil, err
	}
	// 只有回调读取 Viper，业务请求只读取线程安全的 AtomicLevel。
	v.OnConfigChange(func(_ fsnotify.Event) {
		var level zapcore.Level
		if err := level.UnmarshalText([]byte(v.GetString("log.level"))); err != nil {
			zap.L().Warn("无效的日志级别，沿用原级别")
			return
		}
		cfg.Level.SetLevel(level)
		zap.L().Info("log.level.changed", zap.String("level", level.String()))
	})
	v.WatchConfig()
	return cfg, nil
}
