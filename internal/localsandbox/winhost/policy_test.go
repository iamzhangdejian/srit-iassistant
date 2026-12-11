package winhost

import (
	"errors"
	"strings"
	"testing"
)

func TestScreenCommandAllowsReadOnlyVerbs(t *testing.T) {
	cases := []string{
		"Get-ChildItem",
		"Get-ChildItem -Recurse -File",
		"gci docs",
		"Get-Content report.md -Tail 20",
		"gc notes.txt",
		"Select-String -Pattern TODO -Path *.md",
		"Get-Item data.csv",
		"Test-Path data",
		"Get-FileHash report.pdf",
		"Get-Date",
		"Get-Location",
		"Measure-Object",
	}
	for _, c := range cases {
		if err := ScreenCommand(c); err != nil {
			t.Fatalf("ScreenCommand(%q) = %v, want nil", c, err)
		}
	}
}

func TestScreenCommandRejectsOperators(t *testing.T) {
	cases := []string{
		"Get-ChildItem | Remove-Item",
		"Get-Content a.txt > b.txt",
		"Get-Content a.txt; rm b",
		"Get-Content `whoami`",
		"Get-Content $(Get-Item env)",
		"Get-ChildItem && del x",
	}
	for _, c := range cases {
		err := ScreenCommand(c)
		if err == nil {
			t.Fatalf("ScreenCommand(%q) = nil, want rejection", c)
		}
		if !errors.Is(err, ErrShellSyntax) && !errors.Is(err, ErrDeniedToken) {
			t.Fatalf("ScreenCommand(%q) = %v, want syntax/token rejection", c, err)
		}
	}
}

func TestScreenCommandRejectsWriteVerbs(t *testing.T) {
	cases := []string{
		"Remove-Item docs",
		"Set-Content out.txt x",
		"New-Item -Path a -ItemType Directory",
		"Copy-Item a b",
		"Invoke-WebRequest http://x",
		"Start-Process notepad",
		"cmd.exe /c dir",
		"powershell -enc AAA",
		"python script.py",
		"Out-File log.txt",
	}
	for _, c := range cases {
		if err := ScreenCommand(c); err == nil {
			t.Fatalf("ScreenCommand(%q) = nil, want rejection", c)
		}
	}
}

func TestScreenCommandRejectsEscapingPaths(t *testing.T) {
	cases := []string{
		"Get-Content ..\\secrets.txt",
		"Get-ChildItem C:\\Windows",
		"Get-Content \\\\server\\share\\x",
	}
	for _, c := range cases {
		if err := ScreenCommand(c); err == nil {
			t.Fatalf("ScreenCommand(%q) = nil, want rejection", c)
		}
	}
}

func TestScreenCommandRejectsEmptyAndMultiline(t *testing.T) {
	for _, c := range []string{"", "   ", "Get-Date\nRemove-Item x", "Get-Date\r\nRemove-Item x"} {
		if err := ScreenCommand(c); err == nil {
			t.Fatalf("ScreenCommand(%q) = nil, want rejection", c)
		}
	}
	if err := ScreenCommand(strings.Repeat("Get-Date ", 1000)); !errors.Is(err, ErrCommandTooLong) {
		t.Fatalf("long command err = %v, want ErrCommandTooLong", err)
	}
}

func TestPowerShellArgvEndsWithCommandFlag(t *testing.T) {
	argv := PowerShellArgv()
	if len(argv) < 2 || argv[len(argv)-1] != "-Command" {
		t.Fatalf("PowerShellArgv() = %v, want ... -Command", argv)
	}
	if argv[0] != "powershell.exe" {
		t.Fatalf("PowerShellArgv()[0] = %q", argv[0])
	}
}
