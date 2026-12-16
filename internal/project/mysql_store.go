package project

import (
	"context"
	"database/sql"
	"errors"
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

// GetByID 按项目 ID 查询详情。没有匹配记录时，返回空的 Project 和 ErrProjectNotFound。
func (store *MySQLStore) GetByID(ctx context.Context, projectID string) (Project, error) {
	sqlText := `
		SELECT id, name, description, path FROM project WHERE id = ?
	`

	// QueryRowContext 查询单行，projectID 按位置对应 SQL 中的 ? 占位符。
	row := store.db.QueryRowContext(ctx, sqlText, projectID)
	currentProject := Project{}
	// Scan 按 SELECT 的列顺序写入字段，没查到记录时返回 sql.ErrNoRows。
	err := row.Scan(&currentProject.ID, &currentProject.Name, &currentProject.Description, &currentProject.Path)

	// 把数据库的“没有记录”转换为内存版也使用的“项目不存在”错误。
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, ErrProjectNotFound
	}

	if err != nil {
		return Project{}, err
	}

	return currentProject, nil

}

// Update 按 ID 更新已有项目的名称、描述和路径。
func (store *MySQLStore) Update(ctx context.Context, updatedProject Project) error {
	sqlText := `
		UPDATE project SET Name = ?, description = ?, Path = ? WHERE ID = ?
	`

	// 参数按 SQL 中 ? 的顺序绑定，WHERE 条件中的 ID 对应最后一个参数。
	result, err := store.db.ExecContext(
		ctx,
		sqlText,
		updatedProject.Name,
		updatedProject.Description,
		updatedProject.Path,
		updatedProject.ID,
	)

	if err != nil {
		return err
	}

	affectedRows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	// 默认配置下，保存相同内容也可能影响零行。再按 ID 查询，区分内容未变和项目不存在。
	if affectedRows == 0 {
		_, err = store.GetByID(ctx, updatedProject.ID)
		return err
	}
	return nil
}
