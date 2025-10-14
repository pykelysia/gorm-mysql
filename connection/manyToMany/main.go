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
	products := []*Product{
		{Name: "book", Price: 10, Class: "books"},
		{Name: "food", Price: 10, Class: "needs"},
		{Name: "macbook", Price: 1000, Class: "PC"},
		{Name: "wine", Price: 50, Class: "needs"},
	}
	db.Create(&products)
	proResults := []Product{}
	db.Find(&proResults)
	fmt.Println(proResults)

	companys := []*Company{
		{CompanyName: "NONE", Product: []Product{*products[0], *products[1], *products[3]}},
		{CompanyName: "Apple", Product: []Product{*products[0], *products[2]}},
	}
	db.Create(&companys)
	comResults := []Company{}
	db.Find(&comResults)
	fmt.Println(comResults)

	// 获取联合后的表单数据并打印
	var results []Company
	db.Preload("Product").Find(&results)
	fmt.Println(results)

	// 删除表单数据
	stmt.Parse(&Product{})
	delOpt := fmt.Sprintf("DROP TABLE %s", stmt.Schema.Table)
	stmt.Parse(&Company{})
	delOpt = fmt.Sprintf("%s, %s, company_product;", delOpt, stmt.Schema.Table)
	db.Exec(delOpt)
}
