package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CherrySUKURA/txlc-console/internal/project"
)

// TestProjectHandlerGet 使用模拟请求检查项目列表接口。
func TestProjectHandlerGet(t *testing.T) {
	projectStore := project.Store{}

	handler := projectHandler(&projectStore)

	// 构造请求并记录响应，无须启动真实服务器。
	request := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("响应状态码应为 200，实际为 %d", response.Code)
	}

	// JSON 编码结果末尾有换行；去掉首尾空白后检查是否为空数组。
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Errorf("响应体应为空数组，实际为 %q", response.Body.String())
	}
}

// TestProjectHandlerPost 检查创建项目的状态码和响应内容。
func TestProjectHandlerPost(t *testing.T) {
	projectStore := project.Store{}

	handler := projectHandler(&projectStore)

	projectPath := t.TempDir()

	// 构造请求并记录响应，无须启动真实服务器。
	requestBody, err := json.Marshal(createProjectRequest{
		Name:        "商城",
		Description: "在线商城项目",
		Path:        projectPath,
	})
	if err != nil {
		t.Fatalf("序列化请求体失败：%v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(requestBody))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("响应状态码应为 201，实际为 %d", response.Code)
	}

	// 将响应 JSON 解码为项目，再检查返回的数据。
	var createdProject project.Project
	err = json.Unmarshal(response.Body.Bytes(), &createdProject)

	if err != nil {
		t.Fatalf("解析响应体失败：%v", err)
	}

	if createdProject.Name != "商城" {
		t.Errorf("项目名称不正确，实际为 %q", createdProject.Name)
	}

	if createdProject.Description != "在线商城项目" {
		t.Errorf("项目描述不正确，实际为 %q", createdProject.Description)
	}

	if createdProject.ID == "" {
		t.Error("项目 ID 不应为空")
	}

	// 检查成功响应对应的项目确实加入了存放处。
	projects, err := projectStore.List(request.Context())

	if err != nil {
		t.Fatalf("获取列表失败: %v", err)
	}

	if len(projects) != 1 {
		t.Fatalf("项目数量应为1，实际为 %d", len(projects))
	}

	if projects[0].ID != createdProject.ID {
		t.Errorf("存储的项目 ID 不正确，实际为 %q", projects[0].ID)
	}

	if projects[0].Path != projectPath {
		t.Errorf("存储的项目路径不正确，实际为 %q", projects[0].Path)
	}
}
