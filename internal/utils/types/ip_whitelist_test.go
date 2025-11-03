package types_test

import (
	"testing"

	"git.elitepro.ltd/micro-services/template/internal/utils/types"
)

func TestIPWhitelist_CanUse(t *testing.T) {
	list := types.IPWhitelist{}
	list.GormSlice = append(
		list.GormSlice,
		"127.0.0.0/24",
		"2a09:bac1:7400:20::/48",
	)

	if !list.CanUse("127.0.0.1") {
		t.Fatal("TestIPWhitelist_CanUse Fail V4")
	}

	if list.CanUse("127.1.0.1") {
		t.Fatal("TestIPWhitelist_CanUse Fail V4")
	}

	if !list.CanUse("2a09:bac1:7400:20::50:7e") {
		t.Fatal("TestIPWhitelist_CanUse Fail V6")
	}

	if list.CanUse("2a09:bac1:7401:20::50:7e") {
		t.Fatal("TestIPWhitelist_CanUse Fail V6")
	}

	list = types.IPWhitelist{}
	list.GormSlice = append(
		list.GormSlice,
		"127.0.0.1",
	)

	if !list.CanUse("127.0.0.1") {
		t.Fatal("TestIPWhitelist_CanUse Fail V4")
	}

	if list.CanUse("127.1.0.1") {
		t.Fatal("TestIPWhitelist_CanUse Fail V4")
	}
}
