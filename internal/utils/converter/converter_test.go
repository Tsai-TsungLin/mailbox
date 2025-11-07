package converter

import (
	"testing"
)

func TestToNullString(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		expected bool // 是否應該有效
	}{
		{
			name:     "有效字串",
			input:    stringPtr("test"),
			expected: true,
		},
		{
			name:     "空字串",
			input:    stringPtr(""),
			expected: false,
		},
		{
			name:     "nil指標",
			input:    nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToNullString(tt.input)

			if result.Valid != tt.expected {
				t.Errorf("ToNullString() Valid = %v, want %v", result.Valid, tt.expected)
			}

			if tt.expected && result.String != *tt.input {
				t.Errorf("ToNullString() String = %v, want %v", result.String, *tt.input)
			}
		})
	}
}

func TestToNullInt16(t *testing.T) {
	tests := []struct {
		name     string
		input    *int32
		expected bool // 是否應該有效
	}{
		{
			name:     "有效數值",
			input:    int32Ptr(123),
			expected: true,
		},
		{
			name:     "零值",
			input:    int32Ptr(0),
			expected: true,
		},
		{
			name:     "nil指標",
			input:    nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToNullInt16(tt.input)

			if result.Valid != tt.expected {
				t.Errorf("ToNullInt16() Valid = %v, want %v", result.Valid, tt.expected)
			}

			if tt.expected && result.Int16 != int16(*tt.input) {
				t.Errorf("ToNullInt16() Int16 = %v, want %v", result.Int16, int16(*tt.input))
			}
		})
	}
}

func TestToNullUUID(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		expected bool // 是否應該有效
	}{
		{
			name:     "有效UUID",
			input:    stringPtr("550e8400-e29b-41d4-a716-446655440000"),
			expected: true,
		},
		{
			name:     "無效UUID",
			input:    stringPtr("invalid-uuid"),
			expected: false,
		},
		{
			name:     "空字串",
			input:    stringPtr(""),
			expected: false,
		},
		{
			name:     "nil指標",
			input:    nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToNullUUID(tt.input)

			if result.Valid != tt.expected {
				t.Errorf("ToNullUUID() Valid = %v, want %v", result.Valid, tt.expected)
			}
		})
	}
}

func TestToNullTimeFromString(t *testing.T) {
	tests := []struct {
		name     string
		input    *string
		expected bool // 是否應該有效
	}{
		{
			name:     "有效日期",
			input:    stringPtr("2023-12-25"),
			expected: true,
		},
		{
			name:     "無效日期格式",
			input:    stringPtr("2023/12/25"),
			expected: false,
		},
		{
			name:     "無效日期",
			input:    stringPtr("invalid-date"),
			expected: false,
		},
		{
			name:     "空字串",
			input:    stringPtr(""),
			expected: false,
		},
		{
			name:     "nil指標",
			input:    nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToNullTimeFromString(tt.input)

			if result.Valid != tt.expected {
				t.Errorf("ToNullTimeFromString() Valid = %v, want %v", result.Valid, tt.expected)
			}
		})
	}
}

func TestToNullInt16FromEnum(t *testing.T) {
	type TestEnum int32

	tests := []struct {
		name     string
		input    *TestEnum
		expected bool // 是否應該有效
	}{
		{
			name:     "有效枚舉",
			input:    (*TestEnum)(int32Ptr(1)),
			expected: true,
		},
		{
			name:     "零值枚舉",
			input:    (*TestEnum)(int32Ptr(0)),
			expected: true,
		},
		{
			name:     "nil指標",
			input:    nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToNullInt16FromEnum(tt.input)

			if result.Valid != tt.expected {
				t.Errorf("ToNullInt16FromEnum() Valid = %v, want %v", result.Valid, tt.expected)
			}

			if tt.expected && result.Int16 != int16(*tt.input) {
				t.Errorf("ToNullInt16FromEnum() Int16 = %v, want %v", result.Int16, int16(*tt.input))
			}
		})
	}
}

func TestStringPtr(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "普通字串",
			input:    "test",
			expected: "test",
		},
		{
			name:     "空字串",
			input:    "",
			expected: "",
		},
		{
			name:     "中文字串",
			input:    "測試",
			expected: "測試",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StringPtr(tt.input)

			if result == nil {
				t.Errorf("StringPtr() returned nil")
				return
			}

			if *result != tt.expected {
				t.Errorf("StringPtr() = %v, want %v", *result, tt.expected)
			}
		})
	}
}

// 輔助函數
func stringPtr(s string) *string {
	return &s
}

func int32Ptr(i int32) *int32 {
	return &i
}
