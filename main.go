// Command envdiff compares two captured environment files.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/olstov-s-n/envdiff-cli/internal/envfile"
)

const (
	exitSame    = 0
	exitDiffers = 1
	exitFailure = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	flags.SetOutput(stderr)
	leftPath := flags.String("left", "", "baseline env file")
	rightPath := flags.String("right", "", "env file compared against the baseline")
	format := flags.String("format", "text", "output format: text or json")
	only := flags.String("only", "", "comma separated statuses to report")
	quiet := flags.Bool("quiet", false, "suppress the summary line")
	if err := flags.Parse(args); err != nil {
		return exitFailure
	}
	if *leftPath == "" || *rightPath == "" {
		fmt.Fprintln(stderr, "envdiff: --left and --right are required")
		return exitFailure
	}
	statuses, err := parseStatuses(*only)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitFailure
	}
	left, err := load(*leftPath)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitFailure
	}
	right, err := load(*rightPath)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return exitFailure
	}
	result := envfile.Compare(left, right).Filter(statuses...)
	switch *format {
	case "text":
		writeText(stdout, result, *quiet)
	case "json":
		if err := writeJSON(stdout, result); err != nil {
			fmt.Fprintf(stderr, "envdiff: %v\n", err)
			return exitFailure
		}
	default:
		fmt.Fprintf(stderr, "envdiff: unknown format %q\n", *format)
		return exitFailure
	}
	if len(result.Changes) == 0 {
		return exitSame
	}
	return exitDiffers
}

func load(path string) (*envfile.File, error) {
	handle, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	return envfile.Parse(path, handle)
}

func parseStatuses(raw string) ([]envfile.Status, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var statuses []envfile.Status
	for _, part := range strings.Split(raw, ",") {
		status := envfile.Status(strings.TrimSpace(part))
		switch status {
		case envfile.Added, envfile.Removed, envfile.Changed:
			statuses = append(statuses, status)
		default:
			return nil, fmt.Errorf("unknown status %q", part)
		}
	}
	return statuses, nil
}

func writeText(out io.Writer, result envfile.Result, quiet bool) {
	for _, change := range result.Changes {
		switch change.Status {
		case envfile.Added:
			fmt.Fprintf(out, "+ %s=%s\n", change.Key, change.Right)
		case envfile.Removed:
			fmt.Fprintf(out, "- %s=%s\n", change.Key, change.Left)
		default:
			fmt.Fprintf(out, "~ %s: %q -> %q\n", change.Key, change.Left, change.Right)
		}
	}
	if quiet {
		return
	}
	counts := result.Counts()
	fmt.Fprintf(out, "%d changes: %d added, %d removed, %d changed\n",
		len(result.Changes), counts[envfile.Added], counts[envfile.Removed], counts[envfile.Changed])
}

func writeJSON(out io.Writer, result envfile.Result) error {
	payload := make(map[string][]map[string]string, 3)
	for _, change := range result.Changes {
		item := map[string]string{"key": change.Key}
		if change.Status != envfile.Added {
			item["left"] = change.Left
		}
		if change.Status != envfile.Removed {
			item["right"] = change.Right
		}
		payload[string(change.Status)] = append(payload[string(change.Status)], item)
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(payload)
}
