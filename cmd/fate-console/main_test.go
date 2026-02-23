package main

import (
	"testing"

	"github.com/peterh/liner"
)

func TestLoadHistory_NonexistentFile(t *testing.T) {
	console := liner.NewLiner()
	defer console.Close()

	// Should not panic on a nonexistent file.
	loadHistory(console, "/tmp/fate-test-nonexistent-history")
}
