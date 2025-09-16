package dao

import (
	"fmt"

	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/internal/model"
	"github.com/kickastone/gochat/pkg/zlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	GormDB *gorm.DB
)

// InitDB 手动初始化数据库连接
func InitDB(conf *config.Config) {
	user := conf.MysqlConfig.User
	password := conf.MysqlConfig.Password
	host := conf.MysqlConfig.Host
	port := conf.MysqlConfig.Port
	database := conf.MysqlConfig.Database

	// check config
	if user == "" || password == "" || host == "" || port == 0 || database == "" {
		zlog.Fatalf("MySQL配置错误: 缺少必要的配置项")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, port, database)
	// dsn := fmt.Sprintf("%s@unix(/var/run/mysqld/mysqld.sock)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, appName)
	var err error
	GormDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		zlog.Fatalf("数据库连接失败: %v", err)
	}
	err = GormDB.AutoMigrate(&model.UserInfo{}, &model.GroupInfo{}, &model.UserContact{}, &model.Session{}, &model.ContactApply{}, &model.Message{}) // 自动迁移，如果没有建表，会自动创建对应的表
	if err != nil {
		zlog.Fatalf("数据库迁移失败: %v", err)
	}
	zlog.Info("数据库迁移成功")
}
