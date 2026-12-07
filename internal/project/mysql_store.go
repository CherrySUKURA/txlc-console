package project

import (
	"context"
	"database/sql"
)

// MySQLStore 使用调用方提供的数据库对象管理项目数据。
type MySQLStore struct {
	db *sql.DB
}

// NewMySQLStore 创建项目存储对象，不会重新建立数据库连接。
func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

// Add 将项目写入数据库；数据库错误返回给调用方处理。
func (store *MySQLStore) Add(ctx context.Context, newProject Project) error {
	sqlText := `
		INSERT INTO project (id, name, description, path)
		VALUES (?, ?, ?, ?)
	`

	// 占位符对应的字段作为参数传入，避免将项目内容拼入 SQL。
	_, err := store.db.ExecContext(
		ctx,
		sqlText,
		newProject.ID,
		newProject.Name,
		newProject.Description,
		newProject.Path,
	)

	return err
}

// List 从数据库读取所有项目，查询失败时返回错误。
func (store *MySQLStore) List(ctx context.Context) ([]Project, error) {
	sqlText := `
		SELECT id, name, description, path FROM project
	`
	rows, err := store.db.QueryContext(ctx, sqlText)

	if err != nil {
		return nil, err
	}

	// 遍历结束后关闭结果，释放占用的数据库资源。
	defer rows.Close()

	newProjects := make([]Project, 0)

	for rows.Next() {

		currentProject := Project{}

		// Scan 按 SELECT 的字段顺序，将当前行写入项目字段。
		err := rows.Scan(&currentProject.ID, &currentProject.Name, &currentProject.Description, &currentProject.Path)

		if err != nil {
			return nil, err
		}

		newProjects = append(newProjects, currentProject)
	}

	// 检查遍历过程中是否发生错误，而不只判断查询是否成功。
	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return newProjects, nil
}
