//go:build windows

package main

import (
	"fmt"
	"log"
	"sync"
	"unsafe"
	"strings"

	"golang.org/x/sys/windows"
)

// Win32 API System Layout Constraints
const (
	PROCESS_QUERY_INFORMATION = 0x0400
	PROCESS_VM_READ           = 0x0010
	MEM_COMMIT                = 0x1000
	MEM_PRIVATE               = 0x20000
	PAGE_READONLY             = 0x02
	PAGE_READWRITE            = 0x04
	PAGE_EXECUTE_READ         = 0x20
	PAGE_EXECUTE_READWRITE    = 0x40
)

// MEMORY_BASIC_INFORMATION maps perfectly to the Win32 API alignment footprint
type MEMORY_BASIC_INFORMATION struct {
	BaseAddress       uintptr
	AllocationBase    uintptr
	AllocationProtect uint32
	PartitionId       uint16
	RegionSize        uintptr
	State             uint32
	Protect           uint32
	Type              uint32
}

// local log helper
func logf(format string, args ...interface{}) {
	log.Printf("[recovery] "+format, args...)
}

func safeRecover(where string) {
	if r := recover(); r != nil {
		logf("panic recovered in %s: %v", where, r)
	}
}

func recoverErrors(where string, errs *[]string, mu *sync.Mutex) {
	if r := recover(); r != nil {
		logf("panic recovered in %s: %v", where, r)
		mu.Lock()
		*errs = append(*errs, fmt.Sprintf("%s: %v", where, r))
		mu.Unlock()
	}
}

func main() {
	verifyPrivileges()
	var pid uint32 = findMullvadBySnapshot("mullvad-daemon.exe")
	logf("[INFO] Resolved PID: %d\n", pid)
	minStringLength := 16
	hProcess := openTargetProcess(pid)
	//dd
	globalCounts := executeVirtualMemoryScan(hProcess, minStringLength)
	analyzeFrequencies(globalCounts)
	defer windows.CloseHandle(hProcess)
}

func verifyPrivileges() {
	if !windows.GetCurrentProcessToken().IsElevated() {
		logf("[ERROR] injection requires Administrative privileges.\n")
		return
	}

	err := enableSeDebugPrivilege()
	if err != nil {
		logf("[ERROR] Failed to enable SeDebugPrivilege: %v\n", err)
		return
	}
}

func enableSeDebugPrivilege() error {
	var token windows.Token
	currentProcess := windows.CurrentProcess()
	err := windows.OpenProcessToken(currentProcess, windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token)
	if err != nil {
		return fmt.Errorf("OpenProcessToken failed: %v", err)
	}
	defer token.Close()

	var luid windows.LUID
	seDebugNamePtr, _ := windows.UTF16PtrFromString("SeDebugPrivilege")
	err = windows.LookupPrivilegeValue(nil, seDebugNamePtr, &luid)
	if err != nil {
		return fmt.Errorf("LookupPrivilegeValue failed: %v", err)
	}
	
	var tp windows.Tokenprivileges
	tp.PrivilegeCount = 1
	tp.Privileges[0].Luid = luid
	tp.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED

	err = windows.AdjustTokenPrivileges(token, false, &tp, 0, nil, nil)
	if err != nil {
		return fmt.Errorf("AdjustTokenPrivileges failed: %v", err)
	}

	return nil
}

func findMullvadBySnapshot(processName string) uint32 {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		logf("[ERROR] CreateToolhelp32Snapshot failed: %v\n", err)
		return 0
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	err = windows.Process32First(snapshot, &entry)
	for err == nil {
		name := windows.UTF16ToString(entry.ExeFile[:])

		if strings.EqualFold(name, processName) {
			return entry.ProcessID
		}

		err = windows.Process32Next(snapshot, &entry)
	}

	logf("[ERROR] Process not found: %s\n", processName)
	return 0
}

var (
	kernel32        = windows.NewLazySystemDLL("kernel32.dll")
	procOpenProcess = kernel32.NewProc("OpenProcess")
)

func openTargetProcess(pid uint32) windows.Handle {
	if pid == 0 {
		logf("[ERROR] Invalid process ID: 0\n")
		return 0
	}

	if err := kernel32.Load(); err != nil {
		logf("[ERROR] Failed to load kernel32.dll: %v\n", err)
		return 0
	}

	if err := procOpenProcess.Find(); err != nil {
		logf("[ERROR] Failed to locate OpenProcess: %v\n", err)
		return 0
	}

	hProcess, _, openErr := procOpenProcess.Call(
		uintptr(PROCESS_QUERY_INFORMATION|PROCESS_VM_READ),
		0,
		uintptr(pid),
	)

	if hProcess == 0 {
		logf("[ERROR] OpenProcess failed for PID %d. Error: %v\n", pid, openErr)
		return 0
	}

	return windows.Handle(hProcess)
}

func isPageReadable(protect uint32) bool {
	return protect == PAGE_READONLY || protect == PAGE_READWRITE || protect == PAGE_EXECUTE_READ || protect == PAGE_EXECUTE_READWRITE
}

func parseBufferSequences(data []byte, counts map[string]int, minLength int) {
	var currentString []byte

	for _, b := range data {
		if b >= 48 && b <= 57 {
			currentString = append(currentString, b)
		} else {
			if len(currentString) >= minLength {
				counts[string(currentString)]++
			}
			currentString = currentString[:0]
		}
	}

	if len(currentString) >= minLength {
		counts[string(currentString)]++
	}
}

func executeVirtualMemoryScan(hProcess windows.Handle, minLength int) map[string]int {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	procVirtualQueryEx := kernel32.NewProc("VirtualQueryEx")
	procReadProcessMemory := kernel32.NewProc("ReadProcessMemory")

	var address uintptr = 0
	var mbi MEMORY_BASIC_INFORMATION
	mbiSize := unsafe.Sizeof(mbi)

	globalCounts := make(map[string]int)

	for {
		ret, _, _ := procVirtualQueryEx.Call(
			uintptr(hProcess),
			address,
			uintptr(unsafe.Pointer(&mbi)),
			mbiSize,
		)

		if ret == 0 {
			break
		}

		if mbi.State == MEM_COMMIT && mbi.Type == MEM_PRIVATE && isPageReadable(mbi.Protect) {
			buffer := make([]byte, mbi.RegionSize)
			var bytesRead uintptr

			readRet, _, _ := procReadProcessMemory.Call(
				uintptr(hProcess),
				mbi.BaseAddress,
				uintptr(unsafe.Pointer(&buffer[0])),
				mbi.RegionSize,
				uintptr(unsafe.Pointer(&bytesRead)),
			)

			if readRet != 0 && bytesRead > 0 {
				parseBufferSequences(buffer[:bytesRead], globalCounts, minLength)
			}
		}

		address += mbi.RegionSize
	}

	return globalCounts
}

func analyzeFrequencies(globalCounts map[string]int) {
	var mostFrequentString string
	maxCount := 0

	for str, count := range globalCounts {
		if count > maxCount {
			maxCount = count
			mostFrequentString = str
		}
	}

	if maxCount > 0 {
		fmt.Printf("\nMost Frequent String: %s (Found %d times)\n", mostFrequentString, maxCount)
	} else {
		fmt.Println("\n[RESULT] No strings matching the target layout parameters were discovered.")
	}
}
