package process

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
)

type Child struct {
	Definition ChildDefinition
	Cmd        *exec.Cmd
	exitChan   chan error
}

type Manager struct {
	mu           sync.Mutex
	children     []*Child
	repoRoot     string
	failed       bool
	stdoutWriter io.Writer
	stderrWriter io.Writer
}

func NewManager(repoRoot string) *Manager {
	return &Manager{
		repoRoot:     repoRoot,
		stdoutWriter: os.Stdout,
		stderrWriter: os.Stderr,
	}
}

func (m *Manager) StartAll() error {
	for _, def := range BackendChildren {
		if err := m.startChild(def); err != nil {
			return fmt.Errorf("start %s: %w", def.Label, err)
		}
	}
	return nil
}

func (m *Manager) pipeOutput(reader io.Reader, prefix string) {
	buf := make([]byte, 4096)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			prefixed := make([]byte, 0, len(prefix)+n)
			prefixed = append(prefixed, []byte(prefix)...)
			prefixed = append(prefixed, buf[:n]...)
			m.stdoutWriter.Write(prefixed)
		}
		if err != nil {
			return
		}
	}
}

func (m *Manager) Monitor(failFn func(ChildError)) {
	var wg sync.WaitGroup
	for _, child := range m.children {
		wg.Add(1)
		go func(c *Child) {
			defer wg.Done()
			exitErr := <-c.exitChan

			m.mu.Lock()
			m.failed = true
			m.mu.Unlock()

			pid := 0
			if c.Cmd != nil && c.Cmd.Process != nil {
				pid = c.Cmd.Process.Pid
			}

			if failFn != nil {
				failFn(ChildError{
					Label: c.Definition.Label,
					PID:   pid,
					Err:   exitErr,
				})
			}
		}(child)
	}
	wg.Wait()
}

func (m *Manager) killAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, child := range m.children {
		if child.Cmd != nil && child.Cmd.Process != nil {
			child.Cmd.Process.Kill()
		}
	}
}

func (m *Manager) ForceKill() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, child := range m.children {
		if child.Cmd != nil && child.Cmd.Process != nil {
			child.Cmd.Process.Kill()
		}
	}
}

func (m *Manager) HasFailed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.failed
}

func (m *Manager) ChildCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.children)
}

func (m *Manager) AllChildren() []*Child {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]*Child, len(m.children))
	copy(result, m.children)
	return result
}

type ChildError struct {
	Label string
	PID   int
	Err   error
}

func (e ChildError) Error() string {
	return fmt.Sprintf("[%s] PID %d: %v", e.Label, e.PID, e.Err)
}
