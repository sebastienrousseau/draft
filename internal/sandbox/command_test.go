// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package sandbox

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommandConfinesOffline(t *testing.T) {
	if err := Check(); errors.Is(err, ErrUnsupported) {
		t.Skip(err)
	}
	addr := listen(t)
	online := Command(context.Background(), dialer(addr).Path, "-test.run=^$")
	online.Env = dialer(addr).Env
	if err := online.Run(); err != nil {
		t.Fatalf("online helper could not dial %s: %v", addr, err)
	}
	cmd := Command(Offline(context.Background()), dialer(addr).Path, "-test.run=^$")
	cmd.Env = dialer(addr).Env
	err := cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); !ok || exit.ExitCode() != 3 {
		t.Fatalf("offline helper: %v, want exit status 3 (could not dial %s)", err, addr)
	}
}

// unconfined are the files allowed to start a process without Command,
// each with the reason an offline run never reaches it.
var unconfined = map[string]string{
	"internal/sandbox/sandbox.go": "Command itself, and Check's probe, which confines its own process",
	"engine/session.go":           "session CLIs: OfflineConflicts refuses every engine but Ollama",
	"engine/providers.go":         "ACP agents, refused offline like session CLIs",
	"engine/ollama_server.go":     "`ollama serve`, the user's own server, which draft talks to over loopback",
}

// A helper started with exec.Command would run with the network in an
// offline run; this holds every package to building its helpers with
// Command, so a new call site cannot forget.
func TestEveryHelperIsBuiltByCommand(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if _, ok := unconfined[rel]; ok {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if ok && isIdent(sel.X, "exec") && strings.HasPrefix(sel.Sel.Name, "Command") {
				t.Errorf("%s: exec.%s starts a helper unconfined; use sandbox.Command", fset.Position(sel.Pos()), sel.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}
