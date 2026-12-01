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

	// 项目列表目前只支持读取；Store 在内存中，尚无创建项目接口。
	http.HandleFunc("/api/v1/projects", func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			// Allow 响应头告诉客户端此接口允许的方法；405 表示方法不被允许。
			response.Header().Set("Allow", http.MethodGet)
			http.Error(response, "只支持get请求", http.StatusMethodNotAllowed)
			return
		}

		projects := projectStore.List()
		response.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(response).Encode(projects); err != nil {
			fmt.Println("写入项目列表响应失败：", err)
		}
	})

	// ListenAndServe 启动本机 HTTP 服务；nil 表示使用上面注册的默认处理器。
	// 它会运行到服务停止或发生错误，然后返回错误。
	starError := http.ListenAndServe("127.0.0.1:18001", nil)
	fmt.Println(starError)
}
