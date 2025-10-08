package main

type (
	Product struct {
		ID    int `grom:"primaryKey;sutoIncrement"`
		Name  string
		Price int
	}

	Config struct {
		Username string `json:"username"`
		Password string `json:"password"`
		DBName   string `json:"dbname"`
	}
)
