// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Regression tests for the public declaration baseline.
// SPDX-AI-Date: 2026-12-17

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"strings"
	"testing"
)

func declarations(t *testing.T, source string) lines {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check(module+"/fixture", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := lines{}
	record(got, pkg)
	return got
}

func TestReleasedDeclarations(t *testing.T) {
	const common = "pkg | func Start()"
	const driver = "pkg | func Connect()"
	const baseline = common + "\n" + linuxHeading + "\n" + driver
	base := lines{common: true, "pkg | func Info()": true}
	linux := lines{driver: true, common: true}
	if err := checkReleased(baseline, base, linux); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{common, linuxHeading, common + linuxHeading,
		strings.Replace(baseline, "Start()", "Start(int)", 1),
		strings.Replace(baseline, "Connect()", "Connect(int)", 1),
		driver + "\n" + linuxHeading + "\n" + common} {
		if checkReleased(invalid, base, linux) == nil {
			t.Fatalf("accepted incompatible baseline %q", invalid)
		}
	}
}

func TestPublicSurface(t *testing.T) {
	const src = `package fixture
	const First = 1 << 2
	type base struct{}
	func (base) Shared() {}
	type Handle struct {base; ID int; hidden bool}
	func (*Handle) Close() {}
	type Ref = Handle
	`
	original := declarations(t, src)
	want := lines{
		"fixture | package fixture":                                          true,
		"fixture | const First untyped int = 4":                              true,
		"fixture | type Handle struct{ID int} [private fields] [comparable]": true,
		"fixture | type Ref = Handle":                                        true,
		"fixture | func (Handle) Shared()":                                   true,
		"fixture | func (*Handle) Close()":                                   true,
	}
	if !maps.Equal(original, want) {
		t.Fatalf("unexpected surface: %v", original)
	}
	if !maps.Equal(original, declarations(t, strings.ReplaceAll(src, "hidden bool", "other uint64"))) {
		t.Fatal("private storage name or type leaked")
	}
	for _, change := range [][2]string{
		{"hidden bool", "hidden []byte"},
		{"1 << 2", "1 << 3"},
		{"ID int", "ID uint64"},
		{"Shared()", "Shared(int)"},
		{"(*Handle)", "(Handle)"},
		{"Ref = Handle", "Ref Handle"},
	} {
		if maps.Equal(original, declarations(t, strings.ReplaceAll(src, change[0], change[1]))) {
			t.Errorf("missed change %q to %q", change[0], change[1])
		}
	}
}
