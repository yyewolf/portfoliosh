# Portfolio SSH 🚀

A terminal-based portfolio accessible via SSH, built with Go and the Charm TUI libraries. Connect to showcase projects, blog posts, and contact information in a beautiful command-line interface.

## Features

✨ **Interactive Terminal UI** - Navigate through different sections with keyboard controls  
🔐 **SSH Server** - Access your portfolio remotely via SSH  
🏠 **Multi-page Layout** - Home, Blog, Projects, and Contact pages  
🎨 **Animated Logo** - Custom ASCII art animation on the home page  
🔑 **Persistent Host Key** - Automatically manages SSH host keys with file-based storage  
🐳 **Docker Support** - Easy deployment with containerization  

## Quick Start

### Running Locally
```bash
# Clone the repository
git clone https://github.com/yyewolf/portfoliosh.git
cd portfoliosh

# Install dependencies
go mod tidy

# Run locally for testing
go run . local
```

### Running SSH Server
```bash
# Start the SSH server (listens on port 2222)
go run .

# Connect from another terminal
ssh localhost -p 2222
```

### Using Docker
```bash
# Build the Docker image
docker build -t portfoliosh .

# Run the container
docker run -p 2222:2222 portfoliosh

# Connect via SSH
ssh localhost -p 2222
```

## Project Structure

```
├── main.go              # Entry point and SSH server setup
├── tui.go              # Main TUI application logic
├── pages/              # Individual page implementations
│   ├── home.go         # Home page with animated logo
│   ├── blog.go         # Blog posts and articles
│   ├── projects.go     # Project showcase
│   ├── contact.go      # Contact information
│   └── templates/      # ASCII art and templates
│       └── logo/       # Animation frames for logo
├── go.mod              # Go module dependencies
├── Dockerfile          # Container configuration
└── README.md           # This file
```

## Navigation

- **Arrow Keys** / **hjkl** - Navigate between pages
- **Tab** / **Shift+Tab** - Switch between sections
- **Enter** - Select/interact with items
- **q** / **Ctrl+C** - Quit the application

## Configuration

### Host Key Management
The application automatically manages SSH host keys:
- First run: Generates a new ED25519 key and saves to `hostkey.pem`
- Subsequent runs: Loads the existing key from file
- Fallback: Regenerates key if file is corrupted or missing

### Customization
Modify the pages in the `pages/` directory to customize content:
- Update project information in `projects.go`
- Add blog posts in `blog.go` 
- Change contact details in `contact.go`
- Customize the logo animation frames in `pages/templates/logo/`

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Wish](https://github.com/charmbracelet/wish) - SSH server middleware
- [Charm SSH](https://github.com/charmbracelet/ssh) - SSH server implementation

## Development

### Building
```bash
# Build for current platform
go build -o portfoliosh .

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o portfoliosh-linux .
```

### Adding New Pages
1. Create a new file in `pages/` directory
2. Implement the page interface with `Init()`, `Update()`, and `View()` methods
3. Add the page to the main model in `tui.go`
4. Update navigation logic

## Deployment

### Server Deployment
1. Build the binary for your target platform
2. Copy to your server
3. Run with appropriate permissions
4. Configure firewall to allow port 2222
5. Optionally set up a reverse proxy or custom domain

### Security Considerations
- The SSH server runs on port 2222 by default
- Host keys are stored with 0600 permissions
- Consider running behind a firewall or VPN for production use

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

---

**Connect**: `ssh your-domain.com -p 2222`
