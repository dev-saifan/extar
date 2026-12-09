package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runCmd(name string, args ...string) {
	if _, err := exec.LookPath(name); err != nil {
		fmt.Fprintf(os.Stderr, "extar: '%s' is not installed on your system.\n", name)
		os.Exit(1)
	}

	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\nextar: '%s' failed (see details above).\n", name)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`extar - simple tar & zip wrapper

Usage:
  extar compress <file/folder...> [out.tar.*|out.zip]   /  extar c <file/folder...> [out]
  extar extract <archive> [extra flags...]              /  extar x <archive> [extra flags...]
  extar list <archive>                                  /  extar l <archive>
  extar raw <any native tar args...>                    /  extar r <any native tar args...>`)
}

func isArchiveName(name string) bool {
	lower := strings.ToLower(name)
	exts := []string{".tar", ".zst", ".gz", ".tgz", ".xz", ".txz", ".bz2", ".tbz2", ".lz4", ".lzma", ".zip"}
	for _, ext := range exts {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func isZip(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".zip")
}

// isGNUTar checks if the system 'tar' is GNU tar (which doesn't natively handle .zip)
func isGNUTar() bool {
	out, err := exec.Command("tar", "--version").Output()
	return err == nil && strings.Contains(string(out), "GNU tar")
}

func main() {
	if len(os.Args) < 3 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "compress", "cmp", "c":
		args := os.Args[2:]
		var targets []string
		var out string

		// Auto-name as <first_target>.tar.zst if no archive filename is given
		if len(args) == 1 || !isArchiveName(args[len(args)-1]) {
			targets = args
			base := filepath.Base(strings.TrimRight(args[0], "/\\"))
			out = base + ".tar.zst"
		} else {
			targets = args[:len(args)-1]
			out = args[len(args)-1]
		}

		switch {
		case isZip(out) && isGNUTar():
			if _, err := exec.LookPath("bsdtar"); err == nil {
				runCmd("bsdtar", append([]string{"-a", "-cvf", out}, targets...)...)
			} else {
				runCmd("zip", append([]string{"-r", out}, targets...)...)
			}
		case strings.HasSuffix(strings.ToLower(out), ".zst"):
			runCmd("tar", append([]string{"--zstd", "-cvf", out}, targets...)...)
		default:
			runCmd("tar", append([]string{"--auto-compress", "-cvf", out}, targets...)...)
		}

	case "extract", "ext", "x":
		archive := os.Args[2]
		if isZip(archive) && isGNUTar() {
			if _, err := exec.LookPath("bsdtar"); err == nil {
				runCmd("bsdtar", append([]string{"-xvf"}, os.Args[2:]...)...)
			} else {
				runCmd("unzip", os.Args[2:]...)
			}
			return
		}
		runCmd("tar", append([]string{"-xvf"}, os.Args[2:]...)...)

	case "list", "ls", "l":
		archive := os.Args[2]
		if isZip(archive) && isGNUTar() {
			if _, err := exec.LookPath("bsdtar"); err == nil {
				runCmd("bsdtar", append([]string{"-tvf"}, os.Args[2:]...)...)
			} else {
				runCmd("unzip", "-l", archive)
			}
			return
		}
		runCmd("tar", append([]string{"-tvf"}, os.Args[2:]...)...)

	case "raw", "r":
		runCmd("tar", os.Args[2:]...)

	default:
		fmt.Printf("extar: unknown command '%s'\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}
