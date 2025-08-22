package config

import (
	"log"
	"sync"

	"github.com/spf13/viper"
)

type serverConfig struct {
	Port         string
	Host         string
	ReadTimeout  int //in seconds
	WriteTimeout int //in seconds
	IdleTimeout  int //in seconds
}

type dbConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type jwtConfig struct {
	Secret string
	Expiry int // in seconds
}

type Config struct {
	Server     serverConfig
	DB         dbConfig
	JWT        jwtConfig
	ReqTimeout RequestTimeoutConfig
	Logger     LoggerConfig
	Redis      RedisConfig
}

type RedisConfig struct {
	Addr string
}
type RequestTimeoutConfig struct {
	Timeout int // in seconds
}

type LoggerConfig struct {
	Level       string
	PrintCaller bool
}

var (
	Env  *Config
	once sync.Once
)

// Load initializes the config
func Load() error {
	once.Do(func() {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./configs/")
		{
			// default
			viper.SetDefault("server.port", "8080")
			viper.SetDefault("JWT.Secret", "some-secret-key")
			viper.SetDefault("server.read_timeout", 10)
			viper.SetDefault("server.write_timeout", 10)
			viper.SetDefault("server.idle_timeout", 10)
		}
		viper.AutomaticEnv()
		if err := viper.ReadInConfig(); err != nil {
			log.Printf("Config file not found, using env vars only: %v", err)
		}

		Env = &Config{
			Server: serverConfig{
				Port:         viper.GetString("server.port"),
				Host:         viper.GetString("server.host"),
				ReadTimeout:  viper.GetInt("server.read_timeout"),
				WriteTimeout: viper.GetInt("server.write_timeout"),
				IdleTimeout:  viper.GetInt("server.idle_timeout"),
			},
			DB: dbConfig{
				Host:     viper.GetString("db.host"),
				Port:     viper.GetString("db.port"),
				User:     viper.GetString("db.user"),
				Password: viper.GetString("db.password"),
				Name:     viper.GetString("db.name"),
			},
			JWT: jwtConfig{
				Secret: viper.GetString("jwt.secret"),
				Expiry: viper.GetInt("jwt.expiry"),
			},
			ReqTimeout: RequestTimeoutConfig{
				Timeout: viper.GetInt("reqTimeout.timeout"),
			},
			Logger: LoggerConfig{
				Level:       viper.GetString("logger.level"),
				PrintCaller: viper.GetBool("logger.print_caller"),
			},
			Redis: RedisConfig{Addr: viper.GetString("redis.addr")},
		}
	})
	return nil
}
