package config

import (
	"log"

	"github.com/spf13/viper"
)

// Struct untuk menyimpan semua konfigurasi aplikasi
type Config struct {
	AppPort    string `mapstructure:"APP_PORT"`
	JWTSecret  string `mapstructure:"JWT_SECRET"`
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
}

// LoadConfig membaca konfigurasi dari file .env
func LoadConfig() (config Config, err error) {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	// Otomatis membaca environment variables (jika ada)
	viper.AutomaticEnv()

	if err = viper.ReadInConfig(); err != nil {
		log.Println("Could not read .env file, falling back to env vars")
	}

	// Unmarshal (memasukkan) semua nilai ke struct Config
	err = viper.Unmarshal(&config)
	return
}