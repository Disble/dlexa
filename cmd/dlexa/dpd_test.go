package main

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
)

func TestDPDCommandRoutesExplicitDPDModule(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}
	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "solo", "--format", "json", "--no-cache"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.executedModule != commandDPD {
		t.Fatalf(moduleWantDPDFormat, runtime.executedModule)
	}
	if !reflect.DeepEqual(runtime.request, modules.Request{Query: "solo", Format: "json", NoCache: true, Args: []string{"solo"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindFullArticle}}) {
		t.Fatalf("request = %#v", runtime.request)
	}
}

func TestDPDCommandRendersMarkdownHelp(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}
	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "--help"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.help.Command != "dlexa dpd" || !bytes.Contains(stdout.Bytes(), []byte("# Ayuda: dlexa dpd")) {
		t.Fatalf("help envelope = %#v stdout=%q", runtime.help, stdout.String())
	}
}

func TestDPDCommandHelpDocumentsDeepLinksAndExcerptUsage(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}

	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "--help"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}

	for _, want := range [][]byte{
		[]byte("dlexa dpd llamada de nota#S138516001942700104"),
		[]byte("dlexa dpd coma --excerpt relativo"),
	} {
		if !bytes.Contains(stdout.Bytes(), want) {
			t.Fatalf("stdout=%q missing %q", stdout.String(), string(want))
		}
	}
}

func TestDPDCommandTurnsMissingArgsIntoSyntaxFallback(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}
	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.syntaxErr == nil || !bytes.Contains(stdout.Bytes(), []byte("Nivel 1 · Syntax")) {
		t.Fatalf("syntax err = %v stdout=%q", runtime.syntaxErr, stdout.String())
	}
	if got := runtime.syntaxSyntax; got != syntaxDPD {
		t.Fatalf("syntax = %q, want %q", got, syntaxDPD)
	}
}

func TestDPDSearchSubcommandRoutesSemanticSearchModuleWithDPDSource(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}
	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, commandSearch, "Abu", "Dhabi", "--format", "json", "--no-cache"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.executedModule != "search" {
		t.Fatalf("module = %q, want search", runtime.executedModule)
	}
	if !reflect.DeepEqual(runtime.request, modules.Request{Query: "Abu Dhabi", Format: "json", NoCache: true, Args: []string{"Abu", "Dhabi"}, Sources: []string{"dpd"}}) {
		t.Fatalf("request = %#v", runtime.request)
	}
}

func TestDPDCommandRoutesDeepLinkQueryToDPDModule(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}

	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "llamada", "de", "nota#S138516001942700104"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.executedModule != commandDPD {
		t.Fatalf(moduleWantDPDFormat, runtime.executedModule)
	}
	if !reflect.DeepEqual(runtime.request, modules.Request{Query: "llamada de nota", Args: []string{"llamada", "de", "nota#S138516001942700104"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S138516001942700104"}}) {
		t.Fatalf("request = %#v", runtime.request)
	}
}

func TestDPDCommandAcceptsSingleExcerptFlag(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}

	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "coma", "--excerpt", "relativo"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.executedModule != commandDPD {
		t.Fatalf(moduleWantDPDFormat, runtime.executedModule)
	}
	if runtime.syntaxErr != nil {
		t.Fatalf("syntax err = %v", runtime.syntaxErr)
	}
	if runtime.request.Query != "coma" {
		t.Fatalf("query = %q, want coma", runtime.request.Query)
	}
	if !reflect.DeepEqual(runtime.request.ArticleTarget, model.ArticleTarget{Kind: model.ArticleTargetKindExcerpt, ExcerptQuery: "relativo"}) {
		t.Fatalf("article target = %#v", runtime.request.ArticleTarget)
	}
}

func TestDPDCommandRejectsRepeatedExcerptFlag(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}

	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "coma", "--excerpt", "relativo", "--excerpt", "coma relativa"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.syntaxErr == nil {
		t.Fatal("expected syntax fallback")
	}
	if runtime.syntaxSyntax != syntaxDPD {
		t.Fatalf("syntax = %q, want %q", runtime.syntaxSyntax, syntaxDPD)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("`--excerpt` acepta exactamente un valor")) {
		t.Fatalf("stdout=%q", stdout.String())
	}
}

func TestDPDCommandRejectsCanonicalURLInputWithGuidance(t *testing.T) {
	runtime := &stubRuntime{}
	stdout := &bytes.Buffer{}
	runtime.stdout = stdout
	stderr := &bytes.Buffer{}

	if err := executeRootCommand(context.Background(), runtime, stdout, stderr, []string{commandDPD, "https://www.rae.es/dpd/llamada%20de%20nota#S138516001942700104"}); err != nil {
		t.Fatalf(executeRootCommandErrorFormat, err)
	}
	if runtime.syntaxErr == nil {
		t.Fatal("expected syntax fallback")
	}
	if runtime.syntaxSyntax != syntaxDPD {
		t.Fatalf("syntax = %q, want %q", runtime.syntaxSyntax, syntaxDPD)
	}
	for _, want := range [][]byte{
		[]byte("no pegues la URL completa del DPD"),
		[]byte("dlexa dpd llamada de nota#S138516001942700104"),
	} {
		if !bytes.Contains(stdout.Bytes(), want) {
			t.Fatalf("stdout=%q missing %q", stdout.String(), string(want))
		}
	}
}
