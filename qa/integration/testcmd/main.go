// testcmd is a multi-tool binary used as the backend process for integration tests.
// It provides various modes (echo, count, env dump, etc.) that are cross-platform
// and don't depend on shell availability.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: testcmd <command> [args...]")
		os.Exit(1)
	}

	args := os.Args[2:]

	switch os.Args[1] {
	case "echo", "mark-echo":
		// mark-echo creates the file named by its argument, so that a test can
		// tell whether the command was launched at all.
		if os.Args[1] == "mark-echo" {
			if err := os.WriteFile(args[0], []byte("launched"), 0600); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

	case "count":
		n := intArg(args, 0, 5)
		delay := intArg(args, 1, 100)
		for i := 1; i <= n; i++ {
			fmt.Println(i)
			if i < n && delay > 0 {
				time.Sleep(time.Duration(delay) * time.Millisecond)
			}
		}

	case "env":
		envs := os.Environ()
		sort.Strings(envs)
		for _, e := range envs {
			fmt.Println(e)
		}

	case "env-prefix":
		prefix := strArg(args, 0, "")
		envs := os.Environ()
		sort.Strings(envs)
		for _, e := range envs {
			if strings.HasPrefix(e, prefix) {
				fmt.Println(e)
			}
		}

	case "exit":
		code := intArg(args, 0, 1)
		msg := strArg(args, 1, "")
		if msg != "" {
			fmt.Println(msg)
		}
		os.Exit(code)

	case "stderr":
		fmt.Fprintln(os.Stderr, "stderr line")
		fmt.Println("stdout line")

	case "ignore-signals":
		// Prints its pid, then refuses every rung of websocketd's teardown
		// ladder except the last: SIGINT and SIGTERM are caught and reported
		// rather than obeyed, and stdin is never read, so closing it ends
		// nothing. Only SIGKILL stops this process.
		//
		// Reporting each signal on STDERR (which websocketd relays into its
		// own log) is what lets a test assert the *order* the ladder
		// escalated in, rather than only that the child eventually died.
		sigs := make(chan os.Signal, 16)
		signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
		fmt.Println(os.Getpid())
		for sig := range sigs {
			name := "OTHER"
			switch sig {
			case syscall.SIGINT:
				name = "SIGINT"
			case syscall.SIGTERM:
				name = "SIGTERM"
			}
			fmt.Fprintf(os.Stderr, "GOT-SIGNAL=%s\n", name)
		}

	case "output":
		for _, arg := range args {
			fmt.Println(arg)
		}

	case "welcome":
		msg := strArg(args, 0, "welcome")
		fmt.Println(msg)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

	case "slow-start":
		delay := intArg(args, 0, 1000)
		time.Sleep(time.Duration(delay) * time.Millisecond)
		fmt.Println("ready")
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

	case "infinite":
		delay := intArg(args, 0, 100)
		for {
			fmt.Println("tick")
			time.Sleep(time.Duration(delay) * time.Millisecond)
		}

	case "ignore-stdin":
		// Says it has started, then never reads stdin.
		fmt.Println("started")
		idle()

	case "hang":
		// Silent, and never reads stdin.
		idle()

	case "chatty-hang":
		// Never reads stdin, but keeps writing stdout.
		for {
			fmt.Println("tick")
			time.Sleep(10 * time.Millisecond)
		}

	case "slow-sink":
		// Ignores stdin for a while, then copies all of it to a file.
		time.Sleep(time.Duration(intArg(args, 0, 1000)) * time.Millisecond)
		f, err := os.Create(strArg(args, 1, ""))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		io.Copy(f, os.Stdin)
		f.Close()

	case "slow-lengths":
		// Ignores stdin for a while, then reports the length of each line.
		time.Sleep(time.Duration(intArg(args, 0, 1000)) * time.Millisecond)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			fmt.Println(len(scanner.Text()))
		}

	case "crlf":
		fmt.Print("line1\r\n")
		fmt.Print("line2\r\n")
		fmt.Print("line3\r\n")

	case "pid-echo":
		fmt.Println(os.Getpid())
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

	case "binary-echo":
		io.Copy(os.Stdout, os.Stdin)

	case "cgi":
		body := strArg(args, 0, "Hello from CGI")
		fmt.Printf("Content-Type: text/plain\r\n")
		fmt.Printf("\r\n")
		fmt.Print(body)

	case "multi-line":
		for _, arg := range args {
			fmt.Println(arg)
		}
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func intArg(args []string, idx, defaultVal int) int {
	if idx >= len(args) {
		return defaultVal
	}
	v, err := strconv.Atoi(args[idx])
	if err != nil {
		return defaultVal
	}
	return v
}

func strArg(args []string, idx int, defaultVal string) string {
	if idx >= len(args) {
		return defaultVal
	}
	return args[idx]
}

// idle does nothing until it is killed. A bare select{} would not do: the Go
// runtime reports it as a deadlock and exits at once. Tests kill websocketd
// without waiting for its sessions to end, so idle also returns when the
// parent process goes away, or after ten minutes where that cannot be seen
// (Windows).
func idle() {
	parent := os.Getppid()
	if parent == 1 {
		return // already orphaned: websocketd was killed while starting us
	}
	for end := time.Now().Add(10 * time.Minute); time.Now().Before(end) && os.Getppid() == parent; {
		time.Sleep(50 * time.Millisecond)
	}
}
