//go:build !darwin && !linux && !windows

package toolrun

func executionDomain() string { return "" }
