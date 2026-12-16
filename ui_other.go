//go:build !windows && !darwin

package main

func runUI(url, base string) bool { return false }
