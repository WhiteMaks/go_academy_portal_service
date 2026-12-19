package util

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Microservice Microservice `mapstructure:"microservice"`
	Database     Database     `mapstructure:"database"`
	Logging      Logging      `mapstructure:"logging"`
}

type Logging struct {
	Level           string `mapstructure:"level"`
	ServiceName     string `mapstructure:"service_name"`
	GelfHost        string `mapstructure:"gelf_host"`
	GelfPort        int    `mapstructure:"gelf_port"`
	GelfCompression bool   `mapstructure:"gelf_compression"`
}

type Microservice struct {
	Port             int           `mapstructure:"port"`
	TokenKey         string        `mapstructure:"token_key"`
	TokenLifeTime    time.Duration `mapstructure:"token_life_time"`
	CorsAllowOrigins string        `mapstructure:"cors_allow_origins"`
}

type Database struct {
	ConnectionString string `mapstructure:"connection_string"`
}

func LoadConfig(path string) (Config, error) {
	var result = Config{}

	viper.AddConfigPath(path)
	viper.SetConfigName("config")
	viper.SetConfigType("json")

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	_ = viper.BindEnv("database.connection_string", "DATABASE_CONNECTION_STRING")
	_ = viper.BindEnv("microservice.token_key", "MICROSERVICE_TOKEN_KEY")
	_ = viper.BindEnv("microservice.port", "MICROSERVICE_PORT")
	_ = viper.BindEnv("microservice.cors_allow_origins", "MICROSERVICE_CORS_ALLOW_ORIGINS")
	_ = viper.BindEnv("logging.level", "LOG_LEVEL")
	_ = viper.BindEnv("logging.service_name", "LOG_SERVICE_NAME")
	_ = viper.BindEnv("logging.gelf_host", "LOG_GELF_HOST")
	_ = viper.BindEnv("logging.gelf_port", "LOG_GELF_PORT")
	_ = viper.BindEnv("logging.gelf_compression", "LOG_GELF_COMPRESSION")

	err := viper.ReadInConfig()
	if err != nil {
		return result, err
	}

	err = viper.Unmarshal(&result)
	if err != nil {
		return result, err
	}

	return result, nil
}
