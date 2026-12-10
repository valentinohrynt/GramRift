//go:build !linux && !windows

package main
func platformMetrics(dir string)map[string]any{return map[string]any{}}
