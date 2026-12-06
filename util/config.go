package util

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Microservice Microservice `mapstructure:"microservice"`
	Database     Database     `mapstructure:"database"`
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
