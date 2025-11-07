package crypto

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     string
	}{
		{
			name:     "普通密碼",
			password: "password123",
			want:     "ef92b778bafe771e89245b89ecbc08a44a4e166c06659911881f383d4473e94f",
		},
		{
			name:     "空密碼",
			password: "",
			want:     "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:     "中文密碼",
			password: "測試密碼",
			want:     "802ec1af30490a5a471396fd1e0d7a99ee009a4a1d0ab753bb2780ce38d5e728",
		},
		{
			name:     "特殊字符",
			password: "!@#$%^&*()",
			want:     "95ce789c5c9d18490972709838ca3a9719094bca3ac16332cfec0652b0236141",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HashPassword(tt.password)
			if got != tt.want {
				t.Errorf("HashPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVerifyPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
	}{
		{
			name:     "正確密碼",
			password: "password123",
			hash:     "ef92b778bafe771e89245b89ecbc08a44a4e166c06659911881f383d4473e94f",
			want:     true,
		},
		{
			name:     "錯誤密碼",
			password: "wrongpassword",
			hash:     "ef92b778bafe771e89245b89ecbc08a44a4e166c06659911881f383d4473e94f",
			want:     false,
		},
		{
			name:     "空密碼匹配",
			password: "",
			hash:     "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			want:     true,
		},
		{
			name:     "空密碼不匹配",
			password: "",
			hash:     "ef92b778bafe771e89245b89ecbc08a44a4e166c06659911881f383d4473e94f",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := VerifyPassword(tt.password, tt.hash)
			if got != tt.want {
				t.Errorf("VerifyPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashPasswordConsistency(t *testing.T) {
	password := "testpassword"

	// 多次哈希同一密碼應該產生相同結果
	hash1 := HashPassword(password)
	hash2 := HashPassword(password)
	hash3 := HashPassword(password)

	if hash1 != hash2 || hash2 != hash3 {
		t.Errorf("HashPassword() 結果不一致: %v, %v, %v", hash1, hash2, hash3)
	}
}

func TestHashPasswordLength(t *testing.T) {
	tests := []string{
		"",
		"a",
		"password",
		"verylongpasswordthatexceedsnormallegth",
		"特殊字符!@#$%^&*()",
	}

	for _, password := range tests {
		hash := HashPassword(password)
		// SHA-256 哈希值應該始終是 64 個字符
		if len(hash) != 64 {
			t.Errorf("HashPassword(%q) 長度 = %d, 期望 64", password, len(hash))
		}
	}
}
