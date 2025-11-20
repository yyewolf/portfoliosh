package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"net"
	"os"

	cryptossh "golang.org/x/crypto/ssh"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

func main() {
	// Check if we should run locally or start SSH server
	if len(os.Args) > 1 && os.Args[1] == "local" {
		// Run locally for testing
		p := tea.NewProgram(
			InitialModel(),
			tea.WithAltScreen(),
			tea.WithMouseCellMotion(),
		)
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error: %v", err)
			os.Exit(1)
		}
		return
	}

	// Load or generate host key
	hostKeyPEM, err := loadOrGenerateHostKey("hostkey.pem")
	if err != nil {
		log.Fatal(err)
	}

	// Start SSH server
	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort("0.0.0.0", "2222")),
		wish.WithHostKeyPEM(hostKeyPEM),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Info("starting ssh server on :2222")
	if err := s.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	m := InitialModel()
	return m, []tea.ProgramOption{tea.WithAltScreen(), tea.WithMouseCellMotion()}
}

// loadOrGenerateHostKey tries to load a host key from the specified file.
// If the file doesn't exist or can't be read, it generates a new key and saves it.
func loadOrGenerateHostKey(filename string) ([]byte, error) {
	// Try to read existing key file
	if keyData, err := os.ReadFile(filename); err == nil {
		log.Info("loaded host key from file", "file", filename)
		return keyData, nil
	}

	log.Info("generating new host key", "file", filename)

	// Generate a new host key
	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate host key: %w", err)
	}

	// Marshal the private key
	hostKeyPemBlock, err := cryptossh.MarshalPrivateKey(hostKey, "")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal host key: %w", err)
	}

	// Encode to PEM format
	hostKeyPEM := pem.EncodeToMemory(hostKeyPemBlock)

	// Save the key to file for future use
	if err := os.WriteFile(filename, hostKeyPEM, 0600); err != nil {
		log.Warn("failed to save host key to file", "file", filename, "error", err)
		// Don't return error here - we can still use the generated key
	} else {
		log.Info("saved host key to file", "file", filename)
	}

	return hostKeyPEM, nil
}
