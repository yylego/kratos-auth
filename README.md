<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/kratos-auth/release.yml?branch=main&label=BUILD)](https://github.com/yylego/kratos-auth/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/kratos-auth)](https://pkg.go.dev/github.com/yylego/kratos-auth)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/kratos-auth/main.svg)](https://coveralls.io/github/yylego/kratos-auth?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.25%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/kratos-auth.svg)](https://github.com/yylego/kratos-auth/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/kratos-auth)](https://goreportcard.com/report/github.com/yylego/kratos-auth)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# kratos-auth

Foundation package providing the shared route scope type consumed across Kratos middleware packages: each middleware uses it to pick the routes it acts on.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Main Features

- 🎯 **Route Scope Matching**: INCLUDE/EXCLUDE mode route matching with `RouteScope`, `SelectSide`, and `Operation` types
- 🛡️ **Whole Service Matching**: `WholeService` puts a service in the scope as a unit, operations added afterwards included

## Installation

```bash
go get github.com/yylego/kratos-auth/authkratos
```

## Usage

### Route Scope Matching

```go
import "github.com/yylego/kratos-auth/authkratos"

// INCLUDE mode: match specified operations
includeScope := authkratos.NewInclude(
    "/api.Service/CreateUser",
    "/api.Service/UpdateUser",
)

// EXCLUDE mode: match everything except specified operations
excludeScope := authkratos.NewExclude(
    "/api.Service/HealthCheck",
    "/api.Service/Metrics",
)

includeScope.Match("/api.Service/CreateUser")  // true: in the include list
excludeScope.Match("/api.Service/CreateUser")  // true: not in the exclude list
excludeScope.Match("/api.Service/HealthCheck") // false: in the exclude list

// Invert matching mode: an exclude scope on the same operations
includeScope.Opposite().Match("/api.Service/CreateUser") // false
```

This example spells out the paths to show the format. In a project, use the constants Kratos generates, such as `pb.OperationServiceCreateUser`.

### Matching a Whole Service

When a port serves multiple services and the middleware protects just one of them, use `WholeService`. Operations added to that service afterwards are protected too, with no list to update. Listing operations one at a time has a catch: a new one missing from the list skips the check, and no mistake is reported.

```go
// Requests to the Admin service must be signed, the remaining services have no such check
signScope := authkratos.NewInclude(
    authkratos.WholeService(pb.Admin_ServiceDesc.ServiceName),
)
```

Take the service name from generated code, since a misspelled name matches nothing.

Think twice when putting `WholeService` in `NewExclude`: operations added to that service afterwards skip the check too. It suits services that remain public.

### Choosing the Mode in Login Checks

When most operations need a login, use `NewExclude` and list the public ones. An operation missing from the list needs a login, instead of being open to the public:

```go
loginScope := authkratos.NewExclude(
    pb.OperationAdminLogin,
    pb.OperationStoreListParts,
)
```

### Using the Scope in a Middleware

Middleware packages such as [kratos-static-auth](https://github.com/yylego/kratos-static-auth) accept a `*RouteScope` in `NewConfig`. With custom middleware, attach the scope through the `selector` package in Kratos:

```go
import (
    "context"

    "github.com/go-kratos/kratos/v3/middleware/selector"
)

// checkLogin runs on the routes inside loginScope, the others skip it
loginMiddleware := selector.Server(checkLogin).Match(func(ctx context.Context, operation string) bool {
    return loginScope.Match(operation)
}).Build()
```

## API

| Type / Function         | Description                                                      |
| ----------------------- | ---------------------------------------------------------------- |
| `RouteScope`            | Route matching scope with INCLUDE/EXCLUDE mode                   |
| `NewInclude(ops...)`    | Create scope that matches specified operations                   |
| `NewExclude(ops...)`    | Create scope that matches everything except specified operations |
| `WholeService(name)`    | Operation that covers each method of a service                   |
| `RouteScope.Match(op)`  | Check if operation is within scope                               |
| `RouteScope.Opposite()` | Produce scope with inverted mode                                 |
| `SelectSide`            | Matching mode constant (`INCLUDE` / `EXCLUDE`)                   |
| `Operation`             | Route operation path (string alias)                              |

## Testing

```bash
go test -v ./...
```

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
