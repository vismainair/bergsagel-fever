package cmd

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

// Built with: cargo install usvg --target wasm32-wasip1 --root ./out
// Pin the usvg version here when you rebuild.
//
//go:embed usvg.wasm
var usvgWasm []byte

// runUsvg simplifies a messy SVG using the embedded usvg WASM module.
func runUsvg(ctx context.Context, svg string) (string, error) {
	rtCfg := wazero.NewRuntimeConfig()

	// The compilation cache is an optimization. If it fails, run uncached.
	if cacheRoot, err := os.UserCacheDir(); err == nil {
		if cache, err := wazero.NewCompilationCacheWithDir(filepath.Join(cacheRoot, "bsgl")); err == nil {
			defer cache.Close(ctx)
			rtCfg = rtCfg.WithCompilationCache(cache)
		}
	}

	rt := wazero.NewRuntimeWithConfig(ctx, rtCfg)
	defer rt.Close(ctx)

	wasi_snapshot_preview1.MustInstantiate(ctx, rt)

	var out, stderr bytes.Buffer
	cfg := wazero.NewModuleConfig().
		WithArgs("usvg", "-", "-c"). // argv[0] is required
		WithStdin(strings.NewReader(svg)).
		WithStdout(&out).
		WithStderr(&stderr)

	// Instantiating runs _start, i.e. main() of usvg.
	if _, err := rt.InstantiateWithConfig(ctx, usvgWasm, cfg); err != nil {
		// A clean exit(0) is reported as an ExitError with code 0. Not a failure.
		var exit *sys.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 0 {
			return "", fmt.Errorf("usvg failed: %w (%s)", err, stderr.String())
		}
	}
	return out.String(), nil
}
