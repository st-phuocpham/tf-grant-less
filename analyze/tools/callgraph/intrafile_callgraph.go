package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func exprToName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return exprToName(t.X)
	case *ast.SelectorExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name + "." + t.Sel.Name
		}
		return t.Sel.Name
	default:
		return ""
	}
}

func calleeBaseName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		// include the package/type prefix if present (e.g., pkg.Func)
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name + "." + t.Sel.Name
		}
		return t.Sel.Name
	default:
		return ""
	}
}

func main() {
	out := flag.String("o", "-", "output DOT file path (default stdout)")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintf(os.Stderr, "usage: intrafile_callgraph [-o out.dot] <file.go>\n")
		os.Exit(2)
	}
	pathArg := flag.Arg(0)
	fset := token.NewFileSet()

	var files []*ast.File
	fi, err := os.Stat(pathArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "path error %s: %s\n", pathArg, err)
		os.Exit(1)
	}
	if fi.IsDir() {
		// parse all .go files (skip _test.go)
		dirEntries, err := os.ReadDir(pathArg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read dir %s: %s\n", pathArg, err)
			os.Exit(1)
		}
		for _, de := range dirEntries {
			name := de.Name()
			if de.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			p := filepath.Join(pathArg, name)
			f, err := parser.ParseFile(fset, p, nil, 0)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to parse %s: %s\n", p, err)
				os.Exit(1)
			}
			files = append(files, f)
		}
	} else {
		f, err := parser.ParseFile(fset, pathArg, nil, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to parse %s: %s\n", pathArg, err)
			os.Exit(1)
		}
		files = append(files, f)
	}

	fullNames := map[string]bool{}
	shortNames := map[string]bool{}
	funcDecls := map[string]*ast.FuncDecl{}
	// collect external callees we discovered
	externalCallees := map[string]bool{}

	for _, node := range files {
		for _, decl := range node.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name == nil {
				continue
			}
			name := fd.Name.Name
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				recv := exprToName(fd.Recv.List[0].Type)
				if recv != "" {
					name = recv + "." + name
				}
			}
			fullNames[name] = true
			parts := strings.Split(name, ".")
			short := parts[len(parts)-1]
			shortNames[short] = true
			funcDecls[name] = fd
		}
	}

	edges := map[string]map[string]bool{}

	for caller, fd := range funcDecls {
		if fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			ce, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := calleeBaseName(ce.Fun)
			if name == "" {
				return true
			}
			// If it's a defined function in this file, link to that
			if fullNames[name] {
				if edges[caller] == nil {
					edges[caller] = map[string]bool{}
				}
				edges[caller][name] = true
				return true
			}
			// If it's a short method name, map to matching defined funcs
			if shortNames[name] {
				for fn := range fullNames {
					if strings.HasSuffix(fn, "."+name) || fn == name {
						if edges[caller] == nil {
							edges[caller] = map[string]bool{}
						}
						edges[caller][fn] = true
					}
				}
			}
			// Otherwise record it as an external callee node and link to it
			externalCallees[name] = true
			if edges[caller] == nil {
				edges[caller] = map[string]bool{}
			}
			edges[caller][name] = true
			return true
		})
	}

	nodes := []string{}
	for n := range fullNames {
		nodes = append(nodes, n)
	}
	for n := range externalCallees {
		if !fullNames[n] {
			nodes = append(nodes, n)
		}
	}
	sort.Strings(nodes)

	var w *os.File
	if *out == "-" {
		w = os.Stdout
	} else {
		dir := filepath.Dir(*out)
		if dir != "." {
			_ = os.MkdirAll(dir, 0o755)
		}
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", *out, err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	fmt.Fprintln(w, "digraph G {")
	fmt.Fprintln(w, "  rankdir=LR;")
	for _, n := range nodes {
		label := n
		label = strings.ReplaceAll(label, "\n", "\\n")
		fmt.Fprintf(w, "  \"%s\" [label=\"%s\"];\n", n, label)
	}

	sortedCallers := []string{}
	for c := range edges {
		sortedCallers = append(sortedCallers, c)
	}
	sort.Strings(sortedCallers)
	for _, c := range sortedCallers {
		callees := []string{}
		for cal := range edges[c] {
			callees = append(callees, cal)
		}
		sort.Strings(callees)
		for _, cal := range callees {
			fmt.Fprintf(w, "  \"%s\" -> \"%s\";\n", c, cal)
		}
	}
	fmt.Fprintln(w, "}")
}
