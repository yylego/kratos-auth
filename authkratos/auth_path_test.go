package authkratos

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewInclude(t *testing.T) {
	scope := NewInclude("/store.v1.Admin/ListParts", "/store.v1.Admin/SavePart")
	require.True(t, scope.Match("/store.v1.Admin/ListParts"))
	require.True(t, scope.Match("/store.v1.Admin/SavePart"))
	require.False(t, scope.Match("/store.v1.Admin/Login"))
}

func TestNewExclude(t *testing.T) {
	scope := NewExclude("/store.v1.Admin/Login")
	require.False(t, scope.Match("/store.v1.Admin/Login"))
	require.True(t, scope.Match("/store.v1.Admin/ListParts"))

	// With nothing excluded, each operation matches
	// 什么都不排除时，每个操作都匹配
	require.True(t, NewExclude().Match("/store.v1.Admin/Login"))
}

func TestWholeService(t *testing.T) {
	t.Run("case-1", func(t *testing.T) {
		// The whole Admin service, and not the one whose name starts with the same word
		// 整个 Admin 服务，不包括名字开头相同的另一个服务
		scope := NewInclude(WholeService("store.v1.Admin"))
		require.True(t, scope.Match("/store.v1.Admin/ListParts"))
		require.True(t, scope.Match("/store.v1.Admin/SavePart"))
		require.False(t, scope.Match("/store.v1.Store/ListParts"))
		require.False(t, scope.Match("/store.v1.AdminLog/ListLogs"))
	})

	t.Run("case-2", func(t *testing.T) {
		// Skip a service that stays public, next to a single operation
		// 跳过一直公开的服务，跟单个操作写在一起
		scope := NewExclude(WholeService("store.v1.Store"), "/store.v1.Admin/Login")
		require.False(t, scope.Match("/store.v1.Store/ListParts"))
		require.False(t, scope.Match("/store.v1.Admin/Login"))
		require.True(t, scope.Match("/store.v1.Admin/ListParts"))
	})
}

func TestRouteScope_Opposite(t *testing.T) {
	scope := NewInclude("/store.v1.Admin/SavePart")
	opposite := scope.Opposite()
	require.Equal(t, EXCLUDE, opposite.Side)
	require.False(t, opposite.Match("/store.v1.Admin/SavePart"))
	require.True(t, opposite.Match("/store.v1.Admin/ListParts"))

	// The two scopes hold separate sets, so changing one leaves the first one as is
	// 两个范围各有一份集合，改一个不影响另一个
	opposite.OperationSet["/store.v1.Admin/ListParts"] = true
	require.False(t, scope.Match("/store.v1.Admin/ListParts"))

	require.Equal(t, INCLUDE, opposite.Opposite().Side)
}

func TestSelectSide_Opposite(t *testing.T) {
	require.Equal(t, EXCLUDE, INCLUDE.Opposite())
	require.Equal(t, INCLUDE, EXCLUDE.Opposite())
}
