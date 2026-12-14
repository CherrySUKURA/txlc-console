package project

import (
	"errors"
	"strings"
)

// Project 描述控制台中的项目基本信息。
type Project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path,omitempty"`
}

// ErrProjectNotFound 表示没有找到指定项目，调用方可用 errors.Is 判断。
var ErrProjectNotFound = errors.New("项目不存在")

// Validate 检查项目名称；通过返回 nil，否则返回错误。
func (currentProject Project) Validate() error {
	// TrimSpace 返回去掉首尾空白的新字符串，不修改原名称。
	if strings.TrimSpace(currentProject.Name) == "" {
		return errors.New("项目名称不能为空")
	}

	return nil
}

// NewProject 接收调用方提供的 ID、名称和描述，校验后返回项目或错误。
// 目前不生成 ID，也不保存项目。
func NewProject(id, name, description string) (Project, error) {
	newProject := Project{
		ID:          id,
		Name:        name,
		Description: description,
	}

	if err := newProject.Validate(); err != nil {
		return Project{}, err
	}

	return newProject, nil
}
