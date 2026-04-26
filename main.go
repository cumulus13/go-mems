// File: main.go
// Author: Hadi Cahyadi <cumulus13@gmail.com>
// Date: 2026-04-26
// Description: 
// License: MIT

package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func batteryBar() {
	if runtime.GOOS == "windows" {
		// Windows-specific: activate BatteryBar window
		cmd := exec.Command("powershell", "-Command", `
			Add-Type @"
				using System;
				using System.Runtime.InteropServices;
				public class Window {
					[DllImport("user32.dll")]
					public static extern IntPtr FindWindow(string lpClassName, string lpWindowName);
					[DllImport("user32.dll")]
					public static extern bool ShowWindow(IntPtr hWnd, int nCmdShow);
					[DllImport("user32.dll")]
					public static extern bool SetForegroundWindow(IntPtr hWnd);
				}
"@
			$hwnd = [Window]::FindWindow($null, "BatteryBar")
			if ($hwnd -ne [IntPtr]::Zero) {
				[Window]::ShowWindow($hwnd, 5)
				[Window]::SetForegroundWindow($hwnd)
			}
		`)
		cmd.Start() // Use Start() instead of Run() to not wait for completion
	}
}

func cpuLoad() {
	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil {
		fmt.Printf("\t LoadPercentage         = Error: %v\n\n\n", err)
		return
	}
	if len(cpuPercent) > 0 {
		fmt.Printf("\t LoadPercentage         = %.1f %%\n\n\n", cpuPercent[0])
	}
}

func memInfo(verbosity bool, sleep int, monitor bool, newLine bool) {
	vmem, err := mem.VirtualMemory()
	if err != nil {
		color.Red("\tError getting memory info: %v", err)
		return
	}
	
	swap, err := mem.SwapMemory()
	if err != nil {
		color.Red("\tError getting swap info: %v", err)
		return
	}
	
	const (
		gb = 1024 * 1024 * 1024
		mb = 1024 * 1024
	)
	
	totalPhys := vmem.Total
	availPhys := vmem.Available
	usedPhys := vmem.Used
	memoryLoad := vmem.UsedPercent
	memoryFree := 100 - memoryLoad
	totalVirtual := vmem.Total + swap.Total
	availVirtual := vmem.Available + swap.Free
	totalPageFile := swap.Total
	availPageFile := swap.Free
	
	// Print header
	if monitor {
		color.New(color.Bold, color.FgYellow).Printf("\tStatus Memory [%s] (%d)\n\n", time.Now().Format("2006/01/02 15:04:05.000000"), sleep)
	} else {
		fmt.Printf("\tStatus Memory [%s]\n", time.Now().Format("2006/01/02 15:04:05.000000"))
	}
	
	fmt.Println("\t==========================================")
	
	// TotalPhys
	color.New(color.Bold, color.FgGreen).Printf("\tTotalPhys              = %.2f Gb\n\n", float64(totalPhys)/float64(gb))
	
	// AvailPhys
	color.New(color.Bold, color.FgCyan).Printf("\tAvailPhys              = %.2f Mb\n\n", float64(availPhys)/float64(mb))
	
	// UsedPhys
	color.New(color.Bold, color.FgYellow).Printf("\tUsedPhys               = %.2f Mb\n\n", float64(usedPhys)/float64(mb))
	
	// Memory Load and Memory Free
	memoryLoadText := fmt.Sprintf("Memory Load            = %.1f %%", memoryLoad)
	memoryFreeText := fmt.Sprintf("Memory Free            = %.1f %%", memoryFree)
	
	if memoryFree < 10 {
		blinkWhiteOnRed.Printf("\t:warning: Memory Load            = %.1f %%\n\n", memoryLoad)
		blinkWhiteOnRed.Printf("\tMemory Free            = %.1f %%\n\n", memoryFree)
	} else {
		color.New(color.Bold, color.FgMagenta).Printf("\t%s\n\n", memoryLoadText)
		color.New(color.Bold, color.FgYellow).Printf("\t%s\n\n", memoryFreeText)
	}
	
	// TotalPageFile
	color.New(color.Bold, color.FgHiCyan).Printf("\tTotalPageFile          = %.2f Mb\n\n", float64(totalPageFile)/float64(mb))
	
	// AvailVirtual
	color.New(color.Bold, color.FgRed).Printf("\tAvailVirtual           = %.2f Mb\n\n", float64(availVirtual)/float64(mb))
	
	// TotalVirtual
	color.New(color.Bold, color.FgBlue).Printf("\tTotalVirtual           = %.2f Mb\n\n", float64(totalVirtual)/float64(mb))
	
	// AvailPageFile
	color.New(color.Bold, color.FgGreen).Printf("\tAvailPageFile          = %.2f Mb\n\n", float64(availPageFile)/float64(mb))
	
	// AvailExtendedVirtual
	color.New(color.Bold, color.FgYellow).Printf("\tAvailExtendedVirtual   = N/A\n\n")
	
	// Check if available physical memory is less than 2GB
	if availPhys < 2*gb {
		blinkWhiteOnRed.Println(":warning: AvailPhys less than 2GB, running cleanmem...")
		
		// Try to run cleanmem if not already running
		processes, _ := process.Processes()
		cleanmemRunning := false
		for _, p := range processes {
			name, _ := p.Name()
			if strings.Contains(strings.ToLower(name), "cleanmem.exe") {
				cleanmemRunning = true
				break
			}
		}
		
		if !cleanmemRunning {
			exec.Command("cleanmem").Start() // Use Start() to not block
			clearScreen()
		}
		// Send notification asynchronously
		go notifySend("Memory Monitor", "AvailPhys less than 2GB, running cleanmem...")
	}
	
	if verbosity {
		cpuLoad()
	}
	
	// Run batteryBar asynchronously
	go batteryBar()
}

func notifySend(title, message string) {
	if runtime.GOOS == "windows" {
		scriptPath := filepath.Join(os.Getenv("TEMP"), "notify.ps1")
		script := fmt.Sprintf(`
			[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
			$template = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
			$textNodes = $template.GetElementsByTagName("text")
			$textNodes.Item(0).AppendChild($template.CreateTextNode("%s")) > $null
			$textNodes.Item(1).AppendChild($template.CreateTextNode("%s")) > $null
			$toast = [Windows.UI.Notifications.ToastNotification]::new($template)
			[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("mems").Show($toast)
		`, title, message)
		
		os.WriteFile(scriptPath, []byte(script), 0644)
		exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-File", scriptPath).Start() // Use Start() to not block
	}
}

func monitorMode(sleep int, verbosity bool, newLine bool) {
	for {
		memInfo(verbosity, sleep, true, newLine)
		time.Sleep(time.Duration(sleep) * time.Second)
		clearScreen()
	}
}

var blinkWhiteOnRed = color.New(color.BlinkSlow, color.FgWhite, color.BgRed)

func main() {
	verbosity := flag.Bool("v", false, "Show CPU load too")
	monitorFlag := flag.Bool("m", false, "Runtime monitor")
	sleep := flag.Int("s", 5, "Runtime sleep time monitor in seconds, default is 5 seconds")
	newLine := flag.Bool("n", false, "Add new line")
	
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -v\tShow CPU load too\n")
		fmt.Fprintf(os.Stderr, "  -m\tRuntime monitor\n")
		fmt.Fprintf(os.Stderr, "  -s int\tRuntime sleep time monitor in seconds (default 5)\n")
		fmt.Fprintf(os.Stderr, "  -n\tAdd new line\n")
	}
	
	flag.Parse()
	
	if runtime.GOOS != "windows" {
		color.New(color.FgWhite, color.BgRed).Println("This support Windows Only")
		os.Exit(1)
	}
	
	if flag.NFlag() == 0 {
		fmt.Println("Run without Monitor !")
		memInfo(false, 5, false, false)
	} else {
		if *monitorFlag {
			monitorMode(*sleep, *verbosity, *newLine)
		} else {
			memInfo(*verbosity, *sleep, false, *newLine)
		}
	}
}