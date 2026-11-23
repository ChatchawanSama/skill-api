package configurer

import (
	"log"
	"os"

	"github.com/fusic/skill-api/internal/config"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/spf13/viper"
)

func LoadConfig() *config.AppConfig {
	LoadEnvFile()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("cannot read config: %v", err)
	}

	var cfg config.AppConfig
	
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("cannot unmarshal config: %v", err)
	}
	
	v := validator.New()
	if err := v.Struct(cfg); err != nil {
		log.Fatalf("invalid config: %v", err)
	}
	return &cfg
}

func LoadEnvFile() {
	_ = godotenv.Load()
	appEnv := os.Getenv("APPENV")

	if appEnv != "local" {
		log.Println("skip loading secret.env")
		return
	}

	if err := godotenv.Load("./config/secret.env"); err != nil {
		log.Fatalf("cannot load secret.env: %v", err)
	}
}

func LoadSecret(secret *config.SecretConfig) {
	if err := envconfig.Process("", secret); err != nil {
		log.Fatalf("cannot load secret env: %v", err)
	}
}
