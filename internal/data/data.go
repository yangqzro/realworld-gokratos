package data

import (
	"realworld-gokratos/internal/conf"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewArticleRepo, NewCommentRepo)

// Data .
type Data struct {
	conf   *conf.Data
	engine *gorm.DB
}

// NewData .
func NewData(conf *conf.Data, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
	}
	engine, err := NewDBEngine(conf)
	if err != nil {
		return nil, nil, err
	}
	return &Data{conf: conf, engine: engine}, cleanup, nil
}

func NewDBEngine(conf *conf.Data) (*gorm.DB, error) {
	dbconf := conf.GetDatabase()

	var dialector gorm.Dialector
	if dbconf.GetDriver() == "mysql" {
		dialector = mysql.New(mysql.Config{DSN: dbconf.GetSource()})
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(int(dbconf.GetMaxIdleConns()))
	sqlDB.SetMaxOpenConns(int(dbconf.GetMaxOpenConns()))
	sqlDB.SetConnMaxLifetime(time.Duration(dbconf.GetConnMaxLifetime()) * time.Second)
	return db, nil
}

func InitDB(engine *gorm.DB) error {
	return engine.AutoMigrate(&User{}, &UserFollow{}, &UserFavorite{}, &Article{}, &Comment{})
}
