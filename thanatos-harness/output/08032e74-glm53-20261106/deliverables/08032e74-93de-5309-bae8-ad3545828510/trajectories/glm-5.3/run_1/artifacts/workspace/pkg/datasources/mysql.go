package datasources

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"
)

func NewMySQLDB(ctx context.Context, cfg DatabaseConfig, opts ...Option) (*gorm.DB, error) {
	var (
		c         = defaultConfig()
		sqlConfig = cfg.toMYSQLConfig()
	)

	c.debug = cfg.Debug
	for _, opt := range opts {
		opt(c)
	}

	if !c.isProduction {
		c.nonProductionConnectionPool()
	}

	gormCfg := &gorm.Config{SkipDefaultTransaction: true}
	if !c.debug {
		gormCfg.Logger = logger.Default.LogMode(logger.Silent)
	}

	db, err := gorm.Open(mysql.Open(sqlConfig.FormatDSN()), gormCfg)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(c.maxIdleConns)
	sqlDB.SetMaxOpenConns(c.maxOpenConns)
	sqlDB.SetConnMaxLifetime(c.connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(c.connMaxIdleTime)

	if c.enableMetrics {
		prometheus.MustRegister(collectors.NewDBStatsCollector(sqlDB, cfg.DBName))
	}

	if c.enableTracing {
		_ = db.Use(tracing.NewPlugin())
	}

	return db, nil
}
