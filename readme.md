# Various tests to control a BeagleBone Black with Go

To cross-compile:

```powershell
$env:GOOS="linux"; $env:GOARCH="arm"; $env:GOARM="7"; go build -o led main.go
```
