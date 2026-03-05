# omnirig-freq

A command-line tool written in Go that connects to [OmniRig](http://www.dxatlas.com/omnirig/) via its COM interface to read and control your ham radio transceiver's VFO frequency.

## What it does

The program connects to OmniRig's first rig (`Rig1`) and:

1. Displays the rig's connection status
2. Reads and displays the current VFO frequency
3. Raises the frequency by 1 kHz
4. Waits 1 second
5. Restores the original frequency

This serves as a demonstration of controlling a radio transceiver programmatically through OmniRig's COM automation interface.

## Prerequisites

- **Windows** — OmniRig uses COM/OLE, which is Windows-only
- **[OmniRig](http://www.dxatlas.com/omnirig/)** — installed and running, with a rig configured on Rig1
- **[Go](https://go.dev/dl/)** 1.22 or later — for building from source

## Building

### On Windows

```cmd
go build -o omnirig-freq.exe .
```

### Cross-compile from macOS or Linux

```bash
GOOS=windows GOARCH=amd64 go build -o omnirig-freq.exe .
```

For 32-bit Windows:

```bash
GOOS=windows GOARCH=386 go build -o omnirig-freq.exe .
```

## Running

1. Make sure OmniRig is installed and running on your Windows machine
2. Ensure a rig is configured and connected in OmniRig's Rig1 slot
3. Run the executable:

```cmd
omnirig-freq.exe
```

### Example output

```
Rig1 status: Online
Current frequency: 14250000 Hz (14250.000 kHz)
Setting frequency to: 14251000 Hz (14251.000 kHz)
Waiting 1 second...
Restoring frequency to: 14250000 Hz (14250.000 kHz)
Done.
```

### Troubleshooting

- **"failed to create OmniRig object"** — OmniRig is not installed or its COM server is not registered. Reinstall OmniRig or run it at least once as administrator.
- **"COM init failed"** — Another COM initialization conflict. Close other applications that may be holding a COM lock and try again.
