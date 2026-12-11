package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// npmCommand returns the executable name for an npm tool. On Windows, npm
// and npx are .cmd scripts.
func npmCommand(name, goos string) string {
	if goos == "windows" {
		return name + ".cmd"
	}
	return name
}

// build runs one rebuild of the site. When ui is true it rebuilds the UI
// bundle first.
func build(ctx context.Context, ui bool) error {
	start := time.Now()
	if ui {
		log.Print("building UI bundle")
		if err := runCommand(ctx, npmCommand("npm", runtime.GOOS), "run", "build:ui"); err != nil {
			log.Printf("UI build failed: %v", err)
			return err
		}
	}
	log.Print("building docs")
	if err := runCommand(ctx, npmCommand("npx", runtime.GOOS), "gulp", "build:docs"); err != nil {
		log.Printf("docs build failed: %v", err)
		return err
	}
	log.Printf("build finished in %s", time.Since(start).Round(100*time.Millisecond))
	return nil
}

func runCommand(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// On Ctrl+C, ask the build to stop before killing it. Windows does not
	// support sending an interrupt, so it kills the process instead.
	cmd.Cancel = func() error {
		if runtime.GOOS == "windows" {
			return cmd.Process.Kill()
		}
		return cmd.Process.Signal(os.Interrupt)
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd.Run()
}
