package project

import (
	"context"
	"errors"
	"sync"
)

// Store 在内存中保存项目；mutex 保护并发读写。
// Store 使用后不能复制，使用指针共享同一个存放处。
type Store struct {
	mutex    sync.RWMutex
	projects []Project
}

// Add 将项目加入内存列表；ID 为空或已存在时返回错误，名称由调用方校验。
func (store *Store) Add(ctx context.Context, newProject Project) error {
	// 写锁独占访问；defer 确保函数结束时释放锁。
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if newProject.ID == "" {
		return errors.New("项目 ID 不能为空")
	}

	for _, existingProject := range store.projects {
		if existingProject.ID == newProject.ID {
			return errors.New("项目 ID 已存在")
		}
	}

	store.projects = append(store.projects, newProject)
	return nil
}

// List 返回项目切片的副本，调用方修改结果不会直接修改内部列表。
func (store *Store) List(ctx context.Context) ([]Project, error) {
	// 多个读取可以同时持有读锁；写入时读取会等待。
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	// make 创建同样长度的新切片；copy 将元素复制过去。
	projects := make([]Project, len(store.projects))
	copy(projects, store.projects)
	return projects, nil
}

// GetByID 按 ID 查找项目，找到后返回该项目的副本。
func (store *Store) GetByID(ctx context.Context, projectID string) (Project, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	for _, currentProject := range store.projects {
		if currentProject.ID == projectID {
			return currentProject, nil
		}
	}
	// 遍历完仍未匹配才返回错误。列表为空时也会走到这里。
	return Project{}, ErrProjectNotFound
}

// Update 按 ID 替换已有项目，找不到时返回 ErrProjectNotFound。
func (store *Store) Update(ctx context.Context, updatedProject Project) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	for index, currentProject := range store.projects {
		if currentProject.ID == updatedProject.ID {
			// currentProject 是副本，通过下标才能替换原切片中的项目。
			store.projects[index] = updatedProject
			return nil
		}
	}

	return ErrProjectNotFound
}
