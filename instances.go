package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/EmreErdogan/mds/internal/instance"
)

// listInstances implements "mds list".
func listInstances(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("usage: mds list")
	}
	list, err := instance.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Println("no mds instances running")
		return nil
	}
	printInstances(os.Stdout, list, false)
	return nil
}

// stopInstances implements "mds stop [port|pid ...] [--all]".
func stopInstances(args []string) error {
	list, err := instance.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Println("no mds instances running")
		return nil
	}

	var pick []instance.Instance
	switch {
	case len(args) == 1 && (args[0] == "--all" || args[0] == "all"):
		pick = list
	case len(args) > 0:
		for _, a := range args {
			inst, err := findInstance(list, a)
			if err != nil {
				return err
			}
			pick = append(pick, inst)
		}
	case isTerminal(os.Stdin):
		pick, err = promptInstances(list)
		if err != nil || len(pick) == 0 {
			return err
		}
	default:
		printInstances(os.Stderr, list, false)
		return fmt.Errorf("say which to stop: mds stop <port>... or mds stop --all")
	}

	failed := 0
	for _, inst := range pick {
		if err := instance.Stop(inst); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			failed++
			continue
		}
		fmt.Printf("stopped :%d  %s\n", inst.Port, displayTarget(inst.Target))
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d not stopped", failed, len(pick))
	}
	return nil
}

// findInstance matches a port, or failing that a process id.
func findInstance(list []instance.Instance, arg string) (instance.Instance, error) {
	n, err := strconv.Atoi(strings.TrimPrefix(arg, ":"))
	if err != nil {
		return instance.Instance{}, fmt.Errorf("%q is not a port or process id", arg)
	}
	for _, inst := range list {
		if inst.Port == n {
			return inst, nil
		}
	}
	for _, inst := range list {
		if inst.PID == n {
			return inst, nil
		}
	}
	return instance.Instance{}, fmt.Errorf("no mds instance on port %d (see mds list)", n)
}

// promptInstances shows a numbered list and reads the user's choice.
func promptInstances(list []instance.Instance) ([]instance.Instance, error) {
	printInstances(os.Stdout, list, true)
	fmt.Print("\nStop which? Numbers separated by spaces, \"all\", or Enter to cancel: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	fields := strings.Fields(line)
	if len(fields) == 1 && fields[0] == "all" {
		return list, nil
	}
	var pick []instance.Instance
	for _, f := range fields {
		i, err := strconv.Atoi(f)
		if err != nil || i < 1 || i > len(list) {
			return nil, fmt.Errorf("%q is not a number from the list (1-%d)", f, len(list))
		}
		pick = append(pick, list[i-1])
	}
	return pick, nil
}

// printInstances writes the instances as a table, numbered when asked.
func printInstances(w io.Writer, list []instance.Instance, numbered bool) {
	bold, reset := "", ""
	if f, ok := w.(*os.File); ok && isTerminal(f) && os.Getenv("NO_COLOR") == "" {
		bold, reset = "\033[1m", "\033[0m"
	}
	noun := "instances"
	if len(list) == 1 {
		noun = "instance"
	}
	fmt.Fprintf(w, "%d mds %s running\n\n", len(list), noun)

	var buf strings.Builder
	tw := tabwriter.NewWriter(&buf, 0, 0, 3, ' ', 0)
	head := "PORT\tPID\tUP\tSERVING\tURL"
	if numbered {
		head = "#\t" + head
	}
	fmt.Fprintf(tw, "  %s\n", head)
	for i, inst := range list {
		row := fmt.Sprintf("%d\t%d\t%s\t%s\thttp://%s/", inst.Port, inst.PID,
			uptime(time.Since(inst.Started)), displayTarget(inst.Target), instance.DialAddr(inst))
		if numbered {
			row = strconv.Itoa(i+1) + "\t" + row
		}
		fmt.Fprintf(tw, "  %s\n", row)
	}
	tw.Flush()
	// Style the header after layout so escape codes don't count as width.
	header, rows, _ := strings.Cut(buf.String(), "\n")
	fmt.Fprintf(w, "%s%s%s\n%s", bold, header, reset, rows)
}

// displayTarget shortens the home directory to ~ and marks directories.
func displayTarget(target string) string {
	if target == "stdin" {
		return "(stdin)"
	}
	s := target
	if home, err := os.UserHomeDir(); err == nil {
		if rel, err := filepath.Rel(home, target); err == nil && !strings.HasPrefix(rel, "..") {
			s = filepath.Join("~", rel)
		}
	}
	if info, err := os.Stat(target); err == nil && info.IsDir() && !strings.HasSuffix(s, string(filepath.Separator)) {
		s += string(filepath.Separator)
	}
	return s
}

// uptime formats d coarsely: 42s, 5m, 2h 14m, 3d 4h.
func uptime(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dd %dh", int(d.Hours())/24, int(d.Hours())%24)
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
