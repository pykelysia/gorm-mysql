package main

import (
	"encoding/json"
	"os"
)

func DBConfig() (config *Config, err error) {
	file, err := os.Open("../../database.json")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	encoder := json.NewDecoder(file)

	err = encoder.Decode(&config)
	if err != nil {
		return nil, err
	}
	return
}
