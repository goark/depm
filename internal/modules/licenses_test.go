package modules

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFindLicenseContext(t *testing.T) {
	license, err := os.ReadFile(filepath.Join("..", "..", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	if err := root.WriteFile("LICENSE", license, 0600); err != nil {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{name: "background", ctx: context.Background(), want: "Apache-2.0"},
		{name: "nil", ctx: nil, want: "Apache-2.0"},
		{name: "cancelled", ctx: cancelled, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FindLicense(tt.ctx, dir); got != tt.want {
				t.Errorf("FindLicense() = %q, want %q", got, tt.want)
			}
		})
	}
}
