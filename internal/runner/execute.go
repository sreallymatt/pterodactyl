package runner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/filter"
	"github.com/sreallymatt/pterodactyl/internal/version"
)

const modeEnvironmentVariable = "PTERODACTYL_MODE"

type Streams struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// Run builds and executes an ephemeral provider runner for the requested mode.
// optionally filtered by the provided selection, if a selection is nil, all config-enabled entities are generated.
func Run(ctx context.Context, mode string, selection *filter.Selection, streams Streams) error {
	if selection == nil {
		selection = &filter.Selection{}
	}

	if _, err := selection.Compile(); err != nil {
		return fmt.Errorf("invalid entity selection: %w", err)
	}

	cfg, err := config.Load(config.DefaultConfigPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	r, err := New(cfg)
	if err != nil {
		return fmt.Errorf("instantiating runner: %w", err)
	}
	r.Selection = *selection

	if err := r.Write(); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}

	// The runner binary is ephemeral and only executed once, so optimisations, inlining, debug
	// information, and VCS stamping are disbled. This reduces compiler and linker memory usage and build time for large providers (e.g. AzureRM).
	args := []string{ //nolint:prealloc // mArgs is 1-2, pre-allocating adds negligible performance gains
		"build",
		"-buildvcs=false",
		"-gcflags=all=-N -l",
		"-ldflags=-s -w",
		"-o",
		r.BinaryPath(),
	}

	mArgs, err := moduleArgs(cfg, version.Version())
	if err != nil {
		return fmt.Errorf("preparing runner module: %w", err)
	}
	args = append(args, mArgs...)
	args = append(args, Path)

	//nolint:gosec // G204: executable and arguments are fixed internally.
	build := exec.CommandContext(ctx, "go", args...)
	var output bytes.Buffer
	build.Stdout = &output
	build.Stderr = &output
	if err := build.Run(); err != nil {
		return fmt.Errorf("building ephemeral provider runner: %w\n%s", err, strings.TrimSpace(output.String()))
	}

	//nolint:gosec // G204: executable and arguments are fixed internally.
	command := exec.CommandContext(ctx, r.BinaryPath())
	command.Env = append(os.Environ(), modeEnvironmentVariable+"="+mode)
	command.Stdin = streams.Stdin
	command.Stdout = streams.Stdout
	command.Stderr = streams.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("executing ephemeral provider runner: %w", err)
	}

	return nil
}
