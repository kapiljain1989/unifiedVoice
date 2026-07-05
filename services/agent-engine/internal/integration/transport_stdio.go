package integration

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// StdioTransport implements the Transport interface for MCP using stdin/stdout.
//
// It launches a subprocess (typically an MCP server) and communicates with it
// via standard input/output streams. Each JSON-RPC message is written as a line
// to stdin and responses are read as lines from stdout.
//
// Example usage:
//
//	transport, err := NewStdioTransport("./my-mcp-server", []string{"--config", "config.json"}, nil)
//	if err != nil {
//		return err
//	}
//	client := NewMCPClient(transport, "stdio://my-mcp-server")
//	if err := client.Initialize(ctx); err != nil {
//		return err
//	}
type StdioTransport struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	stderr io.ReadCloser
	mu     sync.Mutex
}

// NewStdioTransport creates a new stdio transport by launching a subprocess.
//
// command is the executable path, args are command-line arguments, and env
// is an optional list of environment variables (in "KEY=value" format).
// If env is empty, the parent process's environment is inherited.
//
// The subprocess is started immediately. All three pipes (stdin, stdout, stderr)
// are captured. Returns an error if the command cannot be started.
func NewStdioTransport(command string, args []string, env []string) (*StdioTransport, error) {
	cmd := exec.Command(command, args...)
	if len(env) > 0 {
		cmd.Env = env
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("creating stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("creating stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("creating stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting command %s: %w", command, err)
	}

	return &StdioTransport{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewScanner(stdout),
		stderr: stderr,
	}, nil
}

// Send writes a JSON-RPC message to the subprocess stdin, followed by a newline.
//
// Serialization to JSON and newline addition are the responsibility of the caller
// and the transport respectively.
func (t *StdioTransport) Send(_ context.Context, msg []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if _, err := t.stdin.Write(msg); err != nil {
		return fmt.Errorf("writing to stdin: %w", err)
	}
	if _, err := t.stdin.Write([]byte("\n")); err != nil {
		return fmt.Errorf("writing newline: %w", err)
	}
	return nil
}

// Receive reads a line from the subprocess stdout.
//
// It blocks until a complete line is available. Each line is expected to be
// a single JSON-RPC message. Returns an error if the scanner encounters an error
// or the subprocess exits.
func (t *StdioTransport) Receive(_ context.Context) ([]byte, error) {
	if t.stdout.Scan() {
		return t.stdout.Bytes(), nil
	}
	if err := t.stdout.Err(); err != nil {
		return nil, fmt.Errorf("reading stdout: %w", err)
	}
	return nil, fmt.Errorf("process exited")
}

// Close terminates the subprocess and closes all pipes.
//
// It closes stdin, kills the process, and waits for it to exit.
// Returns any error from the process wait.
func (t *StdioTransport) Close() error {
	t.stdin.Close()
	if t.cmd.Process != nil {
		t.cmd.Process.Kill()
	}
	return t.cmd.Wait()
}
