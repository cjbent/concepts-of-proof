
package main

import (
	"fmt"
	"syscall"
	"unsafe"
	"time"
	
	"golang.org/x/sys/windows"
)

type AccessPoint struct {
	BSSID   string
	Signal  int
	Channel uint32
}

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type WLAN_INTERFACE_INFO struct {
	InterfaceGUID GUID
	Description  [256]uint16
	State        uint32
}

type WLAN_INTERFACE_INFO_LIST struct {
	NumberOfItems uint32
	Index         uint32
	InterfaceInfo [1]WLAN_INTERFACE_INFO
}

type WLAN_RATE_SET struct {
	Length uint32
	Rates  [126]uint16
}

type WLAN_BSS_ENTRY struct {
	SSID           [36]byte
	PHYID          uint32
	BSSID          [6]byte
	BSS_TYPE       uint32
	PHY_TYPE       uint32
	RSSI           int32
	LinkQuality    uint32
	InRegDomain    byte
	BeaconPeriod   uint16
	CapabilityInfo uint16
	CenterFrequency uint32
	RateSet        WLAN_RATE_SET
	IEOffset       uint32
	IELength       uint32
}

type WLAN_BSS_LIST struct {
	TotalSize  uint32
	NumberOfItems uint32
	Entries    [1]WLAN_BSS_ENTRY
}

var (
	wlanDLL = windows.NewLazySystemDLL("wlanapi.dll")

	procOpenHandle = wlanDLL.NewProc("WlanOpenHandle")
	procCloseHandle = wlanDLL.NewProc("WlanCloseHandle")
	procEnumInterfaces = wlanDLL.NewProc("WlanEnumInterfaces")
	procScan = wlanDLL.NewProc("WlanScan")
	procGetBSSList = wlanDLL.NewProc("WlanGetNetworkBssList")
	procFreeMemory = wlanDLL.NewProc("WlanFreeMemory")
)

func scanWiFi() ([]AccessPoint, error) {
	var handle windows.Handle
	var negotiated uint32

	ret, _, _ := procOpenHandle.Call(
		uintptr(2),
		0,
		uintptr(unsafe.Pointer(&negotiated)),
		uintptr(unsafe.Pointer(&handle)),
	)

	if ret != 0 {
		return nil, syscall.Errno(ret)
	}
	defer procCloseHandle.Call(uintptr(handle))

	var interfaces *WLAN_INTERFACE_INFO_LIST

	ret, _, _ = procEnumInterfaces.Call(
		uintptr(handle),
		0,
		uintptr(unsafe.Pointer(&interfaces)),
	)

	if ret != 0 {
		return nil, syscall.Errno(ret)
	}
	defer procFreeMemory.Call(uintptr(unsafe.Pointer(interfaces)))

	count := interfaces.NumberOfItems
	if count == 0 {
		return nil, fmt.Errorf("no Wi-Fi interfaces found")
	}

	var networks []AccessPoint

	base := uintptr(unsafe.Pointer(&interfaces.InterfaceInfo[0]))
	entrySize := unsafe.Sizeof(WLAN_INTERFACE_INFO{})

	for i := uint32(0); i < count; i++ {
		iface := (*WLAN_INTERFACE_INFO)(
			unsafe.Pointer(base + uintptr(i)*entrySize),
		)

		ret, _, _ := procScan.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&iface.InterfaceGUID)),
		0,
		0,
		0,
	)

	if ret != 0 {
		fmt.Printf("[-] Scan request failed: %d\n", ret)
		continue
	}

	fmt.Println("[*] Waiting for Wi-Fi scan...")
	time.Sleep(3 * time.Second)

		var bssList *WLAN_BSS_LIST

		ret, _, _ = procGetBSSList.Call(
			uintptr(handle),
			uintptr(unsafe.Pointer(&iface.InterfaceGUID)),
			0,
			0,
			0,
			0,
			uintptr(unsafe.Pointer(&bssList)),
		)

		if ret != 0 {
			continue
		}

		if bssList == nil {
			continue
		}

		entryBase := uintptr(unsafe.Pointer(&bssList.Entries[0]))
		bssSize := unsafe.Sizeof(WLAN_BSS_ENTRY{})

		for j := uint32(0); j < bssList.NumberOfItems; j++ {
			entry := (*WLAN_BSS_ENTRY)(
				unsafe.Pointer(entryBase + uintptr(j)*bssSize),
			)

			bssid := fmt.Sprintf(
				"%02X:%02X:%02X:%02X:%02X:%02X",
				entry.BSSID[0],
				entry.BSSID[1],
				entry.BSSID[2],
				entry.BSSID[3],
				entry.BSSID[4],
				entry.BSSID[5],
			)

			channel := frequencyToChannel(entry.CenterFrequency)

			networks = append(networks, AccessPoint{
				BSSID:   bssid,
				Signal:  int(entry.LinkQuality),
				Channel: channel,
			})
		}

		procFreeMemory.Call(uintptr(unsafe.Pointer(bssList)))
	}

	return networks, nil
}

func frequencyToChannel(freq uint32) uint32 {
	switch {
	case freq == 2484:
		return 14
	case freq >= 2412 && freq <= 2472:
		return (freq - 2407) / 5
	case freq >= 5000 && freq <= 5895:
		return (freq - 5000) / 5
	case freq >= 5955 && freq <= 7115:
		return (freq - 5950) / 5
	default:
		return 0
	}
}

func main() {
	fmt.Println("================================")
	fmt.Println("       WIFI GEOLOCATOR")
	fmt.Println("================================")

	fmt.Println("[*] Scanning Wi-Fi interfaces...")

	networks, err := scanWiFi()
	if err != nil {
		fmt.Println("[-] Error:", err)
		return
	}

	if len(networks) == 0 {
		fmt.Println("[-] No access points found.")
		return
	}

	fmt.Printf("\n[+] Found %d access points\n\n", len(networks))

	for i, ap := range networks {
		fmt.Printf("[%d] BSSID: %s\n", i+1, ap.BSSID)
		fmt.Printf("    Signal: %d%%\n", ap.Signal)
		fmt.Printf("    Channel: %d\n\n", ap.Channel)
	}

	fmt.Println("[+] Wi-Fi scan completed.")
}
