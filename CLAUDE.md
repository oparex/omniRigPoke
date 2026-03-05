# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

omnirig-freq is a Go CLI tool that interfaces with the OmniRig COM automation server to read and control ham radio rig frequencies. It uses Windows COM/OLE via `go-ole` to communicate with OmniRig's `OmniRig.OmniRigX` COM object.

**Target platform:** Windows only (requires COM/OLE and a running OmniRig instance).

## Build & Run

```bash
# Build
go build -o omnirig-freq.exe .

# Run (requires OmniRig installed and running on Windows)
go run .
```

There are no tests, linter configs, or Makefile in this project.

## Architecture

Single-file application (`main.go`) structured as:
- `main()` — entry point, delegates to `run()` for clean error handling
- `run()` — initializes COM (apartment-threaded), connects to `OmniRig.OmniRigX` via OLE/COM dispatch, interacts with `Rig1` to read/write frequency

## Key Dependency

- `github.com/go-ole/go-ole` — Go bindings for Windows COM/OLE automation. All rig interaction uses `oleutil.GetProperty` / `oleutil.PutProperty` on IDispatch interfaces.

## OmniRig COM Interface

The code accesses OmniRig properties through COM dispatch:
- `OmniRig.Rig1` — first rig interface
- `Rig1.StatusStr` — rig connection status
- `Rig1.Freq` — VFO frequency in Hz (read/write)
