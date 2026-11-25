package mysql

import (
	"bluebell/settings"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB // 定义一个全局的数据库连接对象

func Init() (err error) {
	conf := settings.Conf.MySQL
	// 1.初始化数据库连接
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", // 2. DSN(Data Source Name) 数据源名称
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.DBName)
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{}) // 3. gorm.Open()函数用于打开数据库连接，返回一个*gorm.DB对象和一个error对象
	if err != nil {
		return
	}
	sqlDB, err := db.DB() // 4. db.DB()方法返回一个*sql.DB对象，用于设置数据库连接池参数
	if err != nil {
		return
	}
	sqlDB.SetMaxOpenConns(conf.MaxOpenConns)
	sqlDB.SetMaxIdleConns(conf.MaxIdleConns)

	return
}

func CloseMysql() {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			fmt.Println("Failed to get sql.DB from gorm.DB:", err)
			return
		}
		err = sqlDB.Close()
		if err != nil {
			fmt.Println("Failed to close MySQL connection:", err)
		}
	}
}
