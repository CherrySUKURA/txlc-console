package project

import (
	"testing"
)

// TestProjectValidate 检查正常名称和只有空格的名称。
func TestProjectValidate(t *testing.T) {
	validProject := Project{Name: "商城"}
	if err := validProject.Validate(); err != nil {
		t.Errorf("有效名称不应报错，实际错误： %v", err)
	}

	emptyProject := Project{Name: "   "}
	if err := emptyProject.Validate(); err == nil {
		t.Error("只有空格的名称应返回错误")
	}
}

// TestNewProject 检查创建成功后的名称。
func TestNewProject(t *testing.T) {
	createdProject, err := NewProject("PROJECT-001", "商城", "测试项目")

	if err != nil {
		t.Fatalf("创建项目不应失败：%v", err)
	}

	if createdProject.Name != "商城" {
		t.Errorf("项目名称不正确，实际得到： %q", createdProject.Name)
	}
}

// TestNewProjectWithEmptyName 检查无效名称会返回错误。
func TestNewProjectWithEmptyName(t *testing.T) {
	_, err := NewProject("PROJECT-002", "   ", "")

	if err == nil {
		t.Error("名称只有空格时，创建项目应该返回错误")
	}
}
