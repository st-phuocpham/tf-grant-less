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
// Reads a master file of prefixes, scans a directory for files named
// <prefix><Action>.dot.label.txt (Action is Create/Read/Update/Delete),
// aggregates API names per action and writes <prefix>-permissions.json to output dir.

func main() {
	master := flag.String("master", "", "master file containing prefixes (one per line)")
	inputDir := flag.String("d", "", "directory containing .dot.label.txt files")
	outDir := flag.String("o", ".", "output directory for JSON files")
	service := flag.String("service", "", "service name used in resource-master.json asset path")
	flag.Parse()

	if *master == "" || *inputDir == "" {
		fmt.Fprintln(os.Stderr, "usage: collect_permissions -master master.txt -d labels_dir -service name [-o out_dir]")
		os.Exit(2)
	}

	if *service == "" {
		fmt.Fprintln(os.Stderr, "error: -service is required")
		fmt.Fprintln(os.Stderr, "usage: collect_permissions -master master.txt -d labels_dir -service name [-o out_dir]")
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

	prefixes, err := readLines(*master)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read master file %s: %s\n", *master, err)
		os.Exit(1)
	}

	// filename regex: ^(<prefix>)(Create|Read|Update|Delete)\.dot\.label\.txt$
	fileRe := regexp.MustCompile(`^(?P<prefix>.+?)(?P<action>Create|Read|Update|Delete)\.dot\.label\.txt$`)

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

	for _, raw := range prefixes {
		originalPrefix := strings.TrimSpace(raw)
		if originalPrefix == "" {
			continue
		}

		// Remove "resource" word if it exists (prefix or suffix) for output formatting
		processedPrefix := originalPrefix
		if strings.HasPrefix(processedPrefix, "resource") {
			processedPrefix = strings.TrimPrefix(processedPrefix, "resource")
		} else if strings.HasSuffix(processedPrefix, "Resource") {
			processedPrefix = strings.TrimSuffix(processedPrefix, "Resource")
		}

		// Convert camelCase to snake_case and prepend aws_<service>_
		snakePrefix := camelToSnakeCase(processedPrefix)
		formattedPrefix := fmt.Sprintf("aws_%s_%s", *service, snakePrefix)

		res := map[string][]string{
			"read":   {},
			"create": {},
			"update": {},
			"delete": {},
		}

		if acts, ok := index[originalPrefix]; ok {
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

		outPath := filepath.Join(*outDir, fmt.Sprintf("%s-permissions.json", formattedPrefix))
		f, err := os.Create(outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create %s: %s\n", outPath, err)
			continue
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "    ")
		if err := enc.Encode(map[string]map[string][]string{formattedPrefix: res}); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write %s: %s\n", outPath, err)
			f.Close()
			continue
		}
		f.Close()
		fmt.Printf("wrote %s\n", outPath)

		// update resource-master.json in output directory
		masterPath := filepath.Join(*outDir, "resource-master.json")
		if err := upsertResourceMaster(masterPath, formattedPrefix, *service); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to update %s: %s\n", masterPath, err)
		}
	}
}

func camelToSnakeCase(s string) string {
	if s == "" {
		return s
	}

	var result strings.Builder
	runes := []rune(s)

	for i, r := range runes {
		if i > 0 && r >= 'A' && r <= 'Z' {
			// Check if the previous character is lowercase or if the next character is lowercase
			// This handles cases like "APIMapping" -> "api_mapping" instead of "a_p_i_mapping"
			prevIsLower := i > 0 && runes[i-1] >= 'a' && runes[i-1] <= 'z'
			nextIsLower := i < len(runes)-1 && runes[i+1] >= 'a' && runes[i+1] <= 'z'

			if prevIsLower || nextIsLower {
				result.WriteByte('_')
			}
		}
		result.WriteRune(r)
	}

	return strings.ToLower(result.String())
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

func upsertResourceMaster(path, prefix, service string) error {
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

	m[prefix] = fmt.Sprintf("/assets/%s/%s-permissions.json", service, prefix)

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
