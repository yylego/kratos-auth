package authkratos

import (
	"fmt"
	"maps"
)

// RouteScope defines the scope of routes to match
// RouteScope 定义需要匹配的路由范围
type RouteScope struct {
	Side         SelectSide         // Matching mode: INCLUDE / EXCLUDE // 包含或排除模式
	OperationSet map[Operation]bool // Set of operations to match, WholeService entries included // 需要匹配的操作集合，也能放 WholeService 返回的操作
}

// NewInclude creates a RouteScope that matches the specified operations, and nothing when none are given
// Panics when an operation does not start with "/"
//
// NewInclude 创建仅匹配指定操作的 RouteScope，一个都不传时什么也不匹配
// 有操作不以 "/" 开头时 panic
func NewInclude(operations ...Operation) *RouteScope {
	return &RouteScope{
		Side:         INCLUDE,
		OperationSet: newOperationSet(operations),
	}
}

// NewExclude creates a RouteScope that matches operations outside the specified set, and each operation when none are given
// It is the safe choice in login checks: an operation missing from the list needs a login, instead of being open to the public
// Panics when an operation does not start with "/"
//
// NewExclude 创建排除指定操作后匹配所有其他操作的 RouteScope，一个都不传时全部匹配
// 检查登录时用它更安全：漏写的接口只是多要一次登录，不会对外公开
// 有操作不以 "/" 开头时 panic
func NewExclude(operations ...Operation) *RouteScope {
	return &RouteScope{
		Side:         EXCLUDE,
		OperationSet: newOperationSet(operations),
	}
}

// Match checks if operation is within the scope
// Match 检查操作是否在范围内
func (c *RouteScope) Match(operation Operation) bool {
	switch c.Side {
	case INCLUDE:
		return c.contains(operation)
	case EXCLUDE:
		return !c.contains(operation)
	default:
		panic(fmt.Errorf("unknown select side %q", c.Side))
	}
}

// contains checks if the set holds the operation, listed on its own, otherwise through its whole service
// contains 检查集合里有没有这个操作：单独列出，或者整个服务都在里面
func (c *RouteScope) contains(operation Operation) bool {
	return c.OperationSet[operation] || c.OperationSet[wholeServiceOf(operation)]
}

// Opposite returns a RouteScope with inverted side and a clone of the same operations
// Opposite 返回反转 side 的 RouteScope，操作集合复制一份
func (c *RouteScope) Opposite() *RouteScope {
	return &RouteScope{
		Side:         c.Side.Opposite(),
		OperationSet: maps.Clone(c.OperationSet),
	}
}
