// Usage is as follows:
// go run main.go run <cmd> <args>
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("Bad command")
	}
}

// run creates new namespace
func run() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	cmd.Run()
}

func child() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	controlGroup()

	// Host name
	syscall.Sethostname([]byte("go-container"))
	// Root directory for container
	syscall.Chroot("/home/josh/fs/mounted")
	// Initial location in root directory
	os.Chdir("/")

	syscall.Mount("proc", "proc", "proc", 0, "")

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	syscall.Unmount("/poc", 0)

	cmd.Run()
}

// Limit number of procs that can run in container
func controlGroup() {
	cgroups := "/sys/fs/cgroup/"
	pids := filepath.Join(cgroups, "pids")
	err := os.Mkdir(filepath.Join(pids, "josh"), 0755)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}

	os.WriteFile(filepath.Join(pids, "josh/pids.max"), []byte("20"), 0700) // Sets limit to 20 procs

	os.WriteFile(filepath.Join(pids, "josh/notify_on_release"), []byte("1"), 0700)
	os.WriteFile(filepath.Join(pids, "josh/cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0700)
}
