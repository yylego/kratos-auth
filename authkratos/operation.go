package authkratos

import (
	"fmt"
	"strings"
)

// Operation represents a route operation path, e.g. "/store.v1.Admin/SavePart"
// Take it from generated code (pb.OperationAdminSavePart)
//
// Operation 表示路由操作路径，如 "/store.v1.Admin/SavePart"
// 取生成代码里的常量（pb.OperationAdminSavePart）
type Operation = string

// wildcard takes the place of the method name and covers each method of the service
// wildcard 写在方法名的位置，代表该服务的每个方法
const wildcard = "*"

// WholeService returns the operation that covers each method of the service, e.g. "/store.v1.Admin/*"
// It goes next to single operations, and covers methods added to the service afterwards:
// in NewInclude the new methods get the check, in NewExclude the new methods skip it, which suits services that remain public
// Take the name from generated code (pb.Admin_ServiceDesc.ServiceName): a misspelled name matches nothing, and no mistake is reported
// Panics when the name is blank, and when it contains "/", "*", spaces
//
// WholeService 返回代表整个服务每个方法的操作，如 "/store.v1.Admin/*"
// 能跟单个操作写在一起，以后给服务新加的方法也包含在内：
// 放进 NewInclude，新方法自动受检查；放进 NewExclude，新方法自动跳过检查，只适合一直公开的服务
// 服务名取生成代码里的常量（pb.Admin_ServiceDesc.ServiceName）：手写错的名字匹配不到任何操作，也不会报错
// 服务名为空，或者含有 "/"、"*"、空白字符时 panic
func WholeService(serviceName string) Operation {
	if serviceName == "" || strings.ContainsAny(serviceName, "/* \t\r\n") {
		panic(fmt.Errorf("invalid service name %q, use the generated ServiceDesc.ServiceName", serviceName))
	}
	return "/" + serviceName + "/" + wildcard
}

// wholeServiceOf returns the wildcard operation that covers the given operation
// wholeServiceOf 返回涵盖指定操作的通配操作
func wholeServiceOf(operation Operation) Operation {
	return operation[:strings.LastIndex(operation, "/")+1] + wildcard
}

// newOperationSet collects the operations into a set
// Operations start with "/". One without it matches no request, and with NewInclude that means the middleware is skipped on each request,
// so it panics at startup. The common cause is a service name written without WholeService
//
// newOperationSet 把操作收集成集合
// 操作都以 "/" 开头，缺了它就匹配不到任何请求，用在 NewInclude 里等于中间件完全不起作用，
// 所以启动时就 panic。多半是服务名忘记用 WholeService 包起来
func newOperationSet(operations []Operation) map[Operation]bool {
	set := make(map[Operation]bool, len(operations))
	for _, operation := range operations {
		if !strings.HasPrefix(operation, "/") {
			panic(fmt.Errorf("invalid operation %q, it must start with \"/\", wrap a service name with WholeService", operation))
		}
		set[operation] = true
	}
	return set
}
