// split_dot is a tool that processes DOT format call graphs to extract
// individual subgraphs for Terraform resources and data sources.
//
// This tool takes a large DOT file containing function call relationships
// and splits it into separate DOT files, one for each Terraform resource
// or data source. It performs depth-first search from each entry point
// to collect all reachable functions.
//
// Usage:
//   split_dot -i input.dot -o output_directory
//
// The tool identifies Terraform resource/data source entry points by matching:
// - resource*Create/Read/Update/Delete functions
// - dataSource*Read functions
//
// Output:
// - Individual .dot files for each resource/data source subgraph
// - resource_list.txt containing all unique resource base names

package main

import (
	"bufio"         // For line-by-line file reading
	"flag"          // Command-line argument parsing
	"fmt"           // Formatted I/O operations
	"os"            // Operating system interface
	"path/filepath" // File path manipulation
	"regexp"        // Regular expression matching
	"sort"          // Sorting utilities
)

// DOT parser tailored for graphs produced by our callgraph tool.
// This parser is specifically designed to handle the DOT format output
// from intrafile_callgraph and similar tools.
func main() {
	// Parse command line arguments
	in := flag.String("i", "endpoint_group_pkg_callgraph.dot", "input DOT file path")
	outDir := flag.String("o", ".", "output directory for split DOT files")
	flag.Parse()

	// Open and validate the input DOT file
	f, err := os.Open(*in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open %s: %s\n", *in, err)
		os.Exit(1)
	}
	defer f.Close()

	// Initialize scanner for line-by-line processing
	scanner := bufio.NewScanner(f)

	// Data structures to store the parsed graph
	nodes := map[string]struct{}{}            // Set of all nodes in the graph
	edges := map[string]map[string]struct{}{} // Adjacency list: source -> {destinations}

	// Regular expressions to parse DOT format lines
	// Matches node definitions and edge source/destination
	reNode := regexp.MustCompile(`^\s*"([^"]+)"`) // Node or edge line starter
	// Matches directed edges: "source" -> "destination"
	reEdge := regexp.MustCompile(`^\s*"([^"]+)"\s*->\s*"([^"]+)"`) // Edge definition

	// Parse the DOT file line by line to extract nodes and edges
	for scanner.Scan() {
		line := scanner.Text()

		// First, try to match edge definitions (higher priority)
		if m := reEdge.FindStringSubmatch(line); m != nil {
			src := m[1] // Source node of the edge
			dst := m[2] // Destination node of the edge

			// Add both nodes to our node set
			nodes[src] = struct{}{}
			nodes[dst] = struct{}{}

			// Initialize adjacency list for source if needed
			if edges[src] == nil {
				edges[src] = map[string]struct{}{}
			}
			// Add the edge to our graph
			edges[src][dst] = struct{}{}
			continue
		}

		// If not an edge, check if it's a standalone node definition
		if m := reNode.FindStringSubmatch(line); m != nil {
			// Standalone node line (no edges)
			name := m[1]
			nodes[name] = struct{}{}
		}
	}

	// Define patterns to identify Terraform resource and data source entry points
	// Resources have Create/Read/Update/Delete operations (CRUD)
	reRes := regexp.MustCompile(`^(resource[^\s]*?)(?:Create|Read|Update|Delete)$`)
	// Data sources only have Read operations
	reData := regexp.MustCompile(`^(dataSource[^\s]*?)Read$`)

	// Collections for entry points and their base names
	starts := []string{}           // All entry point function names
	bases := map[string]struct{}{} // Unique base resource/data source names

	// Scan all nodes to find Terraform resource/data source entry points
	for n := range nodes {
		if reRes.MatchString(n) || reData.MatchString(n) {
			// This is a Terraform entry point function
			starts = append(starts, n)

			// Extract the base name (without Create/Read/Update/Delete suffix)
			if m := reRes.FindStringSubmatch(n); m != nil {
				// Resource function: "resourceExampleCreate" -> "resourceExample"
				bases[m[1]] = struct{}{}
			} else if m := reData.FindStringSubmatch(n); m != nil {
				// Data source function: "dataSourceExampleRead" -> "dataSourceExample"
				bases[m[1]] = struct{}{}
			}
		}
	}

	// Sort entry points for deterministic processing order
	sort.Strings(starts)

	// Validate that we found at least one entry point
	if len(starts) == 0 {
		fmt.Fprintln(os.Stderr, "no resource start nodes found")
		os.Exit(1)
	}

	// For each entry point, perform depth-first search to collect all reachable nodes
	// This creates a subgraph containing all functions called by this resource/data source
	for _, s := range starts {
		// DFS state tracking
		visited := map[string]struct{}{} // Nodes we've already processed
		var stack []string               // DFS stack for iterative traversal

		// Initialize DFS with the entry point
		stack = append(stack, s)

		// Perform iterative depth-first search
		for len(stack) > 0 {
			// Pop the next node to process
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// Skip if we've already processed this node
			if _, ok := visited[n]; ok {
				continue
			}

			// Mark as visited and add all unvisited destinations to the stack
			visited[n] = struct{}{}
			for dst := range edges[n] {
				if _, ok := visited[dst]; !ok {
					stack = append(stack, dst)
				}
			}
		}

		// Generate a DOT file for this subgraph containing only reachable nodes/edges
		outName := filepath.Join(*outDir, fmt.Sprintf("%s.dot", s))
		of, err := os.Create(outName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outName, err)
			os.Exit(1)
		}

		// Write DOT format header
		fmt.Fprintln(of, "digraph G {")
		fmt.Fprintln(of, "  rankdir=LR;") // Left-to-right layout

		// Write all nodes in the subgraph
		for n := range visited {
			fmt.Fprintf(of, "  \"%s\" [label=\"%s\"];\n", n, n)
		}

		// Write all edges within the subgraph
		for n := range visited {
			// Only include edges where both source and destination are in our subgraph
			for dst := range edges[n] {
				if _, ok := visited[dst]; ok {
					fmt.Fprintf(of, "  \"%s\" -> \"%s\";\n", n, dst)
				}
			}
		}

		// Close the DOT graph
		fmt.Fprintln(of, "}")
		of.Close()

		// Report progress
		fmt.Printf("wrote %s (%d nodes)\n", outName, len(visited))
	}

	// Generate a summary file containing all unique resource/data source base names
	if len(bases) > 0 {
		// Convert set to sorted slice for consistent output
		list := make([]string, 0, len(bases))
		for b := range bases {
			list = append(list, b)
		}
		sort.Strings(list)

		// Write the resource list file
		rlPath := filepath.Join(*outDir, "resource_list.txt")
		rf, err := os.Create(rlPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", rlPath, err)
			os.Exit(1)
		}

		// Write one resource base name per line
		for _, b := range list {
			fmt.Fprintln(rf, b)
		}
		rf.Close()

		// Report summary
		fmt.Printf("wrote %s (%d entries)\n", rlPath, len(list))
	}
}
