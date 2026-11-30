package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"
	"github.com/fusic/skill-api/internal/handlers/rest"
	"github.com/fusic/skill-api/internal/pkg/configurer"
	encryptor "github.com/fusic/skill-api/internal/pkg/crypto"
	"github.com/fusic/skill-api/internal/pkg/logger"
	"github.com/fusic/skill-api/internal/pkg/mysql_database"
	adaptor "github.com/fusic/skill-api/internal/repositories"
	"github.com/fusic/skill-api/internal/services"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func main() {
	// create root context
	ctx, _ := context.WithCancel(context.Background())

	// load config
	conf := configurer.LoadConfig()


	// load secret env
	configurer.LoadSecret(&conf.Secret)

	fmt.Println("Config loaded:", conf)

	// setting timezone
	loc, err := time.LoadLocation(conf.Server.TimeZone)
	if err != nil {
		panic(err)
	}
	time.Local = loc

	// database
	db, err := mysql_database.Connect(&mysql_database.MysqlConfig{
		Name:                conf.DB.Name,
		SSLMode:             conf.DB.SSLMode,
		MaxOpenConns:        &conf.DB.MaxOpenConnection,
		MaxIdleConns:        &conf.DB.MaxIdleConnection,
		ConnMaxLifetimeHour: conf.DB.ConnectionMaxLifetime,
		MysqlHost:           conf.Secret.DBHost,
		MysqlPort:           conf.Secret.DBPort,
		MysqlUser:           conf.Secret.DBUser,
		MysqlPassword:       conf.Secret.DBPassword,
		Loc:                 time.Local,
	})

	
	if err != nil {
		logger.Fatal(ctx, "fail connect database", zap.Error(err))
	}
	defer func() {
		sqlDB, err := db.DB()
		if err != nil {
			logger.Warn(ctx, "fail get sql.DB", zap.Error(err))
			return
		}
		if err := sqlDB.Close(); err != nil {
			logger.Warn(ctx, "fail close database", zap.Error(err))
		}
	}()
	
	key, err := hex.DecodeString(conf.Secret.EncryptionKey)
	if err != nil {
		panic(err)
	}
	aesCipher, err := encryptor.NewAES(key)
	if err != nil {
		panic(err)
	}

	loanRepo := adaptor.NewLoanRepository(db)
	loanService := services.NewLoanService(loanRepo, aesCipher)
	loanHandler := rest.NewLoanHandler(loanService)
	
	server := rest.NewHttpServer(conf, echo.New(), loanHandler, rest.NewValidator())

	server.Start(conf.Server.Address)
}
