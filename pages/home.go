package pages

import (
	"embed"
	_ "embed"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

//go:embed templates/logo/*
var logoFramesFS embed.FS

// TickMsg is sent by the timer to trigger animation updates
type TickMsg time.Time

// HomePage represents the home page of the portfolio
type HomePage struct {
	width      int
	height     int
	spinner    spinner.Model
	frame      int
	particles  []Particle
	logoFrames []string
}

// Particle represents a moving element in the background
type Particle struct {
	x, y   float64
	vx, vy float64
	char   string
	style  lipgloss.Style
}

// NewHomePage creates a new instance of HomePage
func NewHomePage() HomePage {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	// Create some animated particles
	particles := make([]Particle, 20)
	for i := range particles {
		particles[i] = Particle{
			x:     float64(i * 4),
			y:     float64(i % 10),
			vx:    0.2 + float64(i%3)*0.1,
			vy:    0.1 + float64(i%2)*0.1,
			char:  []string{"*", "·", "✦", "◦", "○"}[i%5],
			style: lipgloss.NewStyle().Foreground(lipgloss.Color([]string{"39", "81", "123", "165", "207"}[i%5])),
		}
	}

	// Load logo frames
	logoFrames := loadLogoFrames()

	return HomePage{
		spinner:    s,
		particles:  particles,
		logoFrames: logoFrames,
	}
}

// Init implements tea.Model
func (h HomePage) Init() tea.Cmd {
	return tea.Batch(
		h.spinner.Tick,
		tea.Tick(time.Millisecond*50, func(t time.Time) tea.Msg {
			return TickMsg(t)
		}),
	)
}

// Update implements tea.Model
func (h HomePage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h.width = msg.Width
		h.height = msg.Height

	case TickMsg:
		h.frame++

		// Update particles
		for i := range h.particles {
			h.particles[i].x += h.particles[i].vx
			h.particles[i].y += h.particles[i].vy

			// Wrap around screen
			if h.particles[i].x > float64(h.width) {
				h.particles[i].x = -5
			}
			if h.particles[i].y > float64(h.height) {
				h.particles[i].y = 0
			}
		}

		return h, tea.Tick(time.Millisecond*50, func(t time.Time) tea.Msg {
			return TickMsg(t)
		})

	case spinner.TickMsg:
		h.spinner, cmd = h.spinner.Update(msg)
		return h, cmd
	}

	return h, cmd
}

// View implements tea.Model
func (h HomePage) View() string {
	if h.width == 0 {
		return "Loading..."
	}

	// Create the animated logo
	logo := h.getAnimatedLogo()

	// Main content styles
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("86")).
		Bold(true).
		Align(lipgloss.Center)

	borderStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(2, 4).
		Align(lipgloss.Center)

	// Create the content
	title := titleStyle.Render("Welcome to My Portfolio!")

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		"",
		logo,
		"",
		title,
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Navigate with ← → or h/l keys"),
	)

	// Create the main container
	container := borderStyle.Render(content)

	// Create background with particles
	background := h.renderBackground()

	// Center the container
	centered := lipgloss.Place(
		h.width, h.height,
		lipgloss.Center, lipgloss.Center,
		container,
		lipgloss.WithWhitespaceChars(" "),
		lipgloss.WithWhitespaceForeground(lipgloss.NoColor{}),
	)

	// Overlay the background and centered content
	return h.overlayStrings(background, centered)
}

// loadLogoFrames loads all logo animation frames from the embedded filesystem
func loadLogoFrames() []string {
	var frames []string

	// Get the path to the logo frames directory
	logoDir := "templates/logo"

	// Read the directory from embedded filesystem
	files, err := logoFramesFS.ReadDir(logoDir)
	if err != nil {
		// If we can't read the directory, return empty slice
		return frames
	}

	// Filter and sort frame files
	var frameFiles []string
	for _, file := range files {
		if strings.HasPrefix(file.Name(), "frame_") && strings.HasSuffix(file.Name(), ".txt") {
			frameFiles = append(frameFiles, file.Name())
		}
	}

	// Sort to ensure correct order
	sort.Strings(frameFiles)

	// Read each frame file from embedded filesystem
	for _, filename := range frameFiles {
		filePath := logoDir + "/" + filename
		content, err := logoFramesFS.ReadFile(filePath)
		if err != nil {
			continue // Skip files that can't be read
		}
		frames = append(frames, string(content))
	}

	return frames
}

// getAnimatedLogo returns an animated logo based on the current frame
func (h HomePage) getAnimatedLogo() string {
	if len(h.logoFrames) == 0 {
		// Fallback if frames couldn't be loaded
		return "Loading logo..."
	}

	// Select frame based on animation timing (faster animation)
	frameIndex := (h.frame / 2) % len(h.logoFrames)
	selectedFrame := h.logoFrames[frameIndex]

	// The frames already contain ANSI color codes, so we just center them
	logoStyle := lipgloss.NewStyle().Align(lipgloss.Center)
	return logoStyle.Render(selectedFrame)
}

// renderBackground creates a background with moving particles
func (h HomePage) renderBackground() string {
	if h.width == 0 || h.height == 0 {
		return ""
	}

	// Create a 2D grid for the background
	grid := make([][]string, h.height)
	for i := range grid {
		grid[i] = make([]string, h.width)
		for j := range grid[i] {
			grid[i][j] = " "
		}
	}

	// Place particles
	for _, p := range h.particles {
		x := int(p.x)
		y := int(p.y)
		if y >= 0 && y < h.height && x >= 0 && x < h.width {
			grid[y][x] = p.style.Render(p.char)
		}
	}

	// Convert grid to string
	var lines []string
	for _, row := range grid {
		lines = append(lines, strings.Join(row, ""))
	}

	return strings.Join(lines, "\n")
}

// overlayStrings overlays the foreground over the background
func (h HomePage) overlayStrings(background, foreground string) string {
	bgLines := strings.Split(background, "\n")
	fgLines := strings.Split(foreground, "\n")

	// Ensure we have enough background lines
	for len(bgLines) < len(fgLines) {
		bgLines = append(bgLines, strings.Repeat(" ", h.width))
	}

	result := make([]string, len(bgLines))

	for i, bgLine := range bgLines {
		if i < len(fgLines) && strings.TrimSpace(fgLines[i]) != "" {
			// Use foreground line if it has content
			result[i] = fgLines[i]
		} else {
			// Use background line
			result[i] = bgLine
		}
	}

	return strings.Join(result, "\n")
}

// SetSize updates the dimensions of the home page
func (h *HomePage) SetSize(width, height int) {
	h.width = width
	h.height = height
}
