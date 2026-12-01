package project

import (
	"sync"
)

// Store 在内存中保存项目；mutex 保护并发读写。
// Store 使用后不能复制，使用指针共享同一个存放处。
type Store struct {
	mutex    sync.RWMutex
	projects []Project
}

// Add 追加一个项目；调用方目前负责校验，方法尚未检查重复 ID。
func (store *Store) Add(newProject Project) {
	// 写锁独占访问；defer 确保函数结束时释放锁。
	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.projects = append(store.projects, newProject)
}

// List 返回项目切片的副本，调用方修改结果不会直接修改内部列表。
func (store *Store) List() []Project {
	// 多个读取可以同时持有读锁；写入时读取会等待。
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	// make 创建同样长度的新切片；copy 将元素复制过去。
	projects := make([]Project, len(store.projects))
	copy(projects, store.projects)
	return projects
}
