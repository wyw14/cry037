package config

import "github.com/spf13/viper"

type Settings struct {
	Address, DatabaseURL, PhotoRoot string
	ImportLimit                     int
}

func Read() Settings {
	v := viper.New()
	v.SetEnvPrefix("STUDIO")
	v.AutomaticEnv()
	v.SetDefault("API_ADDR", ":8080")
	v.SetDefault("PHOTO_ROOT", "./runtime-photos")
	v.SetDefault("IMPORT_LIMIT", 2000)
	return Settings{v.GetString("API_ADDR"), v.GetString("DATABASE_URL"), v.GetString("PHOTO_ROOT"), v.GetInt("IMPORT_LIMIT")}
}
