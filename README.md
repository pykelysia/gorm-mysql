# gorm-mysql

![](https://img.shields.io/badge/language%20-GoLang-blue)
![](https://img.shields.io/badge/database%20-gorm%20MySQL-green)

用于学习，尝试，记录用 `gorm` 和 `MySQL` 的仓库

## 仓库结构
```
gorm-mysql
├─ base-opt
│  ├─ asus           // 基础的增删改查
│  ├─ searchS        // 高级查询
│  └─ searchSpreload // 预加载查询，使用外键
└─ README.md
```
**注意**
该仓库未将根目录下的 `database.json` 传入仓库，该文件应包含以下内容：
```json
{
    "username": "yourSQLusername",
    "password": "yourSQLpassword",
    "dbname": "yourSQLdbname"
}
```