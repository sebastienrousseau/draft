// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// standIn makes offlineCheck return err for the test's length.
func standIn(t *testing.T, err error) {
	t.Helper()
	old := offlineCheck
	t.Cleanup(func() { offlineCheck = old })
	offlineCheck = func() error { return err }
}

func offlineConfig() config.Config {
	return config.Config{Offline: true, Engine: config.EngineOllama, OllamaHost: config.OllamaHost, OCR: config.OCR{URL: config.OllamaHost + "/v1"}}
}

func TestOfflineRefusesWhatNeedsTheNetwork(t *testing.T) {
	standIn(t, nil)
	cfg := offlineConfig()
	cfg.Engine, cfg.References.Resolve = "claude", true
	var stderr strings.Builder
	if code := checkOffline(cfg, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	for _, want := range []string{"draft: --offline: --engine / DRAFT_ENGINE is claude", "draft: --offline: --resolve-refs"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr %q lacks %q", stderr.String(), want)
		}
	}
}

// A machine that cannot confine a helper refuses before any work, rather
// than run with the network and call it offline.
func TestOfflineRefusesAMachineThatCannotEnforceIt(t *testing.T) {
	standIn(t, sandbox.ErrUnsupported)
	var stderr strings.Builder
	if code := checkOffline(offlineConfig(), &stderr); code != 2 || !strings.Contains(stderr.String(), "--offline cannot be enforced on this machine") {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
}

func TestOfflineAcceptsALocalRun(t *testing.T) {
	standIn(t, errors.New("never asked"))
	online := offlineConfig()
	online.Offline = false
	if code := checkOffline(online, &strings.Builder{}); code != 0 {
		t.Fatalf("an online run: exit %d", code)
	}
	standIn(t, nil)
	if code := checkOffline(offlineConfig(), &strings.Builder{}); code != 0 {
		t.Fatalf("a local offline run: exit %d", code)
	}
}

// The whole command refuses, not only checkOffline: the check is wired
// into the path every run takes.
func TestRunRefusesAnOfflineRunWithACloudEngine(t *testing.T) {
	standIn(t, nil)
	_, full := sourceFile(t, "paper.txt")
	var stderr strings.Builder
	if code := run([]string{"--offline", "--engine", "claude", full}, &strings.Builder{}, &stderr); code != 2 || !strings.Contains(stderr.String(), "is claude, which is not local") {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
}

func TestOfflineFetchesNoRemoteSource(t *testing.T) {
	serveRemote(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("offline run fetched %s", r.URL)
	})
	cfg, _ := sourceFile(t, "a.pdf")
	cfg.Offline = true
	_, _, err := locateSources(cfg, []string{"2604.05018"})
	if err == nil || !strings.Contains(err.Error(), "--offline downloads nothing") {
		t.Fatalf("err = %v", err)
	}
}

// The TUI's engine picker replaces the configured engine, so offline it
// would let a cloud provider be chosen; it is not shown.
func TestOfflineOffersNoEngineChoice(t *testing.T) {
	for _, c := range []struct {
		engine  string
		offline bool
		want    bool
	}{{"", false, true}, {"ollama", false, false}, {"", true, false}} {
		o := options{flags: config.Flags{Engine: c.engine}}
		if got := offersEngineChoice(o, config.Config{Offline: c.offline}); got != c.want {
			t.Errorf("engine %q offline %v: %v, want %v", c.engine, c.offline, got, c.want)
		}
	}
}

func TestJobContextIsOfflineForAnOfflineRun(t *testing.T) {
	for _, offline := range []bool{false, true} {
		ctx, stop := jobContext(config.Config{Offline: offline}, io.Discard)
		if sandbox.IsOffline(ctx) != offline {
			t.Errorf("offline %v: context offline %v", offline, sandbox.IsOffline(ctx))
		}
		stop()
	}
}

func TestDoctorReportsOfflineEnforcement(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{nil, "ok  offline"},
		{sandbox.ErrUnsupported, "--  offline"},
	} {
		p := healthyProbes()
		p.offline = func() error { return c.err }
		var out strings.Builder
		runDoctor(doctorConfig(t), p, &out)
		if !strings.Contains(out.String(), c.want) {
			t.Errorf("err %v: doctor output lacks %q:\n%s", c.err, c.want, out.String())
		}
	}
}

func TestAnOfflineReviewKeepsTheArticlesShape(t *testing.T) {
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_SKELETON", "")
	write := options{flags: config.Flags{Offline: true}}
	review := options{flags: config.Flags{Offline: true}, reviewPath: "article.md"}
	if w, r := write.config().Skeleton.Name, review.config().Skeleton.Name; w != "digest" || r != "article" {
		t.Errorf("offline shapes: writing %q, reviewing %q, want digest and article", w, r)
	}
}
