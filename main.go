package main

import (
	"fmt"
	"os"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Initialize COM
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		return fmt.Errorf("COM init failed: %w", err)
	}
	defer ole.CoUninitialize()

	// Connect to OmniRig COM object (ProgID: OmniRig.OmniRigX)
	unknown, err := oleutil.CreateObject("OmniRig.OmniRigX")
	if err != nil {
		return fmt.Errorf("failed to create OmniRig object (is OmniRig installed and running?): %w", err)
	}
	defer unknown.Release()

	omnirig, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return fmt.Errorf("failed to get IDispatch: %w", err)
	}
	defer omnirig.Release()

	// Get Rig1 interface
	rig1Var, err := oleutil.GetProperty(omnirig, "Rig1")
	if err != nil {
		return fmt.Errorf("failed to get Rig1: %w", err)
	}
	rig1 := rig1Var.ToIDispatch()
	defer rig1.Release()

	// Check rig status
	statusVar, err := oleutil.GetProperty(rig1, "StatusStr")
	if err != nil {
		return fmt.Errorf("failed to get status: %w", err)
	}
	fmt.Printf("Rig1 status: %s\n", statusVar.ToString())

	// Read current frequency
	freqVar, err := oleutil.GetProperty(rig1, "Freq")
	if err != nil {
		return fmt.Errorf("failed to get frequency: %w", err)
	}
	originalFreq := freqVar.Val
	fmt.Printf("Current frequency: %d Hz (%.3f kHz)\n", originalFreq, float64(originalFreq)/1000)

	// Raise frequency by 1 kHz
	newFreq := originalFreq + 1000
	fmt.Printf("Setting frequency to: %d Hz (%.3f kHz)\n", newFreq, float64(newFreq)/1000)
	_, err = oleutil.PutProperty(rig1, "Freq", newFreq)
	if err != nil {
		return fmt.Errorf("failed to set frequency: %w", err)
	}

	// Wait 1 second
	fmt.Println("Waiting 1 second...")
	time.Sleep(1 * time.Second)

	// Restore original frequency
	fmt.Printf("Restoring frequency to: %d Hz (%.3f kHz)\n", originalFreq, float64(originalFreq)/1000)
	_, err = oleutil.PutProperty(rig1, "Freq", originalFreq)
	if err != nil {
		return fmt.Errorf("failed to restore frequency: %w", err)
	}

	fmt.Println("Done.")
	return nil
}
