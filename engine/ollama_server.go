// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/internal/proc"
)

var dialTimeout = net.DialTimeout

// startCommand builds the background server command; a variable so the
// reaping path can be exercised without a real Ollama install.
var startCommand = exec.Command

// ollamaStartWait is how long EnsureOllamaRunning waits for a server it
// started to answer; a variable so tests need not wait the full time.
var ollamaStartWait = func() time.Duration { return 3 * time.Second }

// IsOnline probes public DNS endpoints with a short timeout to check for network connectivity.
var IsOnline = func() bool {
	conn, err := dialTimeout("tcp", "1.1.1.1:53", 300*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		return true
	}
	conn2, err2 := dialTimeout("tcp", "8.8.8.8:53", 300*time.Millisecond)
	if err2 == nil {
		_ = conn2.Close()
		return true
	}
	return false
}

// probeClient builds the bounded clients used for health and model queries.
// A factory lets tests verify deadlines without waiting for a network timeout.
var probeClient = func(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// IsOllamaRunning reports whether a local Ollama server is responding at host.
func IsOllamaRunning(host string) bool {
	if host == "" {
		host = "http://127.0.0.1:11434"
	}
	u := strings.TrimRight(host, "/") + "/api/tags"
	client := probeClient(500 * time.Millisecond)
	resp, err := client.Get(u)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 500
}

// ollamaTag is one pulled model as /api/tags lists it; Size is its
// weights on disk, in bytes.
type ollamaTag struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// ollamaTags reads the models a local Ollama server at host has pulled.
func ollamaTags(host string) ([]ollamaTag, error) {
	client := probeClient(2 * time.Second)
	resp, err := client.Get(strings.TrimRight(host, "/") + "/api/tags")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama http %s", resp.Status)
	}
	var tags struct {
		Models []ollamaTag `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxErrorBodyBytes)).Decode(&tags); err != nil {
		return nil, fmt.Errorf("reading ollama's model list: %w", err)
	}
	return tags.Models, nil
}

// OllamaModels lists the models a local Ollama server at host has pulled,
// by the names Ollama gives them ("gemma3:4b", "qwen3:latest").
func OllamaModels(host string) ([]string, error) {
	tags, err := ollamaTags(host)
	names := make([]string, 0, len(tags))
	for _, m := range tags {
		names = append(names, m.Name)
	}
	return names, err
}

// OllamaModelSizes maps each pulled model to its size on disk, the least
// memory it takes once loaded.
func OllamaModelSizes(host string) (map[string]int64, error) {
	tags, err := ollamaTags(host)
	sizes := make(map[string]int64, len(tags))
	for _, m := range tags {
		sizes[m.Name] = m.Size
	}
	return sizes, err
}

// UnloadOllama asks the Ollama server at host to free model's memory now,
// rather than when its keep-alive ends.
func UnloadOllama(host, model string) error {
	body, _ := json.Marshal(map[string]any{"model": model, "keep_alive": 0})
	resp, err := probeClient(10*time.Second).Post(strings.TrimRight(host, "/")+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama http %s", resp.Status)
	}
	return nil
}

// EnsureOllamaRunning checks if Ollama is running at host. If not, it attempts to launch
// `ollama serve` in the background and waits up to ollamaStartWait for it to become
// responsive. A server it starts that never answers is stopped again, so a wrong
// host cannot leave an orphaned server behind every run.
func EnsureOllamaRunning(host string) error {
	if IsOllamaRunning(host) {
		return nil
	}
	if err := checkAutostartHost(host); err != nil {
		return err
	}
	if !available("ollama") {
		return fmt.Errorf("ollama is not installed on PATH; please install Ollama from https://ollama.com")
	}
	cmd := startCommand("ollama", "serve")
	proc.Detach(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start 'ollama serve': %w", err)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	if waitForOllama(host, ollamaStartWait()) {
		return nil
	}
	stopUnanswered(cmd, exited)
	return fmt.Errorf("started 'ollama serve' but server at %s did not respond within %s", host, ollamaStartWait())
}

func checkAutostartHost(host string) error {
	u, err := url.Parse(host)
	if err == nil && u.Port() == "0" {
		return fmt.Errorf("ollama host %s uses port 0, so a started server could never be reached; set a real port", host)
	}
	return nil
}

var pollSleep = time.Sleep

func waitForOllama(host string, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		pollSleep(250 * time.Millisecond)
		if IsOllamaRunning(host) {
			return true
		}
	}
	return false
}

func stopUnanswered(cmd *exec.Cmd, exited <-chan struct{}) {
	_ = cmd.Process.Kill()
	limit := time.After(2 * time.Second)
	select {
	case <-exited:
	case <-limit:
	}
}
