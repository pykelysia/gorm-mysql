package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 数据库连接以及预处理
	dbConfig, err := DBConfig()
	if err != nil {
		panic(err)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s", dbConfig.Username, dbConfig.Password, dbConfig.DBName)
	db, err := gorm.Open(mysql.Open(dsn))
	stmt := &gorm.Statement{DB: db}
	db.AutoMigrate(&Company{})
	db.AutoMigrate(&Product{})

	// 添加数据并打印
	companys := []*Company{
		{CompanyName: "NONE"},
		{CompanyName: "Apple"},
	}
	db.Create(&companys)
	comResults := []Company{}
	db.Find(&comResults)
	fmt.Println(comResults)

	products := []*Product{
		{Name: "book", Price: 10, Class: "books", Company: comResults[0]},
		{Name: "food", Price: 10, Class: "needs", Company: comResults[0]},
		{Name: "macbook", Price: 1000, Class: "PC", Company: comResults[1]},
		{Name: "wine", Price: 50, Class: "needs", Company: comResults[0]},
	}
	db.Create(&products)
	proResults := []Product{}
	db.Find(&proResults)
	fmt.Println(proResults)

	// 获取联合后的表单数据并打印
	var results []Product
	db.Preload("Company").Find(&results)
	fmt.Println(results)

	// 删除表单数据
	stmt.Parse(&Product{})
	delOpt := fmt.Sprintf("DROP TABLE %s", stmt.Schema.Table)
	stmt.Parse(&Company{})
	delOpt = fmt.Sprintf("%s, %s;", delOpt, stmt.Schema.Table)
	db.Exec(delOpt)
}
