package types_test

import (
	"testing"

	"git.elitepro.ltd/micro-services/template/internal/utils/types"
)

func TestHasOnePermission(t *testing.T) {
	data := []struct {
		name  string
		list  types.Permissions
		check bool
	}{
		{
			name:  "success",
			list:  types.Permissions{"user.data.update"},
			check: true,
		},
		{
			name:  "success two level *",
			list:  types.Permissions{"user.*"},
			check: true,
		},
		{
			name:  "success three level *",
			list:  types.Permissions{"user.data.*"},
			check: true,
		},
		{
			name:  "fail",
			list:  types.Permissions{"user.ban"},
			check: false,
		},
		{
			name:  "fail2",
			list:  types.Permissions{"user.ban.*"},
			check: false,
		},
	}

	for _, datum := range data {
		t.Run(datum.name, func(tt *testing.T) {
			if types.HasOnePermission(datum.list, "user.data.update") != datum.check {
				t.Error("permission check fail:", datum.name)
			}
		})
	}
}
