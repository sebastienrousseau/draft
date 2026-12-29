// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
)

// limitedAgent is an ACP agent whose every turn ends in a rate limit.
const limitedAgent = `#!/bin/sh
while read -r line; do
  id=$(printf '%s' "$line" | sed -n 's/.*"id":\([0-9][0-9]*\).*/\1/p')
  case "$line" in
    *'"initialize"'*) echo '{"jsonrpc":"2.0","id":'"$id"',"result":{"protocolVersion":1}}' ;;
    *'"session/new"'*) echo '{"jsonrpc":"2.0","id":'"$id"',"result":{"sessionId":"s"}}' ;;
    *'"session/prompt"'*) echo '{"jsonrpc":"2.0","id":'"$id"',"error":{"code":-32029,"message":"rate limit"}}' ;;
  esac
done
`

// An ACP agent reports a rate limit as a protocol error, with no HTTP answer
// behind it to read a delay from. Looking for one crashed draft (F127).
func TestARateLimitFromAnACPAgentIsRetried(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake agent is a shell script")
	}
	bin := filepath.Join(t.TempDir(), "limited-agent")
	if err := os.WriteFile(bin, []byte(limitedAgent), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := engine.Register(engine.Provider{Name: "limited-acp", Bin: bin, ACP: true, Experimental: true}); err != nil {
		t.Fatal(err)
	}
	agent, ok := engine.NewACP("limited-acp", config.Config{CallTimeout: 10 * time.Second})
	if !ok {
		t.Fatal("the fake agent is not an ACP provider")
	}
	t.Cleanup(func() { _ = agent.Close() })
	_, err := agent.Generate(context.Background(), engine.Request{Prompt: "hello"})
	if got := engine.Classify(err); got != engine.RateLimited {
		t.Fatalf("the agent's error is %v (%v), want rate limited", got, err)
	}
	if wait, retry := retryWait(err); !retry || wait != defaultRateLimitWait {
		t.Errorf("retryWait = %v, %v; want %v and a retry", wait, retry, defaultRateLimitWait)
	}
}
