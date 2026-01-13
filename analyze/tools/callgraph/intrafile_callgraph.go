// intrafile_callgraph generates DOT format call graphs for Go source files.
// This tool analyzes Go source code to identify function definitions and their
// call relationships, then outputs a directed graph in DOT format that can be
// visualized with Graphviz.
//
// Usage:
//   intrafile_callgraph [-o output.dot] <file.go|directory>
//
// Features:
// - Analyzes individual Go files or entire directories
// - Handles both regular functions and method receivers
// - Identifies internal function calls and external dependencies
// - Outputs Graphviz DOT format for visualization

package main

import (
	"encoding/json"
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

// exprToName extracts a string representation from an AST expression.
// This function is primarily used to get receiver type names for method declarations.
// It handles different expression types:
// - *ast.Ident: simple identifier (e.g., "MyType")
// - *ast.StarExpr: pointer types (e.g., "*MyType" -> "MyType")
// - *ast.SelectorExpr: qualified names (e.g., "pkg.Type" -> "pkg.Type")
func exprToName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		// Simple identifier like "MyType"
		return t.Name
	case *ast.StarExpr:
		// Pointer type like "*MyType" - recursively get the underlying type
		return exprToName(t.X)
	case *ast.SelectorExpr:
		// Qualified name like "pkg.Type"
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name + "." + t.Sel.Name
		}
		return t.Sel.Name
	default:
		// Unsupported expression type
		return ""
	}
}

// calleeBaseName extracts the name of a called function from a call expression.
// This function identifies the target of function calls to build the call graph edges.
// It handles different call patterns:
// - Direct function calls: func()
// - Method calls: obj.method()
// - Package function calls: pkg.Func()
func calleeBaseName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		// Direct function call like "myFunc()"
		return t.Name
	case *ast.SelectorExpr:
		// Method or package function call like "obj.method()" or "pkg.Func()"
		// Include the package/type prefix if present (e.g., pkg.Func)
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name + "." + t.Sel.Name
		}
		return t.Sel.Name
	default:
		// Unsupported call expression type
		return ""
	}
}

// applyExceptionMappings reads exception-mapping.json and applies corrections to the mapping
func applyExceptionMappings(mapping map[string]string, serviceName, outDir string) map[string]string {
	if serviceName == "" {
		return mapping // No service specified, return original mapping
	}

	// Look for exception-mapping.json in the current working directory
	exceptionsPath := "./tools/callgraph/exception-mapping.json"
	if _, err := os.Stat(exceptionsPath); os.IsNotExist(err) {
		// Try in the analyze directory (parent of service directories)
		exceptionsPath = "../../exception-mapping.json"
		if _, err := os.Stat(exceptionsPath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "no exception-mapping.json found, skipping corrections\n")
			return mapping
		}
	}

	// Read exception mappings
	exceptionsData, err := os.ReadFile(exceptionsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read exceptions file %s: %s\n", exceptionsPath, err)
		return mapping
	}

	// Parse exception mappings
	var exceptionMappings map[string]map[string]string
	if err := json.Unmarshal(exceptionsData, &exceptionMappings); err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse exceptions JSON: %s\n", err)
		return mapping
	}

	// Check if we have exceptions for this service
	serviceExceptions, exists := exceptionMappings[serviceName]
	if !exists {
		fmt.Fprintf(os.Stderr, "no exceptions found for service '%s'\n", serviceName)
		return mapping
	}

	// Apply corrections
	correctedMapping := make(map[string]string)
	correctionCount := 0

	for oldKey, value := range mapping {
		newKey := oldKey
		if correctedKey, shouldCorrect := serviceExceptions[oldKey]; shouldCorrect {
			newKey = correctedKey
			correctionCount++
			fmt.Fprintf(os.Stderr, "correcting: '%s' -> '%s' (value: %s)\n", oldKey, newKey, value)
		}
		correctedMapping[newKey] = value
	}

	if correctionCount > 0 {
		fmt.Fprintf(os.Stderr, "applied %d corrections for service '%s'\n", correctionCount, serviceName)
	} else {
		fmt.Fprintf(os.Stderr, "no corrections needed for service '%s'\n", serviceName)
	}

	return correctedMapping
}

func main() {
	// Parse command line flags
	out := flag.String("o", "-", "output DOT file path (default stdout)")
	service := flag.String("service", "", "service name for applying exception mappings")
	flag.Parse()

	// Validate that a Go file or directory path was provided
	if flag.NArg() == 0 {
		fmt.Fprintf(os.Stderr, "usage: intrafile_callgraph [-o out.dot] <file.go>\n")
		os.Exit(2)
	}

	pathArg := flag.Arg(0)
	// Create a new file set to track source positions
	fset := token.NewFileSet()

	// Collection to store parsed AST files
	var files []*ast.File

	// Determine if the input is a file or directory
	fi, err := os.Stat(pathArg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "path error %s: %s\n", pathArg, err)
		os.Exit(1)
	}

	if fi.IsDir() {
		// Parse all .go files in the directory (excluding test files)
		dirEntries, err := os.ReadDir(pathArg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read dir %s: %s\n", pathArg, err)
			os.Exit(1)
		}
		for _, de := range dirEntries {
			name := de.Name()
			// Skip directories, non-Go files, and test files
			if de.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}

			// Parse each Go file and add to our collection
			p := filepath.Join(pathArg, name)
			f, err := parser.ParseFile(fset, p, nil, 0)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to parse %s: %s\n", p, err)
				os.Exit(1)
			}
			files = append(files, f)
		}
	} else {
		// Parse a single Go file
		f, err := parser.ParseFile(fset, pathArg, nil, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to parse %s: %s\n", pathArg, err)
			os.Exit(1)
		}
		files = append(files, f)
	}

	// Data structures to track function information
	fullNames := map[string]bool{}          // All function names (including receiver.method)
	shortNames := map[string]bool{}         // Just the function names without receivers
	funcDecls := map[string]*ast.FuncDecl{} // Map full names to their AST declarations
	// Track external functions that are called but not defined in our files
	externalCallees := map[string]bool{}

	// Mapping from factory/function name -> type name (optional JSON output)
	mapping := map[string]string{}

	// First pass: discover all function declarations
	for _, node := range files {
		for _, decl := range node.Decls {
			// Only process function declarations
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Name == nil {
				continue
			}

			// Start with the basic function name
			name := fd.Name.Name

			// If this is a method (has a receiver), prepend the receiver type
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				recv := exprToName(fd.Recv.List[0].Type)
				if recv != "" {
					// Create full method name like "MyType.Method"
					name = recv + "." + name
				}
			}

			// Store the function information
			fullNames[name] = true
			// Extract just the function name (without receiver) for matching
			parts := strings.Split(name, ".")
			short := parts[len(parts)-1]
			shortNames[short] = true
			funcDecls[name] = fd
		}
	}

	// Map to store call relationships: caller -> set of callees
	edges := map[string]map[string]bool{}

	// Second pass: analyze function calls to build the call graph
	for caller, fd := range funcDecls {
		// Skip functions without implementation (e.g., interface methods)
		if fd.Body == nil {
			continue
		}

		// Walk through the function body to find all function calls
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			// Look for call expressions
			ce, ok := n.(*ast.CallExpr)
			if !ok {
				return true // Continue traversing
			}

			// Extract the name of the called function
			name := calleeBaseName(ce.Fun)
			if name == "" {
				return true // Skip if we can't determine the function name
			}
			// Case 1: Direct match with a function defined in our files
			if fullNames[name] {
				if edges[caller] == nil {
					edges[caller] = map[string]bool{}
				}
				edges[caller][name] = true
				return true
			}

			// Case 2: Short method name that might match a defined function
			// (e.g., "Parse" might match "MyParser.Parse")
			if shortNames[name] {
				for fn := range fullNames {
					// Match if the full name ends with ".methodName" or is exactly the name
					if strings.HasSuffix(fn, "."+name) || fn == name {
						if edges[caller] == nil {
							edges[caller] = map[string]bool{}
						}
						edges[caller][fn] = true
					}
				}
			}

			// Case 3: External function call (not defined in our files)
			externalCallees[name] = true
			if edges[caller] == nil {
				edges[caller] = map[string]bool{}
			}
			edges[caller][name] = true
			return true
		})
	}

	// Collect all nodes for the graph (both internal and external functions)
	nodes := []string{}
	// Add all functions defined in our files
	for n := range fullNames {
		nodes = append(nodes, n)
	}
	// Add external callees that aren't already included
	for n := range externalCallees {
		if !fullNames[n] {
			nodes = append(nodes, n)
		}
	}
	// Sort for consistent output
	sort.Strings(nodes)

	// Set up output writer (stdout or file)
	var w *os.File
	if *out == "-" {
		w = os.Stdout
	} else {
		// Create output directory if it doesn't exist
		dir := filepath.Dir(*out)
		if dir != "." {
			_ = os.MkdirAll(dir, 0o755)
		}
		// Create the output file
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", *out, err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	// Generate DOT format output
	fmt.Fprintln(w, "digraph G {")
	fmt.Fprintln(w, "  rankdir=LR;") // Left-to-right layout

	// Define all nodes in the graph
	for _, n := range nodes {
		label := n
		// Escape newlines in node labels for DOT format
		label = strings.ReplaceAll(label, "\n", "\\n")
		fmt.Fprintf(w, "  \"%s\" [label=\"%s\"];\n", n, label)
	}

	// Define all edges (call relationships) in the graph
	sortedCallers := []string{}
	for c := range edges {
		sortedCallers = append(sortedCallers, c)
	}
	// Sort callers for consistent output
	sort.Strings(sortedCallers)

	for _, c := range sortedCallers {
		callees := []string{}
		for cal := range edges[c] {
			callees = append(callees, cal)
		}
		// Sort callees for consistent output
		sort.Strings(callees)

		// Output each call relationship as a directed edge
		for _, cal := range callees {
			fmt.Fprintf(w, "  \"%s\" -> \"%s\";\n", c, cal)
		}
	}

	// Close the DOT graph
	fmt.Fprintln(w, "}")

	// Extract Factory->TypeName mappings from parsed files and write to the same folder as -o
	{
		for _, node := range files {
			// Only process service_package_gen.go files
			if !strings.HasSuffix(fset.Position(node.Pos()).Filename, "service_package_gen.go") {
				continue
			}

			ast.Inspect(node, func(n ast.Node) bool {
				// Look for function declarations
				fd, ok := n.(*ast.FuncDecl)
				if !ok {
					return true
				}

				// Only process specific functions: FrameworkResources, SDKDataSources, SDKResources
				if fd.Name == nil ||
					(fd.Name.Name != "FrameworkResources" &&
						fd.Name.Name != "SDKDataSources" &&
						fd.Name.Name != "SDKResources") {
					return true
				}

				// Only search within the body of these specific functions
				if fd.Body == nil {
					return true
				}

				ast.Inspect(fd.Body, func(inner ast.Node) bool {
					// Look for composite literals (possibly slices of structs)
					cl, ok := inner.(*ast.CompositeLit)
					if !ok {
						return true
					}

					// For each element in this composite literal, check if it's a composite literal
					for _, elt := range cl.Elts {
						innerCl, ok := elt.(*ast.CompositeLit)
						if !ok {
							continue
						}

						var factoryName string
						var typeName string
						for _, e := range innerCl.Elts {
							kv, ok := e.(*ast.KeyValueExpr)
							if !ok {
								continue
							}
							keyIdent, ok := kv.Key.(*ast.Ident)
							if !ok {
								continue
							}
							switch keyIdent.Name {
							case "Factory":
								switch v := kv.Value.(type) {
								case *ast.Ident:
									factoryName = v.Name
								case *ast.SelectorExpr:
									if id, ok := v.X.(*ast.Ident); ok {
										factoryName = id.Name + "." + v.Sel.Name
									} else {
										factoryName = v.Sel.Name
									}
								}
							case "TypeName":
								if bl, ok := kv.Value.(*ast.BasicLit); ok && bl.Kind == token.STRING {
									typeName = strings.Trim(bl.Value, "\"")
								}
							}
						}
						if factoryName != "" && typeName != "" {
							mapping[factoryName] = typeName
						}
					}
					return true
				})
				return true
			})
		}

		// Apply exception mappings if service name is provided
		if *service != "" {
			var outDir string
			if *out == "-" {
				outDir = "."
			} else {
				outDir = filepath.Dir(*out)
				if outDir == "" {
					outDir = "."
				}
			}
			mapping = applyExceptionMappings(mapping, *service, outDir)
		}

		// Write mapping to terraform_resource_mapping.json in the same directory as the DOT output
		if len(mapping) > 0 {
			var outDir string
			if *out == "-" {
				outDir = "."
			} else {
				outDir = filepath.Dir(*out)
				if outDir == "" {
					outDir = "."
				}
			}
			if outDir != "." {
				_ = os.MkdirAll(outDir, 0o755)
			}
			outPath := filepath.Join(outDir, "terraform_resource_mapping.json")
			f, err := os.Create(outPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outPath, err)
				os.Exit(1)
			}
			enc := json.NewEncoder(f)
			enc.SetIndent("", "    ")
			if err := enc.Encode(mapping); err != nil {
				fmt.Fprintf(os.Stderr, "failed to write mapping json: %s\n", err)
				f.Close()
				os.Exit(1)
			}
			f.Close()
			fmt.Fprintf(os.Stderr, "wrote %s with %d entries\n", outPath, len(mapping))
		} else {
			fmt.Fprintln(os.Stderr, "no mappings found to write")
		}
	}
}
