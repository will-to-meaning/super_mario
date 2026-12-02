package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tc-hib/winres"
	fileversion "github.com/tc-hib/winres/version"

	"super-mario/pkg/version"
)

func findISCC(path string) (string, error) {
	if path != "" {
		return filepath.Abs(path)
	}
	if path, err := exec.LookPath("ISCC.exe"); err == nil {
		return path, nil
	}
	dirs := []string{filepath.Join("build", ".inno")}
	for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		dir := os.Getenv(key)
		if dir == "" {
			continue
		}
		if key == "LOCALAPPDATA" {
			dir = filepath.Join(dir, "Programs")
		}
		for _, name := range []string{"Inno Setup 6", "Inno Setup 7"} {
			dirs = append(dirs, filepath.Join(dir, name))
		}
	}
	for _, dir := range dirs {
		path := filepath.Join(dir, "ISCC.exe")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return filepath.Abs(path)
		}
	}
	return "", fmt.Errorf("ISCC.exe not found; install Inno Setup 6.5 or newer or pass -iscc")
}

func windowsVersion(v version.Parsed) string {
	return fmt.Sprintf("%d.%d.%d.0", v.Major, v.Minor, v.Patch)
}

func windowsResources(v version.Parsed) (*winres.ResourceSet, *winres.Icon, error) {
	if max(v.Major, v.Minor, v.Patch) > 65535 {
		return nil, nil, fmt.Errorf("Windows version components must fit in 16 bits")
	}
	source, err := os.Open(filepath.Join("pkg", "editor", "web", "super-mario.ico"))
	if err != nil {
		return nil, nil, err
	}
	defer source.Close()
	icon, err := winres.LoadICO(source)
	if err != nil {
		return nil, nil, err
	}
	rs := &winres.ResourceSet{}
	if err := rs.SetIcon(winres.ID(1), icon); err != nil {
		return nil, nil, err
	}
	numeric := [4]uint16{uint16(v.Major), uint16(v.Minor), uint16(v.Patch)}
	info := fileversion.Info{FileVersion: numeric, ProductVersion: numeric}
	for key, value := range map[string]string{
		fileversion.FileDescription:  "Super Mario",
		fileversion.FileVersion:      windowsVersion(v),
		fileversion.ProductName:      "Super Mario",
		fileversion.ProductVersion:   v.String(),
		fileversion.OriginalFilename: "super-mario.exe",
	} {
		if err := info.Set(fileversion.LangDefault, key, value); err != nil {
			return nil, nil, err
		}
	}
	rs.SetVersionInfo(info)
	return rs, icon, nil
}
