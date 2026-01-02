// extract_labels is a tool that extracts node labels from DOT format graph files.
// This utility processes call graph DOT files to extract function/method names
// and optionally filters them by AWS service prefix.
//
// The tool is particularly useful for analyzing Terraform AWS provider call graphs
// to identify which AWS API calls are made by specific resources or data sources.
//
// Usage:
//   extract_labels -i input.dot [-o output_dir] [-service service_name]
//
// Features:
// - Extracts all node identifiers from DOT files
// - Optional service-based filtering (e.g., -service ec2)
// - Handles special cases like conn.* prefixes
// - Cleans up common AWS SDK patterns (New* prefixes, *Paginator suffixes)
// - Outputs results as newline-separated text files
//
// Output:
// - Creates <inputfile>.label.txt with extracted labels
// - One label per line for easy processing by other tools

package main

import (
	"bufio"         // For line-by-line file reading
	"flag"          // Command-line argument parsing
	"fmt"           // Formatted I/O operations
	"os"            // Operating system interface
	"path/filepath" // File path manipulation
	"regexp"        // Regular expression matching
	"strings"       // String manipulation utilities
)

// extract_labels reads DOT files and extracts node identifiers/labels.
// It processes each node definition line to extract the function or method names,
// applies optional service-based filtering, and cleans up AWS SDK naming patterns.
func main() {
	// Command-line argument definitions
	in := flag.String("i", "", "input DOT file path")
	service := flag.String("service", "", "AWS service prefix to filter labels (e.g., 'ec2', 's3')")
	outDir := flag.String("o", "", "output directory (defaults to input file directory)")
	flag.Parse()

	// Validate required arguments
	if *in == "" {
		fmt.Fprintln(os.Stderr, "usage: extract_labels -i file.dot [-o output_dir] [-service name]")
		os.Exit(2)
	}

	// Open and validate the input DOT file
	f, err := os.Open(*in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open %s: %s\n", *in, err)
		os.Exit(1)
	}
	defer f.Close()

	// Initialize file scanner and regex pattern
	scanner := bufio.NewScanner(f)
	// Regex to match DOT node definitions: "nodeName" [label=...]
	// Captures the node identifier before the label attribute
	reNode := regexp.MustCompile(`^\s*"([^"\\]+)"\s*\[label=`)

	// Collection to store extracted and processed labels
	labels := []string{}

	// Process each line of the DOT file
	for scanner.Scan() {
		line := scanner.Text()

		// Check if this line defines a node with a label
		if m := reNode.FindStringSubmatch(line); m != nil {
			lbl := m[1] // Extract the node identifier

			// Prepare service prefix for filtering and transformation
			pref := ""
			if *service != "" {
				pref = *service + "."
			}

			// Handle special case: "conn.*" labels (connection-related functions)
			// These often represent AWS SDK client method calls
			if strings.HasPrefix(lbl, "conn.") {
				if pref != "" {
					// Replace "conn." with service prefix: "conn.CreateVpc" -> "ec2.CreateVpc"
					labels = append(labels, pref+lbl[len("conn."):])
				} else {
					// Keep original if no service filter specified
					labels = append(labels, lbl)
				}
				continue
			}
			// Process service-specific labels when service filter is provided
			if *service != "" {
				if strings.HasPrefix(lbl, pref) {
					// Clean up AWS SDK naming patterns for better readability
					// Remove service prefix temporarily for processing
					trimmed := lbl[len(pref):]

					// Remove common AWS SDK prefixes and suffixes:
					// "NewCreateVpcRequest" -> "CreateVpcRequest"
					trimmed = strings.TrimPrefix(trimmed, "New")
					// "ListInstancesPaginator" -> "ListInstances"
					trimmed = strings.TrimSuffix(trimmed, "Paginator")
					// Clean up any leading dots from processing
					trimmed = strings.TrimPrefix(trimmed, ".")

					// Re-add service prefix to cleaned label
					labels = append(labels, pref+trimmed)
				}
				continue
			}

			// No service filter: include all labels as-is
			labels = append(labels, lbl)
		}
	}

	// Check for any scanning errors
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %s\n", err)
		os.Exit(1)
	}

	// Determine output directory: user-specified or same as input file
	targetDir := ""
	if *outDir != "" {
		// User specified an output directory
		targetDir = *outDir

		// Validate or create the output directory
		if fi, err := os.Stat(targetDir); err == nil {
			// Path exists - ensure it's a directory
			if !fi.IsDir() {
				fmt.Fprintf(os.Stderr, "output path %s exists and is not a directory\n", targetDir)
				os.Exit(1)
			}
		} else {
			// Path doesn't exist - create the directory tree
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				fmt.Fprintf(os.Stderr, "failed to create output directory %s: %s\n", targetDir, err)
				os.Exit(1)
			}
		}
	} else {
		// Default: use the same directory as the input file
		targetDir = filepath.Dir(*in)
	}

	// Generate output filename: <input_basename>.label.txt
	outName := filepath.Join(targetDir, filepath.Base(*in)+".label.txt")

	// Create the output file
	of, err := os.Create(outName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outName, err)
		os.Exit(1)
	}
	defer of.Close()

	// Write each extracted label on a separate line
	// This format is easily consumable by other tools and scripts
	for _, l := range labels {
		fmt.Fprintln(of, l)
	}

	// Report completion with statistics
	fmt.Printf("wrote %s (%d labels)\n", outName, len(labels))
}
