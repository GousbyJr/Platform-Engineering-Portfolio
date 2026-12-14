package registry

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		app     Application
		wantErr bool
	}{
		{"valid", Application{"orders-api", "checkout", 2}, false},
		{"empty name", Application{"", "checkout", 2}, true},
		{"blank owner", Application{"orders-api", " ", 2}, true},
		{"zero replicas", Application{"orders-api", "checkout", 0}, true},
		{"too many replicas", Application{"orders-api", "checkout", 11}, true},
		{"upper boundary", Application{"orders-api", "checkout", 10}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Validate(tt.app); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, want error = %v", err, tt.wantErr)
			}
		})
	}
}
