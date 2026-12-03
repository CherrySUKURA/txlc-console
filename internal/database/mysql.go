package database

import (
	"context"
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

// OpenMySQL 创建数据库对象并检查连接；失败时返回错误。
func OpenMySQL(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)

	if err != nil {
		return nil, err
	}

	// Open 不保证已连接，PingContext 使用调用方的上下文检查数据库是否可达。
	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
