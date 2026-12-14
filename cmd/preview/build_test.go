package main

import (
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
)

func TestNPMCommand(t *testing.T) {
	tests := []struct {
		name string
		goos string
		want string
	}{
		{
			name: "npx",
			goos: "darwin",
			want: "npx",
		},
		{
			name: "npm",
			goos: "linux",
			want: "npm",
		},
		{
			name: "npx",
			goos: "windows",
			want: "npx.cmd",
		},
		{
			name: "npm",
			goos: "windows",
			want: "npm.cmd",
		},
	}
	for _, tt := range tests {
		t.Run(tt.goos+"/"+tt.name, func(t *testing.T) {
			assert.Check(t, cmp.Equal(npmCommand(tt.name, tt.goos), tt.want))
		})
	}
}
