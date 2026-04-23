package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// InstallDaemon installs omninode as a system service.
func InstallDaemon() error {
	switch runtime.GOOS {
	case "linux":
		return installLinux()
	case "windows":
		return installWindows()
	case "darwin":
		return installMacOS()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// UninstallDaemon removes the system service.
func UninstallDaemon() error {
	switch runtime.GOOS {
	case "linux":
		return uninstallLinux()
	case "windows":
		return uninstallWindows()
	case "darwin":
		return uninstallMacOS()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// StartDaemon starts the system service.
func StartDaemon() error {
	switch runtime.GOOS {
	case "linux":
		return exec.Command("systemctl", "start", "omninode").Run()
	case "windows":
		return exec.Command("sc", "start", "omninode").Run()
	case "darwin":
		return exec.Command("launchctl", "start", "com.omninode.daemon").Run()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// StopDaemon stops the system service.
func StopDaemon() error {
	switch runtime.GOOS {
	case "linux":
		return exec.Command("systemctl", "stop", "omninode").Run()
	case "windows":
		return exec.Command("sc", "stop", "omninode").Run()
	case "darwin":
		return exec.Command("launchctl", "stop", "com.omninode.daemon").Run()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// PrintStatus shows daemon status.
func PrintStatus() {
	fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Println("Daemon status: not yet implemented")
}

func installLinux() error {
	service := `[Unit]
Description=Omninode - Universal Agent Node
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/omninode start
Restart=always
RestartSec=5
User=%s

[Install]
WantedBy=multi-user.target
`
	user := os.Getenv("SUDO_USER")
	if user == "" {
		user = "root"
	}

	servicePath := "/etc/systemd/system/omninode.service"
	if err := os.WriteFile(servicePath, []byte(fmt.Sprintf(service, user)), 0644); err != nil {
		return fmt.Errorf("write service file: %w", err)
	}

	exec.Command("systemctl", "daemon-reload").Run()
	exec.Command("systemctl", "enable", "omninode").Run()
	return exec.Command("systemctl", "start", "omninode").Run()
}

func uninstallLinux() error {
	exec.Command("systemctl", "stop", "omninode").Run()
	exec.Command("systemctl", "disable", "omninode").Run()
	return os.Remove("/etc/systemd/system/omninode.service")
}

func installWindows() error {
	exePath, _ := os.Executable()
	return exec.Command("sc", "create", "omninode",
		"binPath=", exePath+" start",
		"start=", "auto",
	).Run()
}

func uninstallWindows() error {
	exec.Command("sc", "stop", "omninode").Run()
	return exec.Command("sc", "delete", "omninode").Run()
}

func installMacOS() error {
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.omninode.daemon</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/omninode</string>
        <string>start</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
</dict>
</plist>`

	home, _ := os.UserHomeDir()
	plistPath := filepath.Join(home, "Library", "LaunchAgents", "com.omninode.daemon.plist")
	if err := os.WriteFile(plistPath, []byte(plist), 0644); err != nil {
		return err
	}
	return exec.Command("launchctl", "load", plistPath).Run()
}

func uninstallMacOS() error {
	home, _ := os.UserHomeDir()
	plistPath := filepath.Join(home, "Library", "LaunchAgents", "com.omninode.daemon.plist")
	exec.Command("launchctl", "unload", plistPath).Run()
	return os.Remove(plistPath)
}
