# AWS Terraform Permissions Viewer (TF Grant-Less)

A comprehensive web application for discovering and analyzing AWS IAM permissions required by Terraform resources. This tool helps DevOps engineers, cloud architects, and security professionals create least-privilege IAM policies by providing detailed permission mappings for Terraform AWS resources.

## 🌟 Features

- **Service-Centric Navigation**: Browse 260+ AWS services organized alphabetically with letter grouping (A-Z)
- **Hierarchical Resource Display**: Select a service to view all its resources in the main content area
- **Inline Permission Viewer**: Click any resource to expand and view required IAM permissions with accordion behavior
- **Modern UI with DaisyUI**: Beautiful, accessible interface built with DaisyUI component library
- **Interactive Web Interface**: Built with React 18+ and Vite for smooth browsing experience
- **Dark/Light Theme Toggle**: Seamlessly switch between fantasy (light) and Dark themes with persistent preferences
- **Responsive Design**: Mobile-first design with collapsible drawer navigation for all screen sizes
- **Detailed Permission Breakdown**: View permissions by CRUD operations (Create, Read, Update, Delete)
- **Resource and Data Source Support**: Visual badges distinguish between Terraform resources and data sources
- **Real-time Search**: Filter resources within a service with instant search functionality
- **Accessibility First**: WCAG 2.1 AA compliant with keyboard navigation, ARIA labels, and screen reader support
- **Real-time Data**: Permissions are extracted directly from Terraform AWS Provider source code

## 🎯 How to Use

1. **Select a Service**: Browse the alphabetically organized sidebar (A-Z) and click any AWS service
2. **View Resources**: The main content area displays all resources for the selected service
3. **Search Resources**: Use the search box to filter resources by name or type
4. **View Permissions**: Click any resource to expand and view its required IAM permissions
5. **Toggle Theme**: Use the theme switcher in the top-right corner to switch between light and dark modes

### Navigation Pattern

```
Sidebar (Left)          →  Content Area (Right)
─────────────────          ──────────────────────
A                          [Service Name] Resources
├─ API Gateway            
├─ App Config              🔍 Search: [____________]
└─ AppSync                
                           📋 45 of 100 resources
B                          
├─ Backup                  ▶ aws_s3_bucket [Resource]
└─ Batch                   ▼ aws_s3_bucket_policy [Resource]
                              📝 Required Permissions
C                                 • Create: s3:PutBucketPolicy
├─ CloudFormation                 • Read: s3:GetBucketPolicy
├─ CloudFront                     • Update: s3:PutBucketPolicy
└─ CloudWatch                     • Delete: s3:DeleteBucketPolicy
```

## 🎨 UI Design

The application features a modern, clean interface powered by:
- **DaisyUI v4.x**: Component library for consistent, beautiful UI elements
- **TailwindCSS v3.x**: Utility-first CSS framework for responsive design
- **fantasy Theme**: Primary light theme with purple/pink gradient accents
- **Dark Theme**: Complementary dark theme for low-light environments
- **Card-based Layout**: Organized content sections with proper spacing and hierarchy
- **Interactive Badges**: Color-coded tags for permissions, resources, and datasources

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
├── index.html                    # Main HTML entry point with meta tags
├── package.json                  # Node.js dependencies and scripts
├── pnpm-lock.yaml               # Lock file for pnpm dependencies
├── vite.config.js               # Vite build configuration
├── tailwind.config.js           # TailwindCSS and DaisyUI configuration
├── postcss.config.js            # PostCSS configuration
├── 
├── src/                         # React application source code
│   ├── App.jsx                  # Main app with drawer layout & state management
│   ├── main.jsx                 # React application entry point
│   ├── index.css                # TailwindCSS directives
│   ├── utils/                   # Utility functions
│   │   ├── theme.js             # Theme management (localStorage, system detection)
│   │   └── serviceFormatter.js  # Service name formatting and grouping utilities
│   └── components/              # React components (DaisyUI-based)
│       ├── Navigation.jsx       # Service navigation with alphabetical grouping
│       ├── ContentViewer.jsx    # Resource list with search and inline permissions
│       └── ErrorBoundary.jsx    # Error handling component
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
├── plan/                        # Design and implementation documentation
│   ├── design-ui-daisyui-redesign.md          # UI redesign specification
│   └── design-ui-daisyui-implementation-1.md  # Implementation plan
│
└── favicon_io/                 # Favicon files for web app
    ├── favicon.ico
    ├── favicon-32x32.png
    ├── favicon-16x16.png
    ├── apple-touch-icon.png
    └── site.webmanifest
```

## 🛠️ Technology Stack

### Frontend
- **React 18.3.1**: Modern React with hooks for component logic
- **Vite 6.0.1**: Lightning-fast build tool and dev server with HMR
- **TailwindCSS 3.4.0**: Utility-first CSS framework for rapid UI development
- **DaisyUI 4.12.0**: Component library with pre-built, accessible components
- **PostCSS 8.4.0**: CSS transformation with Autoprefixer for browser compatibility

### Development Tools
- **ESLint**: Code quality and consistency enforcement
- **pnpm**: Fast, disk space efficient package manager
- **Go**: Static analysis tools for permission extraction

### Design System
- **fantasy Theme**: Primary light theme with purple/pink gradients
- **Dark Theme**: High-contrast dark theme for reduced eye strain
- **Responsive Breakpoints**: Mobile-first (640px, 768px, 1024px, 1280px, 1536px)
- **Accessibility**: WCAG 2.1 AA compliant with semantic HTML and ARIA labels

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

## ⌨️ Keyboard Shortcuts & Navigation

The application is fully keyboard accessible:

- **Tab/Shift+Tab**: Navigate through interactive elements
- **Enter**: Select services, resources, or activate buttons
- **Escape**: Close mobile drawer menu
- **/** (Coming soon): Focus search input
- **Skip to main content**: Press Tab on page load to access skip link

## ♿ Accessibility Features

- **Semantic HTML**: Proper use of `nav`, `main`, `aside`, `article` elements
- **ARIA Labels**: Descriptive labels for all interactive elements
- **Focus Indicators**: Visible focus states on all interactive elements
- **Color Contrast**: WCAG 2.1 AA compliant contrast ratios
- **Screen Reader Support**: Properly labeled regions and controls
- **Keyboard Navigation**: Full keyboard access without mouse
- **Responsive Text**: Scalable font sizes that respect user preferences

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
