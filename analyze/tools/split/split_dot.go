package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// Simple DOT parser tailored for graphs produced by our tool.
func main() {
	in := flag.String("i", "endpoint_group_pkg_callgraph.dot", "input DOT file")
	outDir := flag.String("o", ".", "output directory")
	flag.Parse()

	f, err := os.Open(*in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open %s: %s\n", *in, err)
		os.Exit(1)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	nodes := map[string]struct{}{}
	edges := map[string]map[string]struct{}{}

	reNode := regexp.MustCompile(`^\s*"([^"]+)"`)                  // line starting a node or edge
	reEdge := regexp.MustCompile(`^\s*"([^"]+)"\s*->\s*"([^"]+)"`) // edge line

	for scanner.Scan() {
		line := scanner.Text()
		if m := reEdge.FindStringSubmatch(line); m != nil {
			src := m[1]
			dst := m[2]
			nodes[src] = struct{}{}
			nodes[dst] = struct{}{}
			if edges[src] == nil {
				edges[src] = map[string]struct{}{}
			}
			edges[src][dst] = struct{}{}
			continue
		}
		if m := reNode.FindStringSubmatch(line); m != nil {
			// node line
			name := m[1]
			nodes[name] = struct{}{}
		}
	}

	// find start nodes matching either resource*Create/Read/Update/Delete or dataSource*Read
	// capture the base name (resourceXXX or dataSourceXXX) and leave off the action suffix
	reRes := regexp.MustCompile(`^(resource[^\s]*?)(?:Create|Read|Update|Delete)$`)
	reData := regexp.MustCompile(`^(dataSource[^\s]*?)Read$`)
	starts := []string{}
	bases := map[string]struct{}{}
	for n := range nodes {
		if reRes.MatchString(n) || reData.MatchString(n) {
			starts = append(starts, n)
			// extract base name without suffixes like Create/Read/Update/Delete
			if m := reRes.FindStringSubmatch(n); m != nil {
				bases[m[1]] = struct{}{}
			} else if m := reData.FindStringSubmatch(n); m != nil {
				bases[m[1]] = struct{}{}
			}
		}
	}
	// deterministic ordering
	sort.Strings(starts)

	if len(starts) == 0 {
		fmt.Fprintln(os.Stderr, "no resource start nodes found")
		os.Exit(1)
	}

	// for each start node, perform DFS to collect reachable nodes
	for _, s := range starts {
		visited := map[string]struct{}{}
		var stack []string
		stack = append(stack, s)
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if _, ok := visited[n]; ok {
				continue
			}
			visited[n] = struct{}{}
			for dst := range edges[n] {
				if _, ok := visited[dst]; !ok {
					stack = append(stack, dst)
				}
			}
		}

		// write a DOT file containing visited nodes and edges
		outName := filepath.Join(*outDir, fmt.Sprintf("%s.dot", s))
		of, err := os.Create(outName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outName, err)
			os.Exit(1)
		}

		fmt.Fprintln(of, "digraph G {")
		fmt.Fprintln(of, "  rankdir=LR;")
		// nodes
		for n := range visited {
			fmt.Fprintf(of, "  \"%s\" [label=\"%s\"];\n", n, n)
		}
		// edges
		for n := range visited {
			for dst := range edges[n] {
				if _, ok := visited[dst]; ok {
					fmt.Fprintf(of, "  \"%s\" -> \"%s\";\n", n, dst)
				}
			}
		}
		fmt.Fprintln(of, "}")
		of.Close()
		fmt.Printf("wrote %s (%d nodes)\n", outName, len(visited))
	}

	// write resource_list.txt containing unique base names (sorted)
	if len(bases) > 0 {
		list := make([]string, 0, len(bases))
		for b := range bases {
			list = append(list, b)
		}
		sort.Strings(list)
		rlPath := filepath.Join(*outDir, "resource_list.txt")
		rf, err := os.Create(rlPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", rlPath, err)
			os.Exit(1)
		}
		for _, b := range list {
			fmt.Fprintln(rf, b)
		}
		rf.Close()
		fmt.Printf("wrote %s (%d entries)\n", rlPath, len(list))
	}
}
