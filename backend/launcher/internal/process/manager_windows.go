//go:build windows

package process

import (
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modKernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	procCreateJobObjectW         = modKernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = modKernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = modKernel32.NewProc("AssignProcessToJobObject")
)

const jobObjectLimitKillOnJobClose = 0x00002000

type jobObjectBasicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobObjectExtendedLimitInformation struct {
	BasicLimitInformation jobObjectBasicLimitInformation
	IoInfo                struct {
		ReadOperationCount   uint64
		WriteOperationCount  uint64
		OtherOperationCount  uint64
		ReadTransferCount    uint64
		WriteTransferCount   uint64
		OtherTransferCount   uint64
	}
	ProcessMemoryLimit    uint64
	JobMemoryLimit        uint64
	PeakProcessMemoryUsed uint64
	PeakJobMemoryUsed     uint64
}

var globalJobHandle windows.Handle

func init() {
	sa := &windows.SecurityAttributes{}
	jobName, err := windows.UTF16PtrFromString("AgroNexusLauncherJob")
	if err != nil {
		log.Printf("[launcher] Warning: CreateJobObject name conversion failed: %v", err)
		return
	}

	handle, _, err := procCreateJobObjectW.Call(
		uintptr(unsafe.Pointer(sa)),
		uintptr(unsafe.Pointer(jobName)),
	)
	if handle == 0 {
		log.Printf("[launcher] Warning: CreateJobObject failed: %v", err)
		return
	}
	globalJobHandle = windows.Handle(handle)

	info := jobObjectExtendedLimitInformation{
		BasicLimitInformation: jobObjectBasicLimitInformation{
			LimitFlags: jobObjectLimitKillOnJobClose,
		},
	}

	ret, _, err := procSetInformationJobObject.Call(
		uintptr(globalJobHandle),
		uintptr(9),
		uintptr(unsafe.Pointer(&info)),
		uintptr(unsafe.Sizeof(info)),
	)
	if ret == 0 {
		log.Printf("[launcher] Warning: SetInformationJobObject failed: %v", err)
		windows.CloseHandle(globalJobHandle)
		globalJobHandle = 0
		return
	}

	log.Println("[launcher] Windows Job Object created with KILL_ON_JOB_CLOSE")
}

func assignToJob(cmd *exec.Cmd) {
	if globalJobHandle == 0 || cmd.Process == nil {
		return
	}

	handle, err := windows.OpenProcess(windows.PROCESS_ALL_ACCESS, false, uint32(cmd.Process.Pid))
	if err != nil {
		log.Printf("[launcher] Warning: OpenProcess failed for PID %d: %v", cmd.Process.Pid, err)
		return
	}
	defer windows.CloseHandle(handle)

	ret, _, err := procAssignProcessToJobObject.Call(
		uintptr(globalJobHandle),
		uintptr(handle),
	)
	if ret == 0 {
		log.Printf("[launcher] Warning: AssignProcessToJobObject failed for PID %d: %v", cmd.Process.Pid, err)
	}
}

func (m *Manager) startChild(def ChildDefinition) error {
	workDir := filepath.Join(m.repoRoot, def.WorkDir)
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return fmt.Errorf("resolve workdir for %s: %w", def.Label, err)
	}

	cmd := exec.Command(def.Cmd, def.Args...)
	cmd.Dir = absWorkDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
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

	assignToJob(cmd)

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

	if globalJobHandle != 0 {
		windows.CloseHandle(globalJobHandle)
		globalJobHandle = 0
		log.Println("[launcher] Job Object closed — associated process tree terminated")
	}
}

func (m *Manager) BoundedShutdown() {
	log.Println("[launcher] Coordinated shutdown initiated")
	m.killAll()

	if globalJobHandle != 0 {
		windows.CloseHandle(globalJobHandle)
		globalJobHandle = 0
	}
}
