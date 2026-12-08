# Shutdown Timer

A portable Windows utility to schedule shutdown in minutes, view a countdown, and cancel a pending shutdown. Closing the window does not cancel the Windows shutdown timer. Save your work first: Windows may force applications to close.

## Compatibility

- Windows 11 25H2 and 26H2 — tested by the project owner.

## Download

Download the unsigned Windows x64 executable from [Releases](https://github.com/ryuuranger/shutdown-timer/releases) once available. No installation is required.

## Build from source

Go 1.23 or later:

```powershell
go build -trimpath -ldflags="-H windowsgui" -o ShutdownTimer.exe shutdown_timer.go
```

## Release

The GitHub Actions workflow builds the Windows x64 executable. Push a version tag such as `v1.0.0` to create a release, or run the workflow manually.
