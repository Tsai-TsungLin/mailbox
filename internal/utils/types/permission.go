package types

import (
	"strings"

	"github.com/wuchieh/wtype"
)

// Permission 權限
// 群組.模塊.操作[.細項]
type Permission string

type Permissions = wtype.GormSlice[Permission]

// HasOnePermission 檢查權限
func HasOnePermission(list Permissions, p Permission) bool {
	needPerm := string(p)
	permParts := strings.Split(needPerm, ".")

	for _, key := range list {
		currentPerm := string(key)
		currentParts := strings.Split(currentPerm, ".")

		match := true
		for i := 0; i < len(currentParts); i++ {
			part := currentParts[i]

			// 通配符可以匹配後續任何層
			if part == "*" {
				match = true
				break
			}

			// 權限長度不足或不同，視為不匹配
			if i >= len(permParts) || part != permParts[i] {
				match = false
				break
			}
		}

		// 僅當所有層級匹配或被通配符覆蓋時返回 true
		if match && (len(currentParts) == len(permParts) || currentParts[len(currentParts)-1] == "*") {
			return true
		}
	}

	return false
}
