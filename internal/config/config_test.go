// Package config 测试配置
package config

// TestConfig 返回测试用配置
func TestConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         8080,
			Addr:         "0.0.0.0",
			ReadTimeout:  10,
			WriteTimeout: 10,
		},
		Database: DatabaseConfig{
			Driver:          "mysql",
			DSN:             "root:password@tcp(localhost:3306)/feedvideo_test?charset=utf8mb4&parseTime=True&loc=Local",
			MaxOpenConns:    10,
			MaxIdleConns:    2,
			ConnMaxLifetime: 5,
		},
		Redis: RedisConfig{
			Addr:     "localhost",
			Port:     6379,
			Password: "",
			DB:       1, // 使用 DB 1 进行测试，避免污染 DB 0
		},
		Logger: LoggerConfig{
			Level:      "error",
			Format:     "json",
			Output:     "stdout",
			MaxSize:    100,
			MaxBackups: 1,
			MaxAge:     1,
		},
	}
}
