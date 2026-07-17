//go:build windows

package readiness

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modIphlpapi            = syscall.NewLazyDLL("iphlpapi.dll")
	procGetExtendedTcpTable = modIphlpapi.NewProc("GetExtendedTcpTable")
)

const (
	tcpTableOwnerPidAll = 5
	afInet              = 2
)

type mibTcpRowOwnerPid struct {
	dwState      uint32
	dwLocalAddr  uint32
	dwLocalPort  uint32
	dwRemoteAddr uint32
	dwRemotePort uint32
	dwOwningPid  uint32
}

func lookupPortOwner(port int) (int, string) {
	pid, err := findPIDByPort(port)
	if err != nil {
		return 0, "Unknown Process"
	}

	name, err := getProcessName(pid)
	if err != nil {
		return pid, "Unknown Process"
	}

	return pid, name
}

func findPIDByPort(targetPort int) (int, error) {
	var bufSize uint32

	ret, _, _ := procGetExtendedTcpTable.Call(
		0,
		uintptr(unsafe.Pointer(&bufSize)),
		0,
		uintptr(afInet),
		uintptr(tcpTableOwnerPidAll),
		0,
	)
	if ret != uintptr(syscall.ERROR_INSUFFICIENT_BUFFER) && ret != 0 {
		return 0, syscall.Errno(ret)
	}

	buf := make([]byte, bufSize)

	ret, _, _ = procGetExtendedTcpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bufSize)),
		0,
		uintptr(afInet),
		uintptr(tcpTableOwnerPidAll),
		0,
	)
	if ret != 0 {
		return 0, syscall.Errno(ret)
	}

	numEntries := *(*uint32)(unsafe.Pointer(&buf[0]))
	rows := (*[1 << 28]mibTcpRowOwnerPid)(unsafe.Pointer(&buf[4]))[:numEntries:numEntries]

	targetPortNet := ((uint32(targetPort) & 0xFF) << 8) | ((uint32(targetPort) >> 8) & 0xFF)

	for _, row := range rows {
		if row.dwLocalPort == targetPortNet {
			return int(row.dwOwningPid), nil
		}
	}

	return 0, fmt.Errorf("no process found for port %d", targetPort)
}

func getProcessName(pid int) (string, error) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(handle)

	var buf [260]uint16
	var bufSize uint32 = uint32(len(buf))

	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &bufSize); err != nil {
		return "", err
	}

	name := syscall.UTF16ToString(buf[:bufSize])
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '\\' {
			name = name[i+1:]
			break
		}
	}

	return name, nil
}
