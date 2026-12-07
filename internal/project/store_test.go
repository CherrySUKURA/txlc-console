package project

import (
	"context"
	"testing"
	"time"
)

// TestStoreAddAndList 检查添加的项目能否从列表读取。
func TestStoreAddAndList(t *testing.T) {
	store := Store{}
	newProject, err := NewProject("PROJECT-001", "商城", "")

	if err != nil {
		t.Fatalf("创建项目不应失败：%v", err)
	}
	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = store.Add(ctx, newProject)

	if err != nil {
		t.Fatalf("添加项目不应失败：%v", err)
	}

	projects, err := store.List(ctx)

	if len(projects) != 1 {
		t.Fatalf("项目数量应为1，史记为 %d", len(projects))
	}

	if projects[0].Name != "商城" {
		t.Errorf("项目名称不正确 %q", projects[0].Name)
	}
}

// TestStoreAddDuplicateID 验证重复 ID 被拒绝，且不会增加项目数量。
func TestStoreAddDuplicateID(t *testing.T) {
	store := Store{}
	newProject, err := NewProject("PROJECT-001", "商城", "")

	if err != nil {
		t.Fatalf("创建项目不应失败：%v", err)
	}

	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = store.Add(ctx, newProject)

	if err != nil {
		t.Fatalf("添加项目不应失败：%v", err)
	}

	err = store.Add(ctx, newProject)

	if err == nil {
		t.Fatal("添加重复项目 ID 应失败")
	}

	list, err := store.List(ctx)

	if len(list) != 1 {
		t.Fatalf("项目数量应为1，史记为 %d", len(list))
	}

}
