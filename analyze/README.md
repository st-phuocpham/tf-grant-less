# Terraform AWS Provider - Analyze Tools

This directory contains tools and scripts for analyzing AWS service permissions and call graphs from the Terraform AWS Provider codebase. These tools help extract IAM permissions required by Terraform resources by analyzing Go source code and generating structured data about API calls.

## Overview

The analyze toolchain performs static analysis on the Terraform AWS Provider's Go code to:
1. Generate call graphs showing function dependencies
2. Extract AWS API calls from the code
3. Map API calls to IAM permissions
4. Generate structured JSON files containing permission mappings

## Directory Structure

```
analyze/
├── README.md                          # This file
├── get-permission-one-service.sh      # Main script to analyze a single AWS service
├── run-all.sh                         # Script to analyze all AWS services
├── sync-to-tfgrantless.sh            # Script to sync results to tf-grant-less project
├── service-list.txt                  # Generated list of all AWS services
├── service/                          # Analysis results for each AWS service
│   └── <service-name>/
│       ├── callgraph.dot             # Call graph in DOT format
│       ├── dot_separated/            # Split call graphs by resource prefix
│       ├── label_only/               # Extracted API labels from call graphs
│       └── permissions/              # Final permission JSON files
│           ├── <prefix>-permissions.json
│           └── resource-master.json  # Index of all permission files
└── tools/                            # Analysis tools (Go programs)
    ├── callgraph/
    ├── collect_permissions/
    ├── extract_label/
    └── split/
```

## Tools

### 1. CallGraph Generator (`tools/callgraph/`)

Generates intra-file call graphs for Go source files.

**Purpose**: Analyzes Go source code to create a DOT graph showing function call relationships.

**Usage**:
```bash
go run ./tools/callgraph [-o output.dot] <path-to-go-files>
```

**Output**: DOT format file containing nodes (functions) and edges (function calls).

### 2. DOT Splitter (`tools/split/`)

Splits large call graphs into smaller files based on resource prefixes.

**Purpose**: Takes a monolithic call graph and creates separate files for each Terraform resource type (e.g., `aws_instance`, `aws_security_group`).

**Usage**:
```bash
go run ./tools/split/split_dot.go -i callgraph.dot -o output_directory
```

**Output**: 
- Individual DOT files for each resource prefix
- `resource_list.txt` containing all discovered prefixes

### 3. Label Extractor (`tools/extract_label/`)

Extracts API call labels from DOT files.

**Purpose**: Parses DOT files to extract AWS API method names, converting connection patterns to service-specific API calls.

**Usage**:
```bash
go run ./tools/extract_label/extract_labels.go -i input.dot -service <service-name> -o output_directory
```

**Features**:
- Converts `conn.` prefixes to service-specific calls (e.g., `conn.CreateInstance` → `ec2.CreateInstance`)
- Filters labels based on service name
- Outputs plain text files with one API call per line

### 4. Permissions Collector (`tools/collect_permissions/`)

Aggregates API calls into structured permission files.

**Purpose**: Reads extracted API labels and generates JSON files mapping Terraform resources to required IAM permissions, organized by CRUD operations.

**Usage**:
```bash
go run ./tools/collect_permissions/main.go \
    -master resource_list.txt \
    -d labels_directory \
    -service <service-name> \
    -o output_directory
```

**Output Format**:
```json
{
  "<resource-prefix>": {
    "create": ["service:CreateAction", "service:DescribeAction"],
    "read": ["service:DescribeAction", "service:ListAction"],
    "update": ["service:ModifyAction", "service:DescribeAction"],
    "delete": ["service:DeleteAction", "service:DescribeAction"]
  }
}
```

**Additional Features**:
- Updates `resource-master.json` with mappings: `"<prefix>": "/assets/<service>/<prefix>-permissions.json"`
- Supports incremental updates to existing permission files

## Scripts

### `get-permission-one-service.sh`

Main workflow script for analyzing a single AWS service.

**Usage**:
```bash
./get-permission-one-service.sh <service-name>
```

**Process**:
1. Creates directory structure for the service
2. Generates call graph from Go source files
3. Splits call graph by resource prefixes
4. Extracts API labels from each split file
5. Collects permissions into structured JSON files

**Example**:
```bash
./get-permission-one-service.sh ec2
```

### `run-all.sh`

Batch processing script that analyzes all AWS services in the provider.

**Usage**:
```bash
./run-all.sh
```

**Process**:
- Discovers all services in `../internal/service/`
- Runs `get-permission-one-service.sh` for each service
- Processes services in parallel for efficiency

### `sync-to-tfgrantless.sh`

Synchronization script for the tf-grant-less project.

**Purpose**: Copies generated permission files to an external project directory structure.

**Usage**:
```bash
./sync-to-tfgrantless.sh
```

## Usage Examples

### Analyze a Single Service
```bash
# Analyze EC2 service permissions
./get-permission-one-service.sh ec2

# Results will be in ./service/ec2/permissions/
ls ./service/ec2/permissions/
# aws_instance-permissions.json
# aws_security_group-permissions.json
# resource-master.json
```

### Analyze All Services
```bash
# Process all AWS services (takes significant time)
./run-all.sh

# Check results
find ./service -name "resource-master.json" | head -5
```

### Extract Specific Information
```bash
# Generate call graph only
go run ./tools/callgraph -o ec2-callgraph.dot ../internal/service/ec2

# Extract labels with custom service prefix
go run ./tools/extract_label/extract_labels.go \
    -i input.dot -service customservice -o ./output

# Collect permissions with specific master file
go run ./tools/collect_permissions/main.go \
    -master my-prefixes.txt \
    -d ./labels \
    -service myservice \
    -o ./permissions
```

## Output Files

### Permission Files
Each `<prefix>-permissions.json` contains:
- **create**: IAM permissions needed for resource creation
- **read**: Permissions for reading/describing resources  
- **update**: Permissions for modifying existing resources
- **delete**: Permissions for resource deletion

### Resource Master Index
`resource-master.json` provides a mapping of all resource prefixes to their permission files:
```json
{
  "aws_instance": "/assets/ec2/aws_instance-permissions.json",
  "aws_security_group": "/assets/ec2/aws_security_group-permissions.json"
}
```

## Dependencies

- **Go**: Required for running analysis tools
- **Bash**: For shell scripts
- **rsync**: For sync operations (sync-to-tfgrantless.sh)

## Notes

- Analysis is performed on the current state of Go source files in `../internal/service/`
- Generated files are suitable for integration with IAM policy generation tools
- The toolchain handles incremental updates - running analysis multiple times will update existing files
- Large services (like EC2, S3) may take several minutes to analyze completely
- Results are deterministic - the same source code will produce identical permission mappings

## Troubleshooting

### Common Issues

1. **Missing service directory**: Ensure the service exists in `../internal/service/<service-name>`
2. **Permission errors**: Check write permissions in the `./service/` directory
3. **Go build failures**: Ensure Go modules are properly initialized in tool directories
4. **Empty permission files**: Verify the source code contains recognizable AWS API patterns

### Debug Commands
```bash
# Check if service directory exists
ls ../internal/service/ec2

# Verify tool compilation
go build ./tools/callgraph
go build ./tools/split
go build ./tools/extract_label  
go build ./tools/collect_permissions

# Test individual tools
go run ./tools/callgraph -o test.dot ../internal/service/ec2/instance.go
```