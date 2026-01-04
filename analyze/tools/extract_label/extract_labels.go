package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Reads a DOT file and extracts each node label (the identifier before [label=...])
// Writes them as newline-separated to <inputfile>.label.txt in the same directory.
func main() {
	in := flag.String("i", "", "input DOT file")
	service := flag.String("service", "", "service prefix to filter labels (e.g. ec2)")
	outDir := flag.String("o", "", "output directory (optional). Defaults to input file directory if empty")
	flag.Parse()
	if *in == "" {
		fmt.Fprintln(os.Stderr, "usage: extract_labels -i file.dot [-o output_dir] [-service name]")
		os.Exit(2)
	}

	f, err := os.Open(*in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open %s: %s\n", *in, err)
		os.Exit(1)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	reNode := regexp.MustCompile(`^\s*"([^"\\]+)"\s*\[label=`)

	labels := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		if m := reNode.FindStringSubmatch(line); m != nil {
			lbl := m[1]
			// determine service prefix if provided
			pref := ""
			if *service != "" {
				pref = *service + "."
			}
			// replace conn. with service prefix when service provided
			if strings.HasPrefix(lbl, "conn.") {
				if pref != "" {
					labels = append(labels, pref+lbl[len("conn."):])
				} else {
					labels = append(labels, lbl)
				}
				continue
			}
			if *service != "" {
				if strings.HasPrefix(lbl, pref) {
					// trim leading New and trailing Paginator from the service-specific portion
					trimmed := lbl[len(pref):]
					trimmed = strings.TrimPrefix(trimmed, "New")
					trimmed = strings.TrimSuffix(trimmed, "Paginator")
					trimmed = strings.TrimPrefix(trimmed, ".")
					labels = append(labels, pref+trimmed)
				}
				continue
			}
			// if no service filter provided, keep all labels
			labels = append(labels, lbl)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %s\n", err)
		os.Exit(1)
	}

	// determine output directory: user-provided or same directory as input
	targetDir := ""
	if *outDir != "" {
		targetDir = *outDir
		// ensure the directory exists (create if necessary)
		if fi, err := os.Stat(targetDir); err == nil {
			if !fi.IsDir() {
				fmt.Fprintf(os.Stderr, "output path %s exists and is not a directory\n", targetDir)
				os.Exit(1)
			}
		} else {
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				fmt.Fprintf(os.Stderr, "failed to create output directory %s: %s\n", targetDir, err)
				os.Exit(1)
			}
		}
	} else {
		targetDir = filepath.Dir(*in)
	}

	outName := filepath.Join(targetDir, filepath.Base(*in)+".label.txt")
	of, err := os.Create(outName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outName, err)
		os.Exit(1)
	}
	defer of.Close()

	for _, l := range labels {
		fmt.Fprintln(of, l)
	}

	fmt.Printf("wrote %s (%d labels)\n", outName, len(labels))
}
