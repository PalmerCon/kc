package runner

import (
	"fmt"
	"os"
	"os/exec"
)

// Run executes a command with the provided environment variables merged with the current environment
func Run(command []string, envVars map[string]string) error {
	if len(command) == 0 {
		return fmt.Errorf("no command specified")
	}

	cmd := exec.Command(command[0], command[1:]...)

	// Start with current environment
	cmd.Env = os.Environ()

	// Add/override with resolved environment variables
	for k, v := range envVars {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	// Connect to current stdin/stdout/stderr for interactive commands
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command and wait for it to finish
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed: %w", err)
	}

	return nil
}
