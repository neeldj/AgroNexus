//go:build !windows

package process

import (
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"syscall"
)

func (m *Manager) startChild(def ChildDefinition) error {
	workDir := filepath.Join(m.repoRoot, def.WorkDir)
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return fmt.Errorf("resolve workdir for %s: %w", def.Label, err)
	}

	cmd := exec.Command(def.Cmd, def.Args...)
	cmd.Dir = absWorkDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	stdoutReader, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe for %s: %w", def.Label, err)
	}
	stderrReader, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe for %s: %w", def.Label, err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", def.Label, err)
	}

	child := &Child{
		Definition: def,
		Cmd:        cmd,
		exitChan:   make(chan error, 1),
	}

	m.mu.Lock()
	m.children = append(m.children, child)
	m.mu.Unlock()

	prefix := "[" + def.Label + "] "
	go m.pipeOutput(stdoutReader, prefix)
	go m.pipeOutput(stderrReader, prefix)

	go func() {
		err := cmd.Wait()
		child.exitChan <- err
	}()

	log.Printf("[launcher] Started %s (PID %d) on port %d", def.Label, cmd.Process.Pid, def.Port)

	return nil
}

func (m *Manager) ShutdownAll() {
	log.Println("[launcher] Coordinated shutdown initiated")
	m.killAll()
}

func (m *Manager) BoundedShutdown() {
	log.Println("[launcher] Coordinated shutdown initiated")
	m.killAll()
}
