package tpl

import (
	"testing"
)

func TestFuncMap(t *testing.T) {
	fm := FuncMap()

	expectedKeys := []string{
		"toCamel", "toLowerCamel", "toSnake", "toPackage",
		"toLower", "toUpper", "join", "contains",
	}
	for _, key := range expectedKeys {
		if _, ok := fm[key]; !ok {
			t.Errorf("FuncMap missing key %q", key)
		}
	}
}

func TestToCamel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"hyphen separated", "my-service", "MyService"},
		{"hyphen separated 2", "billing-engine", "BillingEngine"},
		{"underscore separated", "my_service", "MyService"},
		{"lowerCamelCase", "myService", "MyService"},
		{"UpperCamelCase", "MyService", "MyService"},
		{"single word", "billing", "Billing"},
		{"empty string", "", ""},
		{"with numbers", "api2go", "Api2go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToCamel(tt.input)
			if got != tt.want {
				t.Errorf("ToCamel(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestToLowerCamel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"hyphen separated", "my-service", "myService"},
		{"hyphen separated 2", "billing-engine", "billingEngine"},
		{"underscore separated", "my_service", "myService"},
		{"lowerCamelCase", "myService", "myService"},
		{"UpperCamelCase", "MyService", "myService"},
		{"single word", "billing", "billing"},
		{"empty string", "", ""},
		{"with numbers", "api2go", "api2go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToLowerCamel(tt.input)
			if got != tt.want {
				t.Errorf("ToLowerCamel(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestToSnake(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"hyphen separated", "my-service", "my_service"},
		{"hyphen separated 2", "billing-engine", "billing_engine"},
		{"underscore separated", "my_service", "my_service"},
		{"lowerCamelCase", "myService", "my_service"},
		{"UpperCamelCase", "MyService", "my_service"},
		{"single word", "billing", "billing"},
		{"empty string", "", ""},
		{"with numbers", "api2go", "api2go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToSnake(tt.input)
			if got != tt.want {
				t.Errorf("ToSnake(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestToPackage(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"hyphen separated", "my-service", "myservice"},
		{"hyphen separated 2", "billing-engine", "billingengine"},
		{"underscore separated", "my_service", "myservice"},
		{"lowerCamelCase", "myService", "myservice"},
		{"UpperCamelCase", "MyService", "myservice"},
		{"single word", "billing", "billing"},
		{"empty string", "", ""},
		{"with numbers", "api2go", "api2go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToPackage(tt.input)
			if got != tt.want {
				t.Errorf("ToPackage(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
