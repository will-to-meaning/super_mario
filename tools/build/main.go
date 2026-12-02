// Command build compiles the browser module and embeds it in the game binary.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"super-mario/pkg/version"
)

func main() {
	wasmOnly := flag.Bool("wasm-only", false, "build only the editor's browser assets")
	installer := flag.Bool("installer", false, "build the Windows x64 installer")
	iscc := flag.String("iscc", "", "path to the Inno Setup compiler (ISCC.exe)")
	flag.Parse()
	if err := build(*wasmOnly, *installer, *iscc); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(wasmOnly, installer bool, iscc string) error {
	if installer {
		if wasmOnly || runtime.GOOS != "windows" {
			return fmt.Errorf("-installer requires a full build on Windows")
		}
		var err error
		iscc, err = findISCC(iscc)
		if err != nil {
			return err
		}
	}
	web := filepath.Join("pkg", "editor", "web")
	runtimeScript, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return err
	}
	wasm := exec.Command("go", "build", "-ldflags=-s -w", "-o", filepath.Join(web, "editor.wasm"), "./cmd/wasm")
	wasm.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if err := run(wasm); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(web, "wasm_exec.js"), runtimeScript, 0o644); err != nil {
		return err
	}
	if wasmOnly {
		return nil
	}

	rawVersion, err := os.ReadFile("VERSION")
	if err != nil {
		return err
	}
	number := strings.TrimSpace(string(rawVersion))
	parsed, err := version.Parse(number)
	if err != nil {
		return fmt.Errorf("VERSION: %w", err)
	}
	commit, _ := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	ldflags := "-X super-mario/pkg/version.Number=" + number +
		" -X super-mario/pkg/version.Commit=" + strings.TrimSpace(string(commit))
	if runtime.GOOS != "windows" {
		return run(exec.Command("go", "build", "-ldflags", ldflags, "-o", filepath.Join("build", "super-mario.exe"), "./cmd/super-mario"))
	}
	resources, icon, err := windowsResources(parsed)
	if err != nil {
		return err
	}
	binary := filepath.Join("build", "super-mario.exe")
	if installer {
		binary = filepath.Join("build", "windows-install", "super-mario.exe")
		ldflags += " -X super-mario/pkg/catalog.installedBuild=1"
	}
	if err := writeBuildFile(filepath.Join("build", "super-mario.ico"), icon.SaveICO); err != nil {
		return err
	}
	err = writeBuildFile(binary, func(out io.Writer) error {
		raw, err := os.CreateTemp(filepath.Dir(binary), "raw-*.exe")
		if err != nil {
			return err
		}
		defer os.Remove(raw.Name())
		if err := raw.Close(); err != nil {
			return err
		}
		cmd := exec.Command("go", "build", "-ldflags", ldflags, "-o", raw.Name(), "./cmd/super-mario")
		if installer {
			cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64")
		}
		if err := run(cmd); err != nil {
			return err
		}
		src, err := os.Open(raw.Name())
		if err != nil {
			return err
		}
		defer src.Close()
		return resources.WriteToEXE(out, src)
	})
	if err != nil || !installer {
		return err
	}
	return run(exec.Command(iscc, "/DAppVersion="+number, "/DFileVersion="+windowsVersion(parsed), filepath.Join("packaging", "windows", "setup.iss")))
}

func writeBuildFile(path string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(path), ".output-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	writeErr := write(out)
	closeErr := out.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(out.Name(), path)
}

func run(cmd *exec.Cmd) error {
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", cmd, err)
	}
	return nil
}
