# Fetch HTTP 客户端

`github.com/23jdd/Linear/fetch` 是面向 Go WASM 的 HTTP 请求包，底层直接调用浏览器 `fetch()`，不使用 `net/http` transport，不需要编写 JavaScript。

```go
import "github.com/23jdd/Linear/fetch"
```

## 泛型 JSON

```go
type User struct {
    Name string `json:"name"`
}

go func() {
    users, err := fetch.GetJSON[[]User]("/api/users")
    if err != nil { return }
    fmt.Println(users)

    user, err := fetch.PostJSON[User]("/api/users", User{Name: "Tom"})
    if err != nil { return }
    fmt.Println(user.Name)
}()
```

泛型参数 `T` 是响应 JSON 的 Go 类型，发送的数据由 `encoding/json` 编码。还提供 `PutJSON[T]`、`PatchJSON[T]` 和 `SendJSON[T]`（任意链式 Request）：

```go
users, err := fetch.SendJSON[[]User](
    fetch.Get("/api/users").
        Bearer(token).
        Query("page", "1").
        Credentials(fetch.Include),
)
```

同步方法等待浏览器 Promise，必须从普通 Go goroutine 调用，不能阻塞浏览器事件回调。UI 点击事件优先使用 `SendAsync()`。

## 链式请求

所有请求构建方法返回 `*fetch.Request`，在 `Send()` / `SendAsync()` 时才发出请求。可以复用请求构建器，发送时自动保存配置快照；不要从多个 goroutine 同时修改同一个构建器。

| API | 用途 |
|---|---|
| `Get(url)`, `Post(url)`, `Put(url)`, `Patch(url)`, `Delete(url)`, `Head(url)`, `Options(url)` | 创建请求 |
| `New(method, url string)` | 自定义 HTTP 方法 |
| `Header(key, value string)` | 设置请求头，同名覆盖（忽略大小写） |
| `Bearer(token string)` | 设置 Authorization: Bearer |
| `Query(key, value string)` | 追加 query 参数，保留原有参数和同名参数，自动 URL 编码 |
| `JSON(data any)` | JSON 请求体，默认 application/json |
| `Text(text string)` | 文本请求体 |
| `Bytes(data []byte)` | 二进制请求体，默认 application/octet-stream |
| `Form(key, value string)` | multipart 表单文本字段 |
| `FormFile(key string, files ...ui.File)` | multipart 文件字段 |
| `Credentials(mode CredentialMode)` | `Omit` / `SameOrigin` / `Include` |
| `Mode(mode RequestMode)` | `CORS` / `NoCORS` / `ModeSameOrigin` |
| `Timeout(duration time.Duration)` | 整个请求及响应体的超时，非正数表示不额外限制 |
| `Context(ctx context.Context)` | 取消请求 |
| `Send() (*Response, error)` | 等待请求完成 |
| `SendAsync() *Task` | 异步请求 |

`JSON`、`Text`、`Bytes` 互相替换请求体；`Form` 和 `FormFile` 共同累积 multipart 字段。GET / HEAD 不允许携带请求体。

## 文件上传

```go
ui.OpenFileDialog(ui.FileDialogOptions{Multiple: true}, func(files []ui.File) {
    fetch.Post("/api/upload").
        Form("Name", "Tom").
        FormFile("File", files...).
        OnSuccess(func(resp *fetch.Response) {
            fmt.Println("Uploaded:", resp.Status)
        }).
        OnError(func(err error) {
            fmt.Println(err)
        }).
        SendAsync()
})
```

使用原始浏览器 File / FormData，文件内容不需要先 `Read()`，也不需要 Go 自己拼接 multipart。不要为 multipart 请求手动设置 `Content-Type`，浏览器自动生成 boundary。

## 异步请求与取消

```go
task := fetch.Get("/api/users").
    Timeout(5 * time.Second).
    OnSuccess(func(resp *fetch.Response) {
        var users []User
        if err := resp.JSON(&users); err != nil { return }
        // 直接更新 Linear 控件
    }).
    OnError(func(err error) {
        fmt.Println(err)
    }).
    OnFinally(func() {
        // 关闭 Loading
    }).
    SendAsync()

// 可从另一个按钮或事件中取消请求：
task.Cancel()
```

成功调用 `OnSuccess`，失败调用 `OnError`，最后调用 `OnFinally`。回调执行于 Go goroutine。`Task.Done()` 在这些回调完成后关闭；不要在浏览器事件回调中等待它。`Cancel()` 幂等；同步/异步请求也支持 `Context` 和 `Timeout`，通过原生 AbortController 中止。

## Response

```go
resp, err := fetch.Get("/api/users").Send()
if err != nil { return }
fmt.Println(resp.Status, resp.StatusText, resp.URL)
fmt.Println(resp.Header("Content-Type"))

var users []User
err = resp.JSON(&users)
```

| 字段 / 方法 | 类型 / 返回值 |
|---|---|
| `Status` | int |
| `StatusText`, `URL` | string |
| `Headers` | map[string]string（小写键） |
| `Redirected` | bool |
| `OK()` | bool（2xx） |
| `Header(key)` | string（忽略大小写） |
| `Text()` | (string, error) |
| `Bytes()` | ([]byte, error) |
| `JSON(dest)` | error |

为了简化使用，响应体在请求完成前整体读入 Go 内存；三种读取方法可重复使用，`Bytes()` 返回副本。当前不提供流式读写，超大响应应避免直接用该客户端加载。

## 错误处理

非 2xx 响应返回非 nil `*Response` 和 `*fetch.HTTPError`，可以通过错误中的 `Response` 访问服务器错误体：

```go
resp, err := fetch.Get("/api/users/1").Send()
var httpErr *fetch.HTTPError
switch {
case errors.As(err, &httpErr):
    body, _ := httpErr.Response.Text()
    fmt.Println(httpErr.Status, body)
case errors.Is(err, context.DeadlineExceeded):
    fmt.Println("Timeout")
case errors.Is(err, context.Canceled):
    fmt.Println("Canceled")
case err != nil:
    fmt.Println(err)
default:
    fmt.Println(resp.Status)
}
```

浏览器的 CORS、Cookie、权限、禁止请求头等限制仍然生效。`NoCORS` 可能产生不可读取的 opaque 响应（status 0），本包将其报告为 HTTPError，而不是假装成功。泛型方法对非 2xx、无效 JSON 或空响应体正常返回错误。

## 示例

```bash
go run ./cmd/linear serve ./examples/fetch
```

[完整示例](../examples/fetch/main.go) 可直接运行，默认使用 data URL，无需独立服务器；也可输入自己的 API 地址。
