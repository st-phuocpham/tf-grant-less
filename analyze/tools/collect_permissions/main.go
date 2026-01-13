package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// collect_permissions
// Reads a JSON master file with key-value pairs, scans a directory for files named
// <key><Action>.dot.label.txt (Action is Create/Read/Update/Delete),
// aggregates API names per action and writes JSON files to output dir.
// Output filename format depends on key content:
// - If key contains "resource" (case insensitive): <value>-resource-permissions.json
// - If key contains "datasource" (case insensitive): <value>-datasource-permissions.json

func main() {
	master := flag.String("master", "", "JSON master file containing key-value mappings")
	inputDir := flag.String("d", "", "directory containing .dot.label.txt files")
	outDir := flag.String("o", ".", "output directory for JSON files")
	service := flag.String("service", "", "service name for resource-master.json asset path")
	exceptionMapping := flag.String("exception-mapping", "", "optional JSON file for permission exception mappings")
	flag.Parse()

	if *master == "" || *inputDir == "" {
		fmt.Fprintln(os.Stderr, "usage: collect_permissions -master master.json -d labels_dir -service name [-o out_dir] [-exception-mapping mapping.json]")
		os.Exit(2)
	}

	if *service == "" {
		fmt.Fprintln(os.Stderr, "error: -service is required")
		fmt.Fprintln(os.Stderr, "usage: collect_permissions -master master.json -d labels_dir -service name [-o out_dir] [-exception-mapping mapping.json]")
		os.Exit(2)
	}

	// ensure outDir exists
	if fi, err := os.Stat(*outDir); err != nil {
		if err := os.MkdirAll(*outDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "failed to create output directory %s: %s\n", *outDir, err)
			os.Exit(1)
		}
	} else if !fi.IsDir() {
		fmt.Fprintf(os.Stderr, "output path %s exists and is not a directory\n", *outDir)
		os.Exit(1)
	}

	// Read JSON master file
	masterMapping, err := readJSONMaster(*master)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read master file %s: %s\n", *master, err)
		os.Exit(1)
	}

	// Read exception mapping file if provided
	var exceptionMap map[string]map[string][]string
	if *exceptionMapping != "" {
		exceptionMap, err = readExceptionMapping(*exceptionMapping)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to read exception mapping file %s: %s\n", *exceptionMapping, err)
			os.Exit(1)
		}
	}

	// filename regex: ^(<prefix>)(Create|Read|Update|Delete)\.dot\.label\.txt$
	fileRe := regexp.MustCompile(`(?i)^(?P<prefix>.+)(?P<action>Create|Read|Update|Delete|Put)\.dot\.label\.txt$`)

	index := map[string]map[string][]string{} // prefix -> action -> []path
	_ = filepath.WalkDir(*inputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		name := filepath.Base(path)
		if m := fileRe.FindStringSubmatch(name); m != nil {
			p := m[1]
			a := strings.ToLower(m[2])
			if index[p] == nil {
				index[p] = map[string][]string{}
			}
			index[p][a] = append(index[p][a], path)
		}
		return nil
	})

	for jsonKey, jsonValue := range masterMapping {
		if strings.TrimSpace(jsonKey) == "" {
			continue
		}

		// Process prefix: if starts with "new", remove "new" and process consecutive uppercase letters
		prefix := jsonKey
		if strings.HasPrefix(strings.ToLower(jsonKey), "new") {
			// Remove "new" prefix
			remaining := jsonKey[3:] // Remove first 3 characters ("new")
			if len(remaining) > 0 {
				// Process consecutive uppercase letters
				prefix = processNewPrefix(remaining)
			}
		}

		res := map[string][]string{
			"read":   {},
			"create": {},
			"update": {},
			"delete": {},
			"put":    {},
		}

		if acts, ok := index[prefix]; ok {
			for a, paths := range acts {
				set := map[string]struct{}{}
				for _, fp := range paths {
					apis, err := readLines(fp)
					if err != nil {
						fmt.Fprintf(os.Stderr, "warning: failed to read %s: %s\n", fp, err)
						continue
					}
					for _, api := range apis {
						api = strings.TrimSpace(api)
						if api == "" {
							continue
						}
						// replace first dot with colon: service.action -> service:action
						if idx := strings.Index(api, "."); idx != -1 {
							api = api[:idx] + ":" + api[idx+1:]
						}

						// Apply exception mapping if available
						if exceptionMap != nil {
							if replacements := getExceptionMappingReplacements(api, exceptionMap); replacements != nil {
								// Add all replacement permissions instead of the original
								for _, replacement := range replacements {
									set[replacement] = struct{}{}
								}
								continue
							}
						}

						set[api] = struct{}{}
					}
				}
				if len(set) > 0 {
					list := make([]string, 0, len(set))
					for k := range set {
						list = append(list, k)
					}
					sort.Strings(list)
					res[a] = list
				}
			}
		}

		// Determine output filename based on JSON key content
		var outputFilename string
		lowerKey := strings.ToLower(jsonKey)
		if strings.Contains(lowerKey, "resource") {
			outputFilename = fmt.Sprintf("%s-resource-permissions.json", jsonValue)
		} else if strings.Contains(lowerKey, "datasource") {
			outputFilename = fmt.Sprintf("%s-datasource-permissions.json", jsonValue)
		} else {
			// Fallback - use resource as default
			outputFilename = fmt.Sprintf("%s-resource-permissions.json", jsonValue)
		}

		// Check if there's any data in any of the actions
		hasData := false
		for _, actionList := range res {
			if len(actionList) > 0 {
				hasData = true
				break
			}
		}

		if !hasData {
			fmt.Printf("NO DATA %s\n", outputFilename)
			continue
		}

		outPath := filepath.Join(*outDir, outputFilename)
		f, err := os.Create(outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outPath, err)
			continue
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "    ")
		if err := enc.Encode(map[string]map[string][]string{jsonValue: res}); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write %s: %s\n", outPath, err)
			f.Close()
			continue
		}
		f.Close()
		fmt.Printf("wrote %s\n", outPath)

		// update resource-master.json in output directory
		masterPath := filepath.Join(*outDir, "resource-master.json")
		// Use filename without extension as key
		filenameWithoutExt := strings.TrimSuffix(outputFilename, ".json")
		assetURL := fmt.Sprintf("/assets/%s/%s", *service, outputFilename)
		if err := upsertResourceMaster(masterPath, filenameWithoutExt, assetURL); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to update %s: %s\n", masterPath, err)
		}
	}
}

// processNewPrefix processes a string after "new" prefix removal
// Lowercases consecutive uppercase letters until first lowercase letter,
// but keeps the last uppercase letter in the sequence uppercase
// Example: "EBSFastSnapshotRestoreResource" -> "ebsFastSnapshotRestoreResource"
func processNewPrefix(s string) string {
	if len(s) == 0 {
		return s
	}

	runes := []rune(s)
	upperCount := 0

	// Count consecutive uppercase letters from the start
	for _, r := range runes {
		if r >= 'A' && r <= 'Z' {
			upperCount++
		} else {
			break
		}
	}

	// If we have more than one uppercase letter, lowercase all but the last one
	if upperCount > 1 {
		for i := 0; i < upperCount-1; i++ {
			runes[i] = runes[i] + 32 // Convert to lowercase
		}
	} else if upperCount == 1 {
		// Just one uppercase letter, lowercase it
		runes[0] = runes[0] + 32
	}

	return string(runes)
}

func readJSONMaster(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var mapping map[string]string
	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("failed to parse JSON from %s: %w", path, err)
	}

	return mapping, nil
}

func readExceptionMapping(path string) (map[string]map[string][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var mapping map[string]map[string][]string
	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("failed to parse exception mapping JSON from %s: %w", path, err)
	}

	return mapping, nil
}

// getExceptionMappingReplacements checks if a permission has exception mappings
// Returns the replacement permissions if found, nil otherwise
func getExceptionMappingReplacements(permission string, exceptionMap map[string]map[string][]string) []string {
	// Extract service from permission (before the colon)
	idx := strings.Index(permission, ":")
	if idx == -1 {
		return nil
	}
	service := permission[:idx]

	// Check if service exists in exception mapping
	serviceMap, exists := exceptionMap[service]
	if !exists {
		return nil
	}

	// Check if permission exists in service mapping
	replacements, exists := serviceMap[permission]
	if !exists {
		return nil
	}

	return replacements
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	res := []string{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		res = append(res, s.Text())
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func upsertResourceMaster(path, filename, assetURL string) error {
	m := map[string]string{}
	if data, err := os.ReadFile(path); err == nil {
		if len(data) > 0 {
			if err := json.Unmarshal(data, &m); err != nil {
				return fmt.Errorf("failed to parse existing master file: %w", err)
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	// Use filename as key and asset URL as value
	m[filename] = assetURL

	// write back
	tmpPath := path + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "    ")
	if err := enc.Encode(m); err != nil {
		f.Close()
		return err
	}
	f.Close()
	return os.Rename(tmpPath, path)
}
