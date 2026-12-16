# Go 学习笔记：项目模型与 HTTP 接口

> 结合当前项目，从基础概念到实际接口逐步整理。示例用于理解，不需要添加到现有代码。
>
> 已完成项目创建、列表、详情和修改。第 14 节讲如何按 ID 查询，第 15 节讲编辑表单如何保存，以及重复保存为什么也算成功。

## 完整示例如何运行

每个完整示例都是独立的 Go 程序，一次只运行一个。在项目根目录创建 `practice` 文件夹，将例子保存为 `practice/main.go`，然后运行：

```powershell
go run ./practice
```

不要把多个示例同时粘贴进同一文件，也不要覆盖现有的 `main.go`。练习完可自行删除 `practice`；提交前用 `git status` 检查。

## 1. `go.mod` 是什么？初学时要注意什么？

`go.mod` 位于项目根目录，用来描述这个 Go 模块的名称、Go 版本要求，以及引入的模块依赖。它有点像前端项目中的 `package.json`，但两者的字段和依赖管理方式并不相同。

当前项目的模块名和 Go 版本声明如下，依赖列表见 [go.mod](../../go.mod)。

```go
module github.com/CherrySUKURA/txlc-console

go 1.27.4
```

### `module` 决定项目内的导入路径

第一行声明模块路径；它是其他 Go 文件导入当前模块代码时使用的前缀。例如：

```text
模块路径：github.com/CherrySUKURA/txlc-console
包的目录：internal/project
导入路径：github.com/CherrySUKURA/txlc-console/internal/project
```

所以 `main.go` 这样导入项目包：

```go
import "github.com/CherrySUKURA/txlc-console/internal/project"

// 使用时写包名.类型名：project.Store
```

**注意：**导入路径看起来像网址，但导入当前模块里的包时，Go 会从当前模块目录查找对应代码，不需要每次都从 GitHub 下载。不要随意修改 `module`：改名后项目内部的导入路径也需要一起调整。

`internal` 也不是随意起的名字。我们的 `internal/project` 允许本模块中的代码使用，但位于允许范围之外的其他项目不能直接导入它。

### `go` 后面的版本是什么意思？

`go 1.27.4` 是该模块声明的 Go 版本要求；现代 Go 工具会检查模块要求的最低版本。它**不是**项目自己的版本号，也不是说 `go.mod` 把 Go 程序安装到了电脑上。

在终端运行 `go version` 可以查看当前使用的 Go 工具版本；健康接口的 `go` 字段则来自 `runtime.Version()`，反映构建该程序的 Go 运行时版本。不要直接照搬本笔记里的版本号到别的项目，项目需求可能不同。

### 什么是依赖？`go.sum` 又是什么？

`fmt`、`net/http`、`encoding/json` 等是 Go 标准库，属于 Go 工具链；当前项目使用它们不需要手工在 `go.mod` 里添加第三方依赖。

`go.mod` 的 `require` 记录第三方模块及版本；`go.sum` 保存模块内容的校验信息。当前项目已引入 MySQL 驱动。它们不是项目配置文件，也不是保存业务数据的地方。

## 2. 包与文件放在哪里？

```text
main.go                       package main：启动程序、注册接口
internal/project/project.go   package project：项目类型和校验
internal/project/store.go     package project：内存存放和读取
internal/project/mysql_store.go  package project：用 SQL 保存和查询项目
internal/database/mysql.go    package database：打开连接池并检查 MySQL 连接
internal/project/*_test.go    package project：对应测试
```

普通 Go 文件通常同目录使用同一个包名；不同目录即使写相同包名，也不是同一个包。`go.mod` 的模块名加目录组成导入路径。`internal` 是有导入限制的特殊目录；大写开头的名称可被其他包访问，小写名称只在本包内访问。

## 3. 结构体、方法和接收者有什么关系？

`Project` 把一个项目的基本信息放在一起，类似 TypeScript 中描述对象的数据类型：

```go
type Project struct {
    ID          string
    Name        string
    Description string
    Path        string
}

shop := Project{ID: "project-001", Name: "商城"}
```

`shop` 是一个具体的 `Project` 值。`Validate` 是定义在结构体外、属于 `Project` 类型的方法：

```go
func (currentProject Project) Validate() error {
    if strings.TrimSpace(currentProject.Name) == "" {
        return errors.New("项目名称不能为空")
    }
    return nil
}

err := shop.Validate()
```

`(currentProject Project)` 是**接收者**：`Project` 是类型，`currentProject` 是方法内使用的变量名，并非包名。调用时点号前面的 `shop` 传给接收者；括号里的额外信息才是普通参数。可以类比 JS 的 `shop.validate()` 与方法里的 `this`，但这里是 Go 的值接收者，收到的是 `shop` 的副本。

`strings.TrimSpace` 接收字符串，返回去掉首尾空白的新字符串，不改变原名称；`errors.New` 接收文字并返回错误；`nil` 表示这里没有错误。

与之对比，`NewProject` 是**普通函数**，没有接收者：

```go
createdProject, err := project.NewProject("project-001", "商城", "测试项目")
if err != nil {
    // 处理创建失败，不使用 createdProject 作为成功结果
}
```

它的三个参数都是字符串，返回 `(Project, error)`：成功时返回项目和 `nil`；名称无效时返回空项目值和错误。ID 目前由调用方提供，函数不保存数据。`project` 在这里是导入的包名。

### 实例一：接收者和普通参数

```go
package main

import "fmt"

type Project struct {
    Name string
}

func (currentProject Project) Describe(prefix string) {
    fmt.Println(prefix, currentProject.Name)
}

func main() {
    shop := Project{Name: "商城"}
    blog := Project{Name: "博客"}

    shop.Describe("当前项目：")
    blog.Describe("当前项目：")
}
```

运行结果：

```text
当前项目： 商城
当前项目： 博客
```

调用 `shop.Describe("当前项目：")` 时，点号前的 `shop` 传给接收者 `currentProject`，括号里的字符串传给普通参数 `prefix`。换成 `blog.Describe(...)`，接收者就是 `blog`。`fmt.Println` 把两个参数打印到终端，中间自动加空格。

## 4. 为什么 `Add` 用指针，`List` 还要复制？

```go
store := &project.Store{} // 创建 Store，并取得指向它的指针
if err := store.Add(ctx, createdProject); err != nil {
    return err // 假设外层函数返回 error，添加失败就直接返回
}
projects, err := store.List(ctx) // 先检查 err，再使用 projects
```

`Add` 的接收者是 `*Store`：添加项目需要更新**原来的 Store**。`append(原切片, 新元素)` 返回追加后的切片，因此代码将返回值重新赋给 `store.projects`。

`[]Project` 是项目切片，类似 JS 数组，可以用 `projects[0]` 按位置访问。它不是 map：`map[string]string` 是按字符串键查值的键值集合，例如 `names["shop"]`。

切片有一个重要特点：**复制切片变量，不一定复制它底下的数据。**

```go
original := []string{"商城"}
other := original
other[0] = "博客"
// original[0] 现在也是 "博客"：两者共享底层数组
```

如果 `List` 直接返回 `store.projects`，调用方修改返回列表的元素可能修改到 Store 里的数据。因此当前实现创建新切片并复制元素：

```go
projects := make([]Project, len(store.projects)) // make 创建指定长度的切片
copy(projects, store.projects)                  // copy(目标, 来源)，返回复制数量
return projects, nil
```

现在 `Project` 的字段都是字符串，调用方修改副本中的名称不会影响内部列表。以后如果字段包含 map、切片或指针，还需要另行处理内部共享；这不是自动深拷贝。`Store` 含有锁，**使用后不能复制**，应通过指针使用同一个 Store。

### 实例二：切片赋值与复制

```go
package main

import "fmt"

func main() {
    original := []string{"商城", "博客"}
    shared := original
    shared[0] = "管理后台"

    fmt.Println("赋值后修改：", original)

    independent := make([]string, len(original))
    copy(independent, original)
    independent[0] = "测试项目"

    fmt.Println("复制后的原列表：", original)
    fmt.Println("复制后的新列表：", independent)
}
```

运行结果：

```text
赋值后修改： [管理后台 博客]
复制后的原列表： [管理后台 博客]
复制后的新列表： [测试项目 博客]
```

`shared := original` 后，两者共享底层数组，因此修改 `shared[0]` 也影响 `original`。`make` 创建新的切片空间，`copy` 把元素复制进去，因此修改 `independent[0]` 不影响原列表。这就是当前 `Store.List` 返回副本的原因。

## 5. 读锁和写锁什么时候等待？

多个 HTTP 请求可能同时访问 Store。`sync.RWMutex` 用同一把锁协调读写：

```go
// Add：修改共享数据，使用写锁
store.mutex.Lock()
defer store.mutex.Unlock()

// List：读取共享数据，使用读锁
store.mutex.RLock()
defer store.mutex.RUnlock()
```

`defer` 会在当前函数返回时执行解锁。多个读操作可以同时进行；写入必须独占。读先获得锁，写要等待读结束；写先获得锁，读要等写结束。写锁释放**不会删除刚写的数据**，随后获得锁的读取可以看到它。并发请求的先后不能仅凭发出时间保证。

读锁期间不应修改它保护的共享数据，但可以写入新创建的局部切片，例如 `List` 中的副本。Go 不会自动禁止不遵守规则的写入；所有访问共享数据的代码都必须使用同一把锁。

### 实例三：写入后释放锁，数据还在吗？

```go
package main

import (
    "fmt"
    "sync"
)

func main() {
    var mutex sync.RWMutex
    projects := []string{}

    mutex.Lock()
    projects = append(projects, "商城")
    mutex.Unlock()

    mutex.RLock()
    fmt.Println("读取结果：", projects)
    mutex.RUnlock()
}
```

运行结果：

```text
读取结果： [商城]
```

释放锁只是结束对共享数据的独占，**不会删除数据**。本例按顺序执行，用来观察数据；真实并发时还需要所有访问者遵守同一把锁的规则。项目中的 `Add` / `List` 使用 `defer` 确保方法返回时解锁。

## 6. 请求和响应：浏览器发什么，Go 返回什么？

```text
客户端                       Go 服务端
   │── GET /api/v1/projects ──→│  request：读取请求的信息
   │←── 200，JSON [] ─────────│  response：写回处理结果
```

处理函数中的两个参数分别代表这两个方向：

```go
func(response http.ResponseWriter, request *http.Request) {
    // request.Method：客户端请求的方法，例如 GET 或 POST
    // response：设置状态码、响应头，写入响应体
}
```

`request` 是指向 `http.Request` 的指针，处理函数的参数类型由 Go 的 `net/http` 定义；`response` 是 `http.ResponseWriter` 接口，用于写响应。虽然 request 是指针，也可以直接写 `request.Method`。

**终端和客户端不是同一个输出目标：**

```go
fmt.Println("服务正常")           // 显示在运行 Go 程序的终端
fmt.Fprintln(response, "服务正常") // 写入 HTTP 响应体，返回给客户端
```

当前接口用 JSON 作为响应体：

```go
response.Header().Set("Content-Type", "application/json")
err := json.NewEncoder(response).Encode(projects)
```

- `Header()` 返回可设置的响应头；`Set(名称, 值)` 设置其中一项。`Content-Type` 告诉客户端响应体是 JSON，应该在写入响应体前设置。
- `json.NewEncoder(response)` 创建编码器，`response` 是输出目标；`Encode(projects)` 将列表编码并写入响应，返回 `error`。
- 如果写入已经开始，再尝试用 `http.Error` 改状态码可能来不及；当前代码把编码错误记录到终端。

## 7. 为什么限制 GET 后还要设置 `Allow`？

下面用一个假设“接口只允许 GET”的例子说明：**检查请求**和**告诉客户端允许什么**是两件事。项目接口目前实际上支持 GET 和 POST；健康接口只支持 GET。

```go
if request.Method != http.MethodGet {
    response.Header().Set("Allow", http.MethodGet)
    http.Error(response, "只支持 GET 请求", http.StatusMethodNotAllowed)
    return
}
```

假设客户端对这个只支持 GET 的示例接口发送 POST：

1. `request.Method` 是 `"POST"`，与 `http.MethodGet`（值为 `"GET"`）不同，进入 `if`。
2. `Set("Allow", http.MethodGet)` 添加响应头 `Allow: GET`，告诉客户端允许的方法。它**不会**把请求变成 GET，也不会自动拦截 POST。
3. `http.Error` 的参数依次是响应目标、错误文本、状态码；`http.StatusMethodNotAllowed` 是 405。它写出错误响应。
4. `return` 结束处理函数，避免继续写入项目列表。

客户端收到的内容大致是：

```http
HTTP/1.1 405 Method Not Allowed
Allow: GET
```

将 `Allow` 放在判断之前也可以，但那样正常 GET 响应也会带上它；无论放在哪里，程序仍需判断方法。

### 实例四：为什么 `Allow` 不能代替方法判断？

这个例子直接调用处理函数，使用 `httptest` 模拟请求，**不需要启动服务器或打开端口**：

```go
package main

import (
    "fmt"
    "net/http"
    "net/http/httptest"
)

func main() {
    handler := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
        if request.Method != http.MethodGet {
            response.Header().Set("Allow", http.MethodGet)
            http.Error(response, "只支持 GET 请求", http.StatusMethodNotAllowed)
            return
        }
        fmt.Fprintln(response, "项目列表")
    })

    request := httptest.NewRequest(http.MethodPost, "/projects", nil)
    response := httptest.NewRecorder()
    handler.ServeHTTP(response, request)

    fmt.Println("状态码：", response.Code)
    fmt.Println("允许的方法：", response.Header().Get("Allow"))
    fmt.Print("响应体：", response.Body.String())
}
```

运行结果：

```text
状态码： 405
允许的方法： GET
响应体：只支持 GET 请求
```

`httptest.NewRequest(方法, 路径, 请求体)` 创建模拟请求；这里 `nil` 表示没有请求体。`httptest.NewRecorder()` 创建记录响应的对象；`ServeHTTP(response, request)` 执行处理函数。`Header().Get("Allow")` 读取响应头的值。

这次请求是 POST，`if` 判断进入错误分支：`Allow` 告诉客户端支持 GET，`http.Error` 才写入 405。可以把例子中的 `http.MethodPost` 改成 `http.MethodGet` 再运行，观察状态码和响应体的变化。

## 8. 错误和测试：为什么没有看到错误输出？

项目测试里有这样的代码：

```go
createdProject, err := NewProject("project-001", "商城", "")
if err != nil {
    t.Fatalf("创建项目不应失败：%v", err)
}
```

只有 `err != nil` 时才会执行 `t.Fatalf`，输出信息并结束当前测试。正常创建时不会进入 `if`，所以看不到这条提示；这意味着测试符合预期。`t.Errorf` / `t.Error` 报告失败但不会立即结束测试；`t.Logf` 记录信息，不会使测试失败。

测试文件名以 `_test.go` 结尾，`Test...` 函数由 Go 测试工具运行。同目录中 `package project` 的测试可以直接使用 `Project`；其他包仍需在当前文件 `import`。

```powershell
go test ./...                         # 运行模块里的测试
go test -v ./internal/project         # 显示每个测试及其日志
gofmt -w internal/project             # 格式化并写回
gofmt -l internal/project             # 只列出需要格式化的文件
```

## 9. 当前程序怎么运行和查看？

先启动 MySQL，并在当前终端设置 `TXLC_MYSQL_DSN`，见 [README 本地运行](../../README.md#本地运行)。在项目根目录运行 `go run .`，保持服务运行。下面的请求可在另一个 PowerShell 窗口执行。

```powershell
curl.exe -i http://127.0.0.1:18001/api/v1/health
curl.exe -i http://127.0.0.1:18001/api/v1/projects
curl.exe -i -X PUT http://127.0.0.1:18001/api/v1/projects
```

新启动时预期分别看到健康 JSON、数据库中的项目列表、405；无项目时列表为 `[]`。`-i` 显示状态和响应头，`-X PUT` 指定不支持的方法。项目接口也支持 POST 创建并保存项目；服务只监听本机，用运行服务的终端按 `Ctrl+C` 停止。

健康接口还用到：`time.Now()` 记录启动时间，`time.Since(起始时间).Seconds()` 返回经过的秒数；`runtime.Version()` 返回运行时版本。`os.LookupEnv("TXLC_CONSOLE_HOME")` 返回环境变量值和是否存在，未设置时接口的 `home` 为 `null`；读取不会创建目录。

## 10. 容易出错的写法：结合我们遇到的问题

### 花括号、圆括号和方括号

```go
store := &project.Store{}      // {} 创建 Store 结构体值；& 取得其指针
items, err := store.List(ctx)  // () 调用方法，实际使用时检查 err
names := []string{"商城", "博客"} // []string 是切片类型，{} 内是初始元素
first := names[0]              // [0] 按位置读取第一个元素
```

`project.Store()` 不是创建空结构体的写法。列表从 0 开始；如果列表为空，直接访问 `[0]` 会发生运行时错误，应先用 `len(names)` 检查长度。

### 包名相同，不代表是同一个包

同一目录里的普通源码文件通常必须声明同一个包。`main.go` 是 `package main`，`internal/project/project.go` 是 `package project`，因此放在不同目录。两个目录都写 `package project` 也不会自动变成同一个包，Go 还看目录及其导入路径。

在另一个包中使用名称时，它通常需要以大写字母开头：`project.Store` 可以从 `main` 使用，`Store` 里的小写 `projects` 字段则不能从 `main` 直接访问。测试文件可以有专门的包名例外；现在的测试与源码同为 `package project`。

### 定义了函数，不等于功能已上线

```text
POST /api/v1/projects          → 校验请求、生成 ID、调用 Add，成功返回 201
GET  /api/v1/projects          → 调用 List，返回项目数组
GET  /api/v1/getProject?id=…   → 调用 GetByID，返回一个项目对象
```

创建接口通过存储接口调用 `Add`，正式运行使用 MySQL，已手工验证服务重启后仍可读取数据。`Store.Add` 会检查空 ID 和重复 ID，但不负责名称校验；当前 HTTP 处理函数在添加前会校验名称，校验边界仍需进一步完善。

### 编译通过与测试通过有什么区别？

运行 `go test ./...` 时，Go 会编译包并执行找到的测试。如果某个包显示 `[no test files]`，说明它编译通过了，但该包没有测试函数，不能由此证明接口行为都正确。接口仍需要通过 HTTP 请求或专门的接口测试验证。

在模块根目录，优先用 `go run .` 启动当前主包；`go run main.go` 只按指定文件运行。如果将来同一包还有其他源码文件，后者可能遗漏这些文件。

### 运行前保存、运行后停止

终端运行的是磁盘上已保存的代码：编辑器里修改后若没有保存，运行或评审可能仍看到旧内容。`go run .` 启动 HTTP 服务后会持续占用终端和端口，用 `Ctrl+C` 停止；如果端口已被其他程序占用，新服务无法监听该端口。

练习时新建的 `practice/` 也是项目目录里的文件。练习完可以自行删除，或在后续提交前用 `git status` 检查，避免无意中把它提交。不要为了练习覆盖现有的 `main.go`。

## 11. 创建接口与 HTTP 测试

### 请求 JSON 与项目模型

创建请求中的 `name`、`description` 和 `path` 通过 `createProjectRequest` 接收。`Project` 还包含由后端生成的 ID。结构体标签例如 `` `json:"name"` `` 指定 JSON 字段名，字段仍需大写才能被 JSON 包访问。

```go
var input createProjectRequest
err := json.NewDecoder(request.Body).Decode(&input)
```

`NewDecoder` 接收读取来源，`Decode(&input)` 将 JSON 写入变量并返回错误；`&input` 让它修改原变量。JSON 可解码不代表业务数据有效，例如 `{}` 仍需检查名称。

成功时先设置 `Content-Type`，再调用 `response.WriteHeader(http.StatusCreated)` 写入 201，最后编码项目响应。写入状态码后无法可靠地改成另一个状态码，编码失败应记录错误。当前创建流程生成随机 ID；`Store.Add` 在同一把写锁内检查 ID 后添加，重复时返回错误，尚不自动重试。

### `httptest` 如何模拟请求？

```go
// 在测试函数内，t.TempDir() 提供真实存在的临时目录，测试结束时自动清理。
requestBody, err := json.Marshal(createProjectRequest{Name: "商城", Path: t.TempDir()})
if err != nil {
    t.Fatalf("序列化请求体失败：%v", err)
}
request := httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(requestBody))
response := httptest.NewRecorder()
handler.ServeHTTP(response, request)
```

`NewRequest` 的参数是方法、路径、请求体。第三个参数要求可读取的数据来源 `io.Reader`。`json.Marshal` 将结构体编码为 JSON 字节切片并返回错误，`bytes.NewReader` 把字节切片变成可读取的请求体。如果已有 JSON 字符串，也可以用 `strings.NewReader`。`NewRecorder` 返回响应记录器，`ServeHTTP` 执行处理函数，无须启动服务器。之后用 `response.Code`、`response.Body.Bytes()` 检查结果。

`json.Unmarshal(response.Body.Bytes(), &createdProject)` 将响应 JSON 解码到变量，并返回错误。当前测试检查创建响应的状态、字段和 Store 内容；下一步验证无效名称返回 400 且不添加项目。测试应关注实际重要行为，不需要对每个简单字段都机械新增一份测试。

## 12. MySQL 连接、路径检查和上下文

### 检查项目目录

`filepath.IsAbs(path)` 检查路径是否是当前系统上的绝对路径，不会检查它是否存在。`os.Stat(path)` 查询实际路径，返回文件信息和错误；`errors.Is(err, os.ErrNotExist)` 可识别不存在的路径。只有 `err == nil` 时才调用 `fileInfo.IsDir()`，判断它是不是目录。权限等其他系统错误应单独处理。

### Go 如何连接 MySQL

`database/sql` 是 Go 的数据库操作接口；MySQL 驱动通过空白导入 `_ "github.com/go-sql-driver/mysql"` 注册。`sql.Open("mysql", dsn)` 返回数据库对象和错误，但成功不代表已连接；`db.PingContext(ctx)` 实际检查连接并返回错误。检查失败需要关闭数据库对象，成功后由调用方在程序结束时关闭。

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
db, err := database.OpenMySQL(ctx, dsn)
cancel()
```

`ctx` 用于传递超时或取消信号；`WithTimeout` 返回上下文和取消函数。只有支持并处理上下文的操作才会响应信号，普通函数不会自动停止。

当前程序从 `TXLC_MYSQL_DSN` 环境变量读取数据库连接信息，其中包含密码，不能提交或打印。Go 不会自动读取 `.env`；可提交配置示例与不提交的本地配置具体如何组织，后续仍需设计。处理器现已使用 MySQL 版 Store，已手工验证服务重启后数据仍可读取；连接配置的长期方案仍待设计。

## 13. 接口、上下文与数据库并发

### 接口规定能力，不限定实现

下面是独立示例，说明接口的用途；它不需要写入项目源码：

```go
type Sender interface {
    Send(message string) error
}

type EmailSender struct{}
func (sender EmailSender) Send(message string) error {
    fmt.Println("邮件：", message)
    return nil
}

type SMSSender struct{}
func (sender SMSSender) Send(message string) error {
    fmt.Println("短信：", message)
    return nil
}

func SendWelcome(sender Sender) error {
    return sender.Send("欢迎注册")
}

// 调用时选择实现：SendWelcome(EmailSender{}) 或 SendWelcome(SMSSender{})
```

`Sender` 要求方法名、参数类型和返回值类型匹配；两种 `Send` 内部的实现可以不同。Go 不需要显式声明 `implements`。通过 `Sender` 类型的参数只能直接调用它声明的方法，原对象的其他方法并未消失。类似 TypeScript 也可以用接口描述方法；Go 里描述数据字段通常用 `struct`。

当前项目的 `projectStorage` 接口已接入处理器：运行时使用 MySQL，现有测试使用内存版。只有一种实现时也可以直接使用具体类型，不必为了接口而接口。

### 请求上下文和错误响应

`request.Context()` 无参数，返回当前请求的上下文。处理器把它传给 `Add`、`List` 或 `GetByID`，数据库操作可以收到请求取消信号。启动时使用的五秒超时上下文只用于检查数据库连接，不能一直供后续请求使用。测试也可以使用 `context.Background()` 创建基础上下文。

查询失败时，在写响应前用 `http.Error(response, "获取项目列表失败", http.StatusInternalServerError)` 返回 500，再用 `return` 结束处理；终端记录具体 `err`，客户端接收通用提示。若只打印并返回，客户端可能收到默认的 200。编码响应时写入可能已经开始，无法可靠改成 500，因此记录编码错误。

### 内存锁与数据库锁

内存版用 `sync.RWMutex` 保护同一个 Go 进程里的共享切片。MySQL 版的 `*sql.DB` 支持并发使用，InnoDB 管理数据库并发；当前单条插入和查询不需要再加 Go 读写锁。`project.id` 的主键约束保证重复 ID 不能同时成功插入；发生冲突仍需处理数据库错误。多步业务以后可能需要事务、约束或数据库锁，不能假设数据库自动满足所有业务规则。

## 14. 按 ID 查询项目详情

假设列表中有 `001` 商城和 `002` 博客。点击博客时，前端发送 `GET /api/v1/getProject?id=002`，期望得到一个项目对象。这里为方便阅读用了短 ID，实际调试请复制列表返回的真实 ID。

### 从 URL 取出 ID

```go
// 注册时传入存储对象。路径从 / 开始，查询参数不写进路由。
http.HandleFunc("/api/v1/getProject", getProjectHandler(projectStore))

// 在处理函数内读取本次请求的参数。
params := request.URL.Query() // 返回 url.Values，底层是 map[string][]string
projectID := params.Get("id") // 取第一个 id 的值，示例中得到 "002"
```

没有传 `id` 和传入 `?id=` 都会得到空字符串，当前接口直接返回 400。传了 ID 但库里没有对应项目，才返回 404。

| 参数放在哪里 | 路由示例 | 读取方式 |
|---|---|---|
| 查询参数（当前实现） | `/api/v1/getProject`，请求时加 `?id=002` | `request.URL.Query().Get("id")` |
| 路径参数（对照示例） | `/api/v1/projects/{id}`，请求时用 `/api/v1/projects/002` | `request.PathValue("id")` |

### 一个接口，两种查找方式

[处理器](../../main.go)接收的 `projectStorage` 接口要求 `Add`、`List`、`GetByID` 和 `Update` 四个方法。查询详情时只调用 `GetByID`。

```go
// 第一个参数传递请求的取消信号，第二个参数指定项目。
currentProject, err := projectStore.GetByID(request.Context(), projectID)
```

成功时返回单个项目和 `nil`。失败时返回结构体零值 `Project{}` 和错误，调用方先检查错误。这里返回的类型是结构体，不能用 `nil` 代替它。

**接收者和返回值要分开看。** `func (store *Store) GetByID(...) (Project, error)` 中，`*Store` 让方法访问原来的存储及其读写锁，`Project` 则表示调用方拿到一个项目值。即使方法只读取数据，也不能把用过的锁复制一份再加锁。

**内存版**在同一把读锁下逐个比较 ID。下面摘自 [Store.GetByID](../../internal/project/store.go)。

```go
// _ 忽略下标，currentProject 已经是一个完整的 Project 值。
for _, currentProject := range store.projects {
    if currentProject.ID == projectID {
        return currentProject, nil // 匹配就结束整个方法
    }
}
return Project{}, ErrProjectNotFound // 循环结束才知道找不到，空列表也走这里
```

查询 `002` 时，第一项 `001` 不匹配，应该继续检查下一项。把错误返回写在循环里面会提前退出。`currentProject` 是元素副本，直接给它的 `Name` 赋值不会改变切片里的项目。

**MySQL 版**把筛选交给数据库。[MySQLStore.GetByID](../../internal/project/mysql_store.go) 用主键查询，最多匹配一行。

```sql
SELECT id, name, description, path  -- 返回哪几列
FROM project                       -- 从哪张表读
WHERE id = ?                       -- 筛选哪一行
```

```go
// projectID 绑定给 SQL 里的 ?。QueryRowContext 返回 *sql.Row。
row := store.db.QueryRowContext(ctx, sqlText, projectID)
currentProject := Project{}
// Scan 按顺序把四列写入四个字段，并返回查询或赋值过程中的错误。
err := row.Scan(&currentProject.ID, &currentProject.Name,
    &currentProject.Description, &currentProject.Path)
```

`WHERE` 决定查哪一行，`SELECT` 决定拿到哪些字段。即使已经用 ID 筛选，想把 ID 也写入结果，仍要在 `SELECT` 中列出它。只查一列却向 `Scan` 传四个地址会报错。若两列都是字符串，顺序写反还可能悄悄把值放错位置。

### 为什么要判断两次错误？

`Scan` 知道数据库有没有返回记录。存储方法知道这次查询的对象是项目。HTTP 处理器负责决定客户端应该看到什么。

```go
// 在 MySQLStore.GetByID 中，先把“没有记录”转换为公共错误。
if errors.Is(err, sql.ErrNoRows) {
    return Project{}, ErrProjectNotFound
}
// 查询取消、连接异常等也会产生错误，保留具体原因交给调用方。
if err != nil {
    return Project{}, err
}
return currentProject, nil
```

`errors.Is(err, target)` 返回布尔值，检查当前错误或它包装的错误能否匹配目标。它不会自动把两种错误互相转换。**真正执行转换的是第一段里的 `return`。**

```go
// project 包只创建一次公共错误，内存版和 MySQL 版共用。
var ErrProjectNotFound = errors.New("项目不存在")

// 在函数里比较。每次 errors.New 都会创建一个新错误。
err := ErrProjectNotFound
errors.Is(err, ErrProjectNotFound)       // true
errors.Is(err, errors.New("项目不存在")) // false，即使文字相同
```

回到 `main` 包，处理器用 `errors.Is(err, project.ErrProjectNotFound)` 判断是否返回 404。今天的临时测试发现，删掉第二个判断后，取消查询会返回空项目和 `nil`，调用方会误以为查询成功。补回判断后，调用方能够收到 `context.Canceled`。

### 怎样区分两种 404？

如果连已知存在的 ID 也返回 404，先看路由是否匹配，再排查数据库。今天曾把路由写成 `api/v1/getProject`，少了开头的 `/`。在 Go 的路由规则中，这会让 `api` 被当成主机名，本机请求匹配不到处理函数。

直接调用 `handler.ServeHTTP` 可以测试处理逻辑。要检查请求能否到达处理函数，还需要让请求经过已注册路由的 `ServeMux`。本次临时测试覆盖了两层，详情接口各状态码见 [Task 002](../任务/002-项目模型与管理.md)。

## 15. 修改项目时，点击保存后发生了什么？

### 前端提交哪些字段？

假设你打开了博客项目的编辑页，想改名并清空描述。先用 `GET /api/v1/getProject?id=002` 回填表单，再向 `POST /api/v1/update` 发送完整的 JSON 请求体。示例沿用短 ID，实际调用时换成项目的真实 ID 和目录。

```json
{
  "id": "002",
  "name": "个人博客",
  "description": "",
  "path": "D:\\projects\\blog"
}
```

**ID 用来定位记录，其余三个字段会一起保存。** 当前处理器把 JSON 解码到新建的 `project.Project` 中。省略 `description` 时，Go 的字符串零值也是 `""`，旧描述会被清空。只想改名时，要把原描述和路径一起传回来。

### 校验失败后为什么要写两次 return？

```go
// validateProjectPath 内部的一个分支。response 用来写回错误，projectPath 是待检查的路径。
if !filepath.IsAbs(projectPath) {
    http.Error(response, "项目路径必须是绝对路径", http.StatusBadRequest)
    return false // 只结束校验函数，把失败结果告诉调用它的人。
}
```

```go
// updateProjectHandler 返回的请求处理函数中
if !validateProjectPath(response, input.Path) {
    return // 结束本次请求处理，避免错误响应发出后仍继续写库。
}
err = projectStore.Update(request.Context(), input)
```

`http.Error` 负责写响应。Go 仍会继续执行后面的语句，所以创建和修改两个调用方都要检查返回值。目录还要经过第 12 节的 `os.Stat` 和 `IsDir` 检查。

### 内存版为什么要拿下标？

```go
// 下面是 Store.Update 持有写锁时执行的片段。
for index, currentProject := range store.projects {
    if currentProject.ID == updatedProject.ID {
        store.projects[index] = updatedProject // 将新值写回原切片的这个位置。
        return nil
    }
}
return ErrProjectNotFound
```

第二个项目对应下标 `1`。给 `currentProject` 重新赋值只会替换循环变量，写到 `store.projects[1]` 才能让后续查询读到新数据。

### MySQL 更新了 0 行，为什么还要查一次？

```go
// 在 MySQLStore.Update 中，ctx 传递请求的取消信号。四个参数按问号的顺序绑定。
sqlText := "UPDATE project SET name = ?, description = ?, path = ? WHERE id = ?"
result, err := store.db.ExecContext(ctx, sqlText,
    updatedProject.Name, updatedProject.Description, updatedProject.Path, updatedProject.ID)
if err != nil {
    return err // SQL 执行失败，不能继续使用 result。
}

// RowsAffected 不接收参数，返回受影响的行数（int64）和读取行数时的错误。
affectedRows, err := result.RowsAffected()
if err != nil {
    return err
}
if affectedRows == 0 {
    _, err = store.GetByID(ctx, updatedProject.ID) // 忽略项目内容，只关心查询结果。
    return err
}
return nil
```

SQL 中的 `name` 是表的列名，Go 中的 `updatedProject.Name` 是字段值。两者通过第一个 `?` 对应。最后一个 `?` 接收 ID，决定修改哪一行。

| 在本项目的 MySQL 默认连接设置下 | 影响行数 | 处理结果 |
|---|---|---|
| 第一次将“博客”改为“个人博客” | 1 | 保存成功，返回 200 |
| 再点一次保存，内容完全相同 | 0 | 回查找到了原项目，返回 200 |
| 提交了不存在的 ID | 0 | 回查得到 `ErrProjectNotFound`，返回 404 |

**怎么确认真的保存了？** 修改接口成功时把请求中的 `input` 编码成 JSON 返回。要验证持久化，可以重启 Go 服务，再用同一个 ID 查详情，并检查另一个项目有没有被误改。
