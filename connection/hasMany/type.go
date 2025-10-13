package main

type (
	Product struct {
		ID        int    `gorm:"primaryKey;autoIncrement;column:id"`
		Name      string `gorm:"column:name"`
		Price     int    `gorm:"column:price"`
		Class     string `gorm:"column:class"`
		CompanyID int    `gorm:"column:company_id"`
	}

	Company struct {
		CompanyID   int       `gorm:"primarykey;autoIncrement;column:company_id"`
		CompanyName string    `gorm:"column:company_name"`
		Product     []Product `gorm:"foreignKey:CompanyID"`
	}

	Config struct {
		Username string `json:"username"`
		Password string `json:"password"`
		DBName   string `json:"dbname"`
	}
)
