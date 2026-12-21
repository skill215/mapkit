// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Generate a reviewable public Go API baseline from compiler export data.
// SPDX-AI-Date: 2026-12-21

// Command apicheck prints the public API from the repository root.
// It uses the Go toolchain and the project's existing module graph.
package main

import (
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"
)

const module = "github.com/skill215/mapkit"

func main() {
	base := load("")
	linux := load("mapkit_sctp")
	for _, file := range []string{"docs/api-v0.1.0.md", "docs/api-v0.2.0.md", "docs/api-v0.3.0.md"} {
		released, err := os.ReadFile(file)
		if err != nil {
			log.Fatal(err)
		}
		if err := checkReleased(string(released), base, linux); err != nil {
			log.Fatalf("%s: %v", file, err)
		}
	}
	for line := range base {
		if !linux[line] {
			log.Fatalf("optional driver changed the default API: %s", line)
		}
		delete(linux, line)
	}
	if len(linux) == 0 {
		log.Fatal("missing Linux driver API")
	}
	fmt.Print(header)
	printLines(base)
	fmt.Print("\n" + linuxHeading + "\n\n")
	printLines(linux)
}

type lines map[string]bool

const linuxHeading = "## Additional Linux declarations with mapkit_sctp"

// Check both builds before emitting the new inventory. A change to a
// released signature must fail even if the candidate file is regenerated.
func checkReleased(text string, base, linux lines) error {
	common, optional, ok := strings.Cut(text, linuxHeading)
	if !ok {
		return fmt.Errorf("missing Linux section in released API")
	}
	for _, section := range []struct {
		text  string
		build lines
	}{{common, base}, {optional, linux}} {
		count := 0
		for line := range strings.Lines(section.text) {
			line = strings.TrimSpace(line)
			if !strings.Contains(line, " | ") {
				continue
			}
			if !section.build[line] {
				return fmt.Errorf("missing released declaration: %s", line)
			}
			count++
		}
		if count == 0 {
			return fmt.Errorf("empty released API section")
		}
	}
	return nil
}

func printLines(set lines) {
	keys := make([]string, 0, len(set))
	for line := range set {
		keys = append(keys, line)
	}
	slices.Sort(keys)
	fmt.Println("```text")
	for _, line := range keys {
		fmt.Println(line)
	}
	fmt.Println("```")
}

// Ask Go which packages and files belong to each build. The export data
// includes resolved constant values and methods promoted by embedding.
func load(tags string) lines {
	cmd := exec.Command("go", "list", "-mod=readonly", "-export", "-deps", "-tags="+tags,
		"-f", "{{.ImportPath}}\t{{.Name}}\t{{.Export}}", "./...")
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "GOWORK=off", "GOFLAGS=")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	files := map[string]string{}
	var public []string
	for line := range strings.Lines(string(data)) {
		parts := strings.SplitN(strings.TrimSuffix(line, "\n"), "\t", 3)
		if len(parts) != 3 {
			log.Fatalf("invalid go list record %q", line)
		}
		path := parts[0]
		files[path] = parts[2]
		if (path == module || strings.HasPrefix(path, module+"/")) && parts[1] != "main" && !strings.Contains(path+"/", "/internal/") {
			public = append(public, path)
		}
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(files[path])
	})
	out := lines{}
	for _, path := range public {
		pkg, err := imp.Import(path)
		if err != nil {
			log.Fatal(err)
		}
		record(out, pkg)
	}
	return out
}

func record(out lines, pkg *types.Package) {
	qual := func(p *types.Package) string {
		if p == pkg {
			return ""
		}
		return strings.TrimPrefix(p.Path(), module+"/")
	}
	prefix := strings.TrimPrefix(pkg.Path(), module+"/")
	if prefix == module {
		prefix = "mapkit"
	}
	add := func(line string) { out[prefix+" | "+line] = true }
	add("package " + pkg.Name())
	for _, name := range pkg.Scope().Names() {
		obj := pkg.Scope().Lookup(name)
		if !obj.Exported() {
			continue
		}
		line := types.ObjectString(obj, qual)
		if c, ok := obj.(*types.Const); ok {
			line += " = " + c.Val().ExactString()
		}
		tn, ok := obj.(*types.TypeName)
		if !ok || tn.IsAlias() {
			add(line)
			continue
		}
		n := tn.Type().(*types.Named)
		if st, ok := n.Underlying().(*types.Struct); ok {
			line = structLine(line, st, qual)
		}
		add(line)
		if _, ok := n.Underlying().(*types.Interface); ok {
			continue // The declaration already includes the interface methods.
		}
		value := types.NewMethodSet(n)
		ptr := types.NewMethodSet(types.NewPointer(n))
		for i := range ptr.Len() {
			sel := ptr.At(i)
			m := sel.Obj()
			if !m.Exported() {
				continue
			}
			receiver := name
			if value.Lookup(pkg, m.Name()) == nil {
				receiver = "*" + receiver
			}
			sig := strings.TrimPrefix(types.TypeString(sel.Type(), qual), "func")
			add("func (" + receiver + ") " + m.Name() + sig)
		}
	}
}

// Hide private implementation fields but retain public order, field tags
// and whether callers can compare the value.
func structLine(line string, st *types.Struct, qual types.Qualifier) string {
	var fields []*types.Var
	var tags []string
	for i := range st.NumFields() {
		if f := st.Field(i); f.Exported() {
			fields = append(fields, f)
			tags = append(tags, st.Tag(i))
		}
	}
	head, _, ok := strings.Cut(line, " struct{")
	if !ok {
		log.Fatalf("unexpected struct declaration %q", line)
	}
	line = head + " " + types.TypeString(types.NewStruct(fields, tags), qual)
	if len(fields) < st.NumFields() {
		line += " [private fields]"
	}
	if types.Comparable(st) {
		line += " [comparable]"
	}
	return line
}

const header = `<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Generated v0.4.0 public API inventory.
SPDX-AI-Date: 2026-12-21
-->

# v0.4.0 public API

Generated by [apicheck](../internal/apicheck/main.go) with the pinned
Go toolchain for Linux amd64. Includes the [v0.1.0 declarations](api-v0.1.0.md),
[the v0.2.0 API](api-v0.2.0.md), [the v0.3.0 API](api-v0.3.0.md),
[direct lookups and lab MO](roadmap/v0.4.0.md), [K9–K11 associations](roadmap/v0.3.0-acceptance.md),
[directional DATA RC](sigtran-ipsp.md#explicit-data-rc-selection),
[K12 SRI reply policies](srism-absent.md), [call identity](call-identity.md), [discard diagnostics](diagnostics.md)
and [single-ended SIGTRAN](sigtran-endpoint.md).
Each line starts with the package.
Method receivers show availability on a value or only on a pointer.
Aliases share the methods of their targets. Private struct fields are
omitted. This inventory checks declarations. The [validation suite](validation.md)
checks the protocol and runtime contracts.

## Default build

`
