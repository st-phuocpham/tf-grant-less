package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// loadServiceToAPIMapping reads the service-to-api-call.json file and returns the mapping
func loadServiceToAPIMapping(customPath string) (map[string]string, error) {
	var mappingPath string
	if customPath != "" {
		mappingPath = customPath
	} else {
		// Look for service-to-api-call.json in current directory first
		mappingPath = "service-to-api-call.json"
		if _, err := os.Stat(mappingPath); os.IsNotExist(err) {
			// Try in the analyze directory (parent of tools)
			mappingPath = "../../service-to-api-call.json"
			if _, err := os.Stat(mappingPath); os.IsNotExist(err) {
				return nil, fmt.Errorf("service-to-api-call.json not found")
			}
		}
	}

	data, err := os.ReadFile(mappingPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", mappingPath, err)
	}

	var mapping map[string]string
	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return mapping, nil
}

// loadServiceToIAMActionServiceName reads the service-to-iam-action-service-name.json file and returns the mapping
func loadServiceToIAMActionServiceName(customPath string) (map[string]string, error) {
	var mappingPath string
	if customPath != "" {
		mappingPath = customPath
	} else {
		// Look for service-to-iam-action-service-name.json in current directory first
		mappingPath = "service-to-iam-action-service-name.json"
		if _, err := os.Stat(mappingPath); os.IsNotExist(err) {
			// Try in the analyze directory (parent of tools)
			mappingPath = "../../service-to-iam-action-service-name.json"
			if _, err := os.Stat(mappingPath); os.IsNotExist(err) {
				return nil, fmt.Errorf("service-to-iam-action-service-name.json not found")
			}
		}
	}

	data, err := os.ReadFile(mappingPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", mappingPath, err)
	}

	var mapping map[string]string
	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return mapping, nil
}

// Reads a DOT file and extracts each node label (the identifier before [label=...])
// Writes them as newline-separated to <inputfile>.label.txt in the same directory.
func main() {
	in := flag.String("i", "", "input DOT file")
	service := flag.String("service", "", "service name to filter labels (e.g. ec2)")
	outDir := flag.String("o", "", "output directory (optional). Defaults to input file directory if empty")
	mappingFile := flag.String("mapping", "", "path to service-to-api-call.json file (optional)")
	iamMappingFile := flag.String("iam-mapping", "", "path to service-to-iam-action-service-name.json file (optional)")
	flag.Parse()
	if *in == "" {
		fmt.Fprintln(os.Stderr, "usage: extract_labels -i file.dot [-o output_dir] [-service name] [-mapping mapping.json] [-iam-mapping iam_mapping.json]")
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

	// Load service-to-API mapping if service is provided
	var serviceToAPI map[string]string
	// Load IAM action service name mapping if needed
	var serviceToIAM map[string]string
	var apiCallName string
	var iamServiceName string
	if *service != "" {
		var err error
		serviceToAPI, err = loadServiceToAPIMapping(*mappingFile)
		serviceToIAM, err = loadServiceToIAMActionServiceName(*iamMappingFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s, using service name directly\n", err)
			// Continue with direct service name if mapping file not found
			apiCallName = *service
			iamServiceName = *service
		} else {
			if apiCall, exists := serviceToAPI[*service]; exists {
				apiCallName = apiCall
			}
			if iamName, exists := serviceToIAM[*service]; exists {
				iamServiceName = iamName
			}
			if apiCallName == "" || iamServiceName == "" {
				fmt.Fprintf(os.Stderr, "warning: service '%s' not found in mapping, using service name directly\n", *service)
				apiCallName = *service
				iamServiceName = *service
			}
		}
	}

	for scanner.Scan() {
		line := scanner.Text()
		if m := reNode.FindStringSubmatch(line); m != nil {
			lbl := m[1]
			// determine service prefix if provided
			pref := ""
			iamPref := ""
			if *service != "" {
				pref = apiCallName + "."
				iamPref = iamServiceName + "."
			}
			// replace conn. with service prefix when service provided
			if strings.HasPrefix(lbl, "conn.") {
				if pref != "" {
					labels = append(labels, iamPref+lbl[len("conn."):])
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
					labels = append(labels, iamPref+trimmed)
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
