package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/CherrySUKURA/txlc-console/internal/database"
	"github.com/CherrySUKURA/txlc-console/internal/project"
)

type createProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path,omitempty"`
}

// projectStorage 声明处理项目请求所需的存储操作。
type projectStorage interface {
	Add(context.Context, project.Project) error
	List(context.Context) ([]project.Project, error)
	GetByID(context.Context, string) (project.Project, error)
	Update(context.Context, project.Project) error
}

func main() {
	dsn, isSet := os.LookupEnv("TXLC_MYSQL_DSN")

	if !isSet || dsn == "" {
		fmt.Println("请先设置 TXLC_MYSQL_DSN")
		return
	}

	// 启动时最多等待 5 秒检查数据库连接；检查结束后取消上下文。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	db, err := database.OpenMySQL(ctx, dsn)
	defer cancel()

	if err != nil {
		fmt.Println("连接数据库失败：", err)
		return
	}

	// 程序结束时释放数据库连接资源。
	defer db.Close()

	fmt.Println("数据库连接成功")

	// 使用已连接的数据库创建项目存储，供后续请求共享。
	projectStore := project.NewMySQLStore(db)

	// Now 返回当前时间；后续请求用它计算程序运行时间。
	startedAt := time.Now()
	// LookupEnv 返回变量值和是否存在；未设置时健康接口的 home 为 null。
	homeValue, homeIsSet := os.LookupEnv("TXLC_CONSOLE_HOME")
	var home any
	if homeIsSet {
		home = homeValue
	}
	// HandleFunc 注册路径和处理函数；request 是请求，response 用来写回响应。
	http.HandleFunc("/api/v1/health", func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			// Header 获取响应头；Set(名称, 值) 设置 Allow，告诉客户端支持 GET。
			response.Header().Set("Allow", http.MethodGet)
			// Error 写入状态码和错误文本；405 表示请求方法不被允许。
			http.Error(response, "只支持get请求", http.StatusMethodNotAllowed)
			return
		}
		// Since 返回经过的时长，Seconds 转为秒，Round 用于保留两位小数。
		uptimeSeconds := math.Round(time.Since(startedAt).Seconds()*100) / 100
		healthData := map[string]any{
			"ok":      true,
			"version": "0.1.0",
			"uptime":  uptimeSeconds,
			"go":      runtime.Version(),
			"home":    home,
		}
		// 写入响应体前设置类型；Encode 把 Go 数据编码成 JSON 并写入响应。
		response.Header().Set("Content-Type", "application/json")
		encodeError := json.NewEncoder(response).Encode(healthData)
		if encodeError != nil {
			fmt.Println("写入健康检查响应失败：", encodeError)
			return
		}
	})

	// 将项目存储交给处理器，处理器通过接口调用添加和查询方法。
	http.HandleFunc("/api/v1/projects", projectHandler(projectStore))

	http.HandleFunc("/api/v1/getProject", getProjectHandler(projectStore))

	http.HandleFunc("/api/v1/update", updateProjectHandler(projectStore))

	// ListenAndServe 启动本机 HTTP 服务；nil 表示使用上面注册的默认处理器。
	// 它会运行到服务停止或发生错误，然后返回错误。
	starError := http.ListenAndServe("127.0.0.1:18001", nil)
	fmt.Println(starError)
}

// projectHandler 返回使用同一个项目存放处的 HTTP 处理函数。
func projectHandler(projectStore projectStorage) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			var input createProjectRequest

			// 从请求体读取 JSON；Decode 通过指针把结果写入 input。
			err := json.NewDecoder(request.Body).Decode(&input)

			if err != nil {
				http.Error(response, "请求体不是有效项目", http.StatusBadRequest)
				return
			}

			// 将请求数据转换为项目模型，再复用项目名称校验。
			candidateProject := project.Project{
				Name:        input.Name,
				Description: input.Description,
			}

			if err := candidateProject.Validate(); err != nil {
				http.Error(response, err.Error(), http.StatusBadRequest)
				return
			}

			// NewID 返回后端生成的 ID 和错误；成功后再写入候选项目。
			generatedID, err := project.NewID()

			if err != nil {
				fmt.Println("生成项目 ID 失败：", err)
				http.Error(response, "生成项目 ID 失败", http.StatusInternalServerError)
				return
			}

			// 名称校验通过后，给候选项目分配后端生成的 ID。
			candidateProject.ID = generatedID

			if !validateProjectPath(response, input.Path) {
				return
			}

			candidateProject.Path = input.Path

			err = projectStore.Add(request.Context(), candidateProject)

			if err != nil {
				fmt.Println("添加项目失败：", err)
				http.Error(response, "添加项目失败！", http.StatusInternalServerError)
				return
			}

			// 先设置响应类型，再写入 201，最后将创建的项目写成 JSON。
			response.Header().Set("Content-Type", "application/json")
			response.WriteHeader(http.StatusCreated)

			err = json.NewEncoder(response).Encode(candidateProject)
			if err != nil {
				fmt.Println("写入创建项目响应失败：", err)
				return
			}
			return
		}

		if request.Method != http.MethodGet {
			// Allow 响应头告诉客户端此接口允许的方法；405 表示方法不被允许。
			response.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
			http.Error(response, "只支持 GET 和 POST 请求", http.StatusMethodNotAllowed)
			return
		}

		projects, err := projectStore.List(request.Context())

		if err != nil {
			fmt.Println("列表获取失败:", err)
			http.Error(response, "列表获取失败", http.StatusInternalServerError)
			return
		}

		response.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(response).Encode(projects); err != nil {
			fmt.Println("写入项目列表响应失败：", err)
		}
	}
}

// getProjectHandler 在注册路由时接收项目存储，返回的处理函数在每次请求时查询单个项目。
func getProjectHandler(projectStore projectStorage) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			response.Header().Set("Allow", http.MethodGet)
			http.Error(response, "只支持 GET 请求", http.StatusMethodNotAllowed)
			return
		}

		// Query 解析 URL 中的查询参数。Get("id") 在未传 id 或传入 ?id= 时都返回空字符串。
		params := request.URL.Query()
		id := params.Get("id")

		if id == "" {
			http.Error(response, "ID不能为空", http.StatusBadRequest)
			return
		}

		currentProject, err := projectStore.GetByID(request.Context(), id)

		// 先识别两种存储共用的“项目不存在”错误，避免把它当成服务器故障。
		if errors.Is(err, project.ErrProjectNotFound) {
			http.Error(response, err.Error(), http.StatusNotFound)
			return
		}

		if err != nil {
			http.Error(response, "获取项目失败!", http.StatusInternalServerError)
			return
		}

		response.Header().Set("Content-Type", "application/json")

		if err = json.NewEncoder(response).Encode(currentProject); err != nil {
			fmt.Println("获取项目失败：", err)
		}

	}
}

// updateProjectHandler 从 JSON 请求体读取项目 ID 和完整表单，按 ID 修改已有项目。
func updateProjectHandler(projectStore projectStorage) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			response.Header().Set("Allow", http.MethodPost)
			http.Error(response, "只支持Post请求", http.StatusMethodNotAllowed)
			return
		}

		var input project.Project

		// 从请求体读取 JSON；Decode 通过指针把结果写入 input。
		err := json.NewDecoder(request.Body).Decode(&input)

		if err != nil {
			http.Error(response, "请求体不是有效项目", http.StatusBadRequest)
			return
		}

		if input.ID == "" {
			http.Error(response, "项目ID不能为空！", http.StatusBadRequest)
			return
		}

		if err = input.Validate(); err != nil {
			http.Error(response, err.Error(), http.StatusBadRequest)
			return
		}

		// 校验失败时已写入错误响应。这里必须结束请求，避免继续执行 Update。
		if !validateProjectPath(response, input.Path) {
			return
		}

		err = projectStore.Update(request.Context(), input)

		if errors.Is(err, project.ErrProjectNotFound) {
			http.Error(response, err.Error(), http.StatusNotFound)
			return
		}

		if err != nil {
			http.Error(response, "更新失败！", http.StatusInternalServerError)
			return
		}

		response.Header().Set("Content-Type", "application/json")

		// 当前 Update 原样保存表单字段，成功后可以直接返回 input。
		if err := json.NewEncoder(response).Encode(input); err != nil {
			fmt.Println("写入更新项目响应失败!", err)
		}
	}
}

// validateProjectPath 检查项目路径是否指向现有目录。失败时写入错误响应并返回 false。
func validateProjectPath(response http.ResponseWriter, projectPath string) bool {
	// 工作目录必须是后端所在机器上的绝对路径。
	if !filepath.IsAbs(projectPath) {
		http.Error(response, "项目路径必须是绝对路径", http.StatusBadRequest)
		return false
	}

	// 先处理查询错误；只有查询成功后才能检查是否为目录。
	fileInfo, err := os.Stat(projectPath)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(response, "项目路径不存在", http.StatusBadRequest)
			return false
		}
		fmt.Println("检查项目路径失败：", err)
		http.Error(response, "检查项目路径失败", http.StatusInternalServerError)
		return false
	}

	if !fileInfo.IsDir() {
		http.Error(response, "项目路径必须是目录", http.StatusBadRequest)
		return false
	}

	return true
}
