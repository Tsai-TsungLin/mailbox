package types

import (
	"net"

	"github.com/wuchieh/wtype"
)

type IPWhitelist struct{ wtype.GormSlice[string] }

// CanUse 此IP是否在白名单中
func (i IPWhitelist) CanUse(ip string) bool {
	// 白名單為空
	if len(i.GormSlice) == 0 {
		return false
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false // 無效的 IP
	}

	for _, s := range i.GormSlice {
		if s == ip {
			return true
		}
		_, ipNet, err := net.ParseCIDR(s)
		if err != nil {
			continue
		}
		if ipNet.Contains(parsedIP) {
			return true
		}
	}

	return false
}
