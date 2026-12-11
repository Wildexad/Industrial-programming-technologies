# PowerShell-скрипт с целями run/build/test (домашнее задание, аналог Makefile)
param(
	[Parameter(Position = 0)]
	[string]$Target = "run"
)

switch ($Target) {
	"run" {
		go run ./cmd/server
	}
	"build" {
		go build -o bin/server.exe ./cmd/server
		Write-Host "built bin/server.exe"
	}
	"test" {
		go test ./... -v
	}
	default {
		Write-Host "usage: .\tasks.ps1 [run|build|test]"
		exit 1
	}
}
