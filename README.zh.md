<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/kratos-auth/release.yml?branch=main&label=BUILD)](https://github.com/yylego/kratos-auth/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/kratos-auth)](https://pkg.go.dev/github.com/yylego/kratos-auth)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/kratos-auth/main.svg)](https://coveralls.io/github/yylego/kratos-auth?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/kratos-auth.svg)](https://github.com/yylego/kratos-auth/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/kratos-auth)](https://goreportcard.com/report/github.com/yylego/kratos-auth)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# kratos-auth

Kratos 中间件的基座包，提供各中间件共用的路由范围类型：每个中间件用它选出自己要作用的路由。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

## 核心特性

- 🎯 **路由范围匹配**: 基于 INCLUDE/EXCLUDE 模式的路由匹配，提供 `RouteScope`、`SelectSide`、`Operation` 类型
- 🛡️ **整个服务匹配**: 用 `WholeService` 圈定整个服务，以后新加的接口自动包含在内

## 安装

```bash
go get github.com/yylego/kratos-auth/authkratos
```

## 使用方式

### 路由范围匹配

```go
import "github.com/yylego/kratos-auth/authkratos"

// INCLUDE 模式：仅匹配指定的操作
includeScope := authkratos.NewInclude(
    "/api.Service/CreateUser",
    "/api.Service/UpdateUser",
)

// EXCLUDE 模式：匹配除指定操作外的所有操作
excludeScope := authkratos.NewExclude(
    "/api.Service/HealthCheck",
    "/api.Service/Metrics",
)

includeScope.Match("/api.Service/CreateUser")  // true：在包含列表里
excludeScope.Match("/api.Service/CreateUser")  // true：不在排除列表里
excludeScope.Match("/api.Service/HealthCheck") // false：在排除列表里

// 反转匹配模式：变成同一批操作的排除范围
includeScope.Opposite().Match("/api.Service/CreateUser") // false
```

这里写出完整路径，是为了看清它的样子。实际项目里用 Kratos 生成的常量，如 `pb.OperationServiceCreateUser`。

### 匹配整个服务

同一个端口上有好几个服务，中间件只检查其中一个时，用 `WholeService`，以后给它新加的接口也会检查，不用再改名单。逐个列出接口有风险：新加的接口忘记列，就跳过检查，而且不会报错。

```go
// Admin 服务的请求都要验签，其余服务没有这项检查
signScope := authkratos.NewInclude(
    authkratos.WholeService(pb.Admin_ServiceDesc.ServiceName),
)
```

服务名要取生成代码里的常量，手写错的名字匹配不到任何接口。

把 `WholeService` 放进 `NewExclude` 要慎重：以后给这个服务新加的接口也会跳过检查，只适合一直公开的服务。

### 检查登录时的模式选择

多数接口都要登录时，用 `NewExclude` 列出公开的接口。漏写的接口只是多要一次登录，不会对外公开：

```go
loginScope := authkratos.NewExclude(
    pb.OperationAdminLogin,
    pb.OperationStoreListParts,
)
```

### 在中间件里使用范围

[kratos-static-auth](https://github.com/yylego/kratos-static-auth) 这类中间件包，在 `NewConfig` 里接收 `*RouteScope`。自己写的中间件要限定范围，就用 Kratos 的 selector：

```go
import (
    "context"

    "github.com/go-kratos/kratos/v3/middleware/selector"
)

// checkLogin 只在 loginScope 范围内的路由上执行，其余路由直接跳过
loginMiddleware := selector.Server(checkLogin).Match(func(ctx context.Context, operation string) bool {
    return loginScope.Match(operation)
}).Build()
```

## API 一览

| 类型 / 函数             | 说明                                    |
| ----------------------- | --------------------------------------- |
| `RouteScope`            | 路由匹配范围，支持 INCLUDE/EXCLUDE 模式 |
| `NewInclude(ops...)`    | 创建仅匹配指定操作的范围                |
| `NewExclude(ops...)`    | 创建排除指定操作后匹配其他操作的范围    |
| `WholeService(name)`    | 代表整个服务每个方法的操作              |
| `RouteScope.Match(op)`  | 检查操作是否在范围内                    |
| `RouteScope.Opposite()` | 返回反转模式的范围                      |
| `SelectSide`            | 匹配模式常量（`INCLUDE` / `EXCLUDE`）   |
| `Operation`             | 路由操作路径（string 别名）             |

## 测试

```bash
go test -v ./...
```

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
