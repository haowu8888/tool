//go:build !windows

package main

func mouseDown() bool { return false }

func markToolWindow(string) {}
