package readiness

import (
	"fmt"
	"log"
	"net"
	"time"
)

type PortCheck struct {
	Port    int
	Service string
}

type PortConflict struct {
	Port    int
	Service string
	PID     int
	Process string
}

func PreflightCheck(checks []PortCheck) []PortConflict {
	log.Println("Checking required ports...")

	var conflicts []PortConflict

	for _, check := range checks {
		addr := fmt.Sprintf("127.0.0.1:%d", check.Port)
		conn, err := net.DialTimeout("tcp", addr, 1*time.Second)
		if err == nil {
			conn.Close()
			pid, process := lookupPortOwner(check.Port)
			log.Printf("Port %d ... OCCUPIED", check.Port)
			conflicts = append(conflicts, PortConflict{
				Port:    check.Port,
				Service: check.Service,
				PID:     pid,
				Process: process,
			})
		} else {
			log.Printf("Port %d ... OK", check.Port)
		}
	}

	if len(conflicts) > 0 {
		log.Println("Pre-flight check failed.")
	}

	return conflicts
}

func PrintPreflightReport(conflicts []PortConflict) {
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()
	fmt.Println("Pre-flight check failed.")
	fmt.Println()
	fmt.Println("Occupied ports detected:")
	fmt.Println()
	for _, c := range conflicts {
		if c.PID > 0 {
			fmt.Printf("  %d -> %s\n", c.Port, c.Service)
			fmt.Printf("  PID %d\n", c.PID)
			fmt.Printf("  Process %s\n", c.Process)
		} else {
			fmt.Printf("  %d -> %s\n", c.Port, c.Service)
		}
		fmt.Println()
	}
	fmt.Println("Startup aborted.")
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()
	fmt.Println("Possible causes:")
	fmt.Println()
	fmt.Println("  * Previous AgroNexus instance still running")
	fmt.Println("  * Manually started services")
	fmt.Println("  * Another application using required ports")
	fmt.Println()
	fmt.Println("Terminate the conflicting processes")
	fmt.Println("and run START_AGRONEXUS.bat again.")
	fmt.Println()
	fmt.Println("--------------------------------")
}
