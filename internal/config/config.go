package config

import (
	"encoding/json"
	"fmt"
	"os"
)

var home_path, _ = os.UserHomeDir()

var filepath = "/.gatorconfig.json"

type Config struct {
	DbURL            string `json:"db_url"`
	CurrentUserName  string `json:"current_user_name"`
	ConnectionString string `json:"connection_string"`
}

func ReadConfig() (Config, error) {
	bytes, er := os.ReadFile(home_path + filepath)
	if er != nil {
		print(er.Error())
		return Config{}, er
	}

	config := Config{}

	er = json.Unmarshal(bytes, &config)
	if er != nil {
		return Config{}, er
	}

	return config, nil
}

func (c Config) SetUserConfig(username string) error {
	c.CurrentUserName = username

	er := os.WriteFile(
		home_path+"/.gatorconfig.json",
		fmt.Appendf([]byte{}, `{
	"db_url": "%s", 
	"current_user_name": "%s",
	"connection_string": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}`, c.DbURL, c.CurrentUserName),
		0)

	if er != nil {
		return er
	}

	return nil
}
