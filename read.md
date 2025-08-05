go build -gcflags "all=-N -l" -o mainbin2.exe main.go
dlv --listen=:2345 --headless=true --api-version=2 --accept-multiclient exec ./demo.exe