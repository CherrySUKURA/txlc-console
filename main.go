package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/CherrySUKURA/txlc-console/internal/project"
)

type createProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func main() {

	// 创建共享的内存项目列表；只创建一次，重启程序后其中的数据会消失。
	projectStore := &project.Store{}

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

	// 项目接口使用内存 Store；创建的项目在服务重启后会消失。
	http.HandleFunc("/api/v1/projects", projectHandler(projectStore))

	// ListenAndServe 启动本机 HTTP 服务；nil 表示使用上面注册的默认处理器。
	// 它会运行到服务停止或发生错误，然后返回错误。
	starError := http.ListenAndServe("127.0.0.1:18001", nil)
	fmt.Println(starError)
}

// projectHandler 返回使用同一个项目存放处的 HTTP 处理函数。
func projectHandler(projectStore *project.Store) http.HandlerFunc {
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

			err = projectStore.Add(candidateProject)

			if err != nil {
				fmt.Println("添加项目失败：", err)
				http.Error(response, err.Error(), http.StatusInternalServerError)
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

		projects := projectStore.List()
		response.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(response).Encode(projects); err != nil {
			fmt.Println("写入项目列表响应失败：", err)
		}
	}
}
