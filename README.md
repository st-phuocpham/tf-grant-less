# AWS Terraform Permissions Viewer (TF Grant-Less)

A comprehensive web application for discovering and analyzing AWS IAM permissions required by Terraform resources. This tool helps DevOps engineers, cloud architects, and security professionals create least-privilege IAM policies by providing detailed permission mappings for Terraform AWS resources.

## 🌟 Features

- **Comprehensive Permission Database**: Covers hundreds of AWS services and their Terraform resources
- **Interactive Web Interface**: Built with React for smooth browsing experience
- **Dark/Light Mode**: Toggle between themes for comfortable viewing
- **Detailed Permission Breakdown**: View permissions by CRUD operations (Create, Read, Update, Delete)
- **Resource and Data Source Support**: Both Terraform resources and data sources are covered
- **Search and Filter**: Easily find specific AWS services and resources
- **Real-time Data**: Permissions are extracted directly from Terraform AWS Provider source code

## 🚀 Quick Start

### Prerequisites

- Node.js 18+ 
- pnpm (recommended) or npm

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd tf-grant-less

# Install dependencies
pnpm install

# Start development server
pnpm dev
```

The application will be available at `http://localhost:3000`.

### Build for Production

```bash
# Build the project
pnpm build

# Preview the production build
pnpm preview
```

## 📁 Project Structure

```
tf-grant-less/
├── index.html                    # Main HTML entry point
├── package.json                  # Node.js dependencies and scripts
├── pnpm-lock.yaml               # Lock file for pnpm dependencies
├── vite.config.js               # Vite build configuration
├── 
├── src/                         # React application source code
│   ├── App.jsx                  # Main application component
│   ├── App.css                  # Application styles
│   ├── main.jsx                 # React application entry point
│   └── components/              # React components
│       ├── Navigation.jsx       # Service navigation sidebar
│       ├── ResourceList.jsx     # Resource listing component
│       └── ContentViewer.jsx    # Permission details viewer
│
├── assets/                      # Permission data (260+ AWS services)
│   ├── master.json             # Index of all AWS services
│   └── <service>/              # Individual service directories
│       ├── resource-master.json    # Service resource index
│       └── *.json              # Individual resource permission files
│
├── analyze/                     # Permission analysis tools
│   ├── README.md               # Analysis tools documentation
│   ├── get-permission-one-service.sh  # Analyze single service
│   ├── run-all.sh              # Analyze all services
│   ├── sync-to-tfgrantless.sh  # Sync results to main project
│   ├── service-list.txt        # List of AWS services to analyze
│   ├── service/                # Analysis output directory
│   │   └── <service>/          # Per-service analysis results
│   │       ├── callgraph.dot   # Function call graphs
│   │       ├── dot_separated/  # Split call graphs
│   │       ├── label_only/     # Extracted API labels
│   │       └── permissions/    # Final permission JSON files
│   └── tools/                  # Go-based analysis tools
│
└── favicon_io/                 # Favicon files for web app
    ├── favicon.ico
    ├── favicon-32x32.png
    ├── favicon-16x16.png
    ├── apple-touch-icon.png
    └── site.webmanifest
```

## 🛠️ Technology Stack

- **Frontend**: React 18 with Vite
- **Build Tool**: Vite 6.x with custom plugins
- **Package Manager**: pnpm
- **Linting**: ESLint with React-specific rules
- **Analysis Tools**: Go-based static analysis tools
- **Data Format**: JSON for permission mappings

## 📊 Data Structure

### Permission Files

Each AWS resource has its permissions organized by operation type:

```json
{
  "aws_s3_bucket": {
    "create": [
      "s3:CreateBucket",
      "s3:PutBucketTagging"
    ],
    "read": [
      "s3:GetBucketLocation",
      "s3:ListBucket"
    ],
    "update": [
      "s3:PutBucketTagging",
      "s3:PutBucketVersioning"
    ],
    "delete": [
      "s3:DeleteBucket"
    ]
  }
}
```

### Service Organization

- **260+ AWS Services**: Complete coverage of AWS services
- **Resource & Data Sources**: Both Terraform resources and data sources
- **Master Index**: Hierarchical organization for efficient loading
- **Real-time Updates**: Generated from latest Terraform AWS Provider code

## 🔧 Development

### Available Scripts

```bash
# Development server with hot reload
pnpm dev

# Production build
pnpm build

# Lint code
pnpm lint

# Preview production build
pnpm preview
```

### Adding New Services

The permission data is automatically generated from the Terraform AWS Provider source code using the analysis tools in the `/analyze` directory. See `analyze/README.md` for detailed instructions.

## 📈 Use Cases

1. **IAM Policy Creation**: Generate least-privilege policies for Terraform deployments
2. **Security Auditing**: Review permissions required by existing Terraform configurations
3. **Compliance**: Ensure minimal permissions for regulatory requirements
4. **Troubleshooting**: Debug permission-related Terraform deployment issues
5. **Learning**: Understand AWS API permissions for educational purposes

## 🤝 Contributing

Contributions are welcome! The project automatically updates permission data from the Terraform AWS Provider, but improvements to the web interface, documentation, and analysis tools are appreciated.

## 📄 License

This project is part of the Terraform ecosystem tooling and follows open-source practices for AWS IAM permission analysis.

## 🔗 Related Projects

- [Terraform AWS Provider](https://github.com/hashicorp/terraform-provider-aws)
- [AWS IAM Policy Generator](https://awspolicygen.s3.amazonaws.com/policygen.html)
- [IAM Live](https://github.com/iann0036/iamlive)

---

**Made for the DevOps community to simplify AWS IAM policy management with Terraform** 🚀
