package main

import (
	"bytes"
	"context"
	"testing"
)

func runGTGCommand(t *testing.T, args ...string) (*stubRuntime, string) {
	t.Helper()
	runtime := &stubRuntime{}
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	runtime.stdout = stdout
	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, append([]string{commandGTG}, args...)); err != nil {
		t.Fatalf(unexpectedErrorFormat, err)
	}
	return runtime, stdout.String()
}

func TestGTGCommandRoutesMultiwordTerm(t *testing.T) {
	for _, args := range [][]string{{"complemento directo"}, {"complemento", "directo"}} {
		runtime, _ := runGTGCommand(t, args...)
		if runtime.executedModule != commandGTG || runtime.request.Query != "complemento directo" {
			t.Fatalf("args %q routed to %q with query %q", args, runtime.executedModule, runtime.request.Query)
		}
		if got := runtime.request.Sources; len(got) != 1 || got[0] != commandGTG {
			t.Fatalf("sources = %q, want [gtg]", got)
		}
	}
}

func TestGTGCommandRendersHelp(t *testing.T) {
	runtime, stdout := runGTGCommand(t, "--help")
	if runtime.help.Command != helpCommandGTG || runtime.help.Syntax != syntaxGTG {
		t.Fatalf("help = %#v", runtime.help)
	}
	if !bytes.Contains([]byte(stdout), []byte("# Ayuda: "+helpCommandGTG)) {
		t.Fatalf("stdout = %q, missing help header", stdout)
	}
}

func TestGTGCommandTurnsMissingTermIntoSyntaxFallback(t *testing.T) {
	runtime, _ := runGTGCommand(t)
	if runtime.syntaxErr == nil || runtime.syntaxSyntax != syntaxGTG {
		t.Fatalf("syntax error = %v, syntax = %q", runtime.syntaxErr, runtime.syntaxSyntax)
	}
	if runtime.executedModule != "" {
		t.Fatalf("module %q ran without a term", runtime.executedModule)
	}
}
