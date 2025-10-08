package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 数据库连接以及预处理
	config, err := DBConfig()
	if err != nil {
		panic(err)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s", config.Username, config.Password, config.DBName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	stmt := &gorm.Statement{DB: db}
	db.AutoMigrate(&Product{})

	// 添加数据
	products := []*Product{
		{Name: "book", Price: 10},
		{Name: "food", Price: 10},
		{Name: "macbook", Price: 1000},
	}
	db.Create(&products)

	var results []Product
	db.Where("price = ?", 10).Find(&results)
	fmt.Println(results)

	db.Delete(&results)
	db.Find(&results)
	fmt.Println(results)

	db.Save(&Product{
		ID:    results[0].ID,
		Name:  results[0].Name,
		Price: 900,
	})
	db.Find(&results)
	fmt.Println(results)

	db.Delete(&results)

	// 删除表单数据
	stmt.Parse(&Product{})
	delOpt := fmt.Sprintf("TRUNCATE TABLE %s;", stmt.Schema.Table)
	db.Exec(delOpt)
}
