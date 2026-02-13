
package effects

import (
    "errors"
    "os/exec"
)

func KillProcess(pid string) error {
    return exec.Command("kill", "-9", pid).Run()
}

func BlockIP(ip string) error {
    return exec.Command("iptables", "-A", "INPUT", "-s", ip, "-j", "DROP").Run()
}

func QuarantineFile(path string) error {
    return errors.New("quarantine backend not implemented yet")
}
