//go:build mage
// +build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

var (
	soName  = "libopenimsdk" //
	outPath = "../shared/"
	goSrc   = "go" //
)

var Default = Build

// BuildAll compiles the project for all platforms.
func Build() {
	if err := BuildAndroid(); err != nil {
		fmt.Println("Error building for Android:", err)
	}
	if err := BuildMacOS(); err != nil {
		fmt.Println("Error building for macOS:", err)
	}
	if err := BuildIOS(); err != nil {
		fmt.Println("Error building for iOS:", err)
	}
	if err := BuildLinux(); err != nil {
		fmt.Println("Error building for Linux:", err)
	}
	if err := BuildWindows(); err != nil {
		fmt.Println("Error building for Windows:", err)
	}
}

// BuildAndroid compiles the project for Android.
func BuildAndroid() error {
	// NDK 26+ requires minimum API level 21
	architectures := []struct {
		Arch, API string
	}{
		{"arm", "21"},
		{"arm64", "21"},
		{"386", "21"},
		{"amd64", "21"},
	}

	for _, arch := range architectures {
		if err := buildAndroid(outPath+"android", arch.Arch, arch.API); err != nil {
			fmt.Printf("Failed to build for %s: %v\n", arch.Arch, err)
		}
	}
	return nil
}

// BuildMacOS compiles the project for macOS.
// Builds both arm64 (Apple Silicon) and amd64 (Intel) versions.
func BuildMacOS() error {
	fmt.Println("Building for macOS...")

	baseOutPath := outPath + "macos"
	architectures := []struct {
		Arch string
		Name string
	}{
		{"arm64", "Apple Silicon"},
		{"amd64", "Intel"},
	}

	successCount := 0

	for _, archInfo := range architectures {
		fmt.Printf("Building macOS %s (%s)...\n", archInfo.Arch, archInfo.Name)

		archOutPath := baseOutPath + "/" + archInfo.Arch
		if err := os.MkdirAll(archOutPath, 0755); err != nil {
			fmt.Printf("Failed to create output directory %s: %v\n", archOutPath, err)
			continue
		}

		// Configure compiler flags for cross-compilation
		cc := "clang"
		ccFlags := ""
		if archInfo.Arch == "amd64" && runtime.GOARCH == "arm64" {
			// Cross-compile x86_64 on Apple Silicon
			ccFlags = "-arch x86_64"
			fmt.Println("Cross-compiling x86_64 on Apple Silicon...")
		} else if archInfo.Arch == "arm64" {
			ccFlags = "-arch arm64"
		}

		env := []string{
			"CGO_ENABLED=1",
			"GOOS=darwin",
			"GOARCH=" + archInfo.Arch,
		}

		// Set CC with architecture flags if needed
		if ccFlags != "" {
			env = append(env, "CC="+cc+" "+ccFlags)
			env = append(env, "CGO_CFLAGS="+ccFlags)
			env = append(env, "CGO_LDFLAGS="+ccFlags)
		} else {
			env = append(env, "CC="+cc)
		}

		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-trimpath", "-ldflags=-s -w", "-o", archOutPath+"/"+soName+".dylib", ".")
		cmd.Dir = goSrc
		cmd.Env = append(os.Environ(), env...)
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout

		if err := cmd.Run(); err != nil {
			fmt.Printf("Failed to build macOS %s: %v\n", archInfo.Arch, err)
			// Show more details for debugging
			fmt.Printf("Tried with CC=%s\n", func() string {
				for _, e := range env {
					if strings.HasPrefix(e, "CC=") {
						return e
					}
				}
				return "clang"
			}())
			continue
		}
		fmt.Printf("Build for macOS %s completed successfully.\n", archInfo.Arch)
		successCount++
	}

	if successCount == 0 {
		return fmt.Errorf("failed to build any macOS architecture")
	}
	fmt.Printf("macOS build completed: %d/%d architectures succeeded\n", successCount, len(architectures))
	return nil
}

// BuildIOS compiles the project for iOS.
// Note: Currently builds the same as macOS since CGO doesn't distinguish iOS from macOS.
// For production iOS apps, you may need additional iOS SDK configuration.
func BuildIOS() error {
	fmt.Println("Building for iOS...")
	outPath += "ios"
	arch := os.Getenv("GOARCH")

	if len(arch) == 0 {
		arch = "arm64" // iOS primarily uses arm64
	}

	env := []string{
		"CGO_ENABLED=1",
		"GOOS=darwin",
		"GOARCH=" + arch,
		"CC=clang",
	}

	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-trimpath", "-ldflags=-s -w", "-o", outPath+"/"+soName+".dylib", ".")
	cmd.Dir = goSrc
	cmd.Env = append(os.Environ(), env...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		fmt.Printf("Failed to build for iOS: %v\n", err)
		return err
	}
	fmt.Println("Build for iOS completed successfully.")
	return nil
}

// BuildLinux compiles the project for Linux using cross-compilation toolchain.
// Builds both 32-bit (386) and 64-bit (amd64) versions.
func BuildLinux() error {
	fmt.Println("Building for Linux using cross-compilation toolchain...")

	baseOutPath := outPath + "linux"
	architectures := []struct {
		Arch string
		Name string
		CCs  []string // Possible cross-compiler names
	}{
		{"amd64", "x86_64", []string{
			"zig", // Try Zig first (lightweight)
			"x86_64-linux-musl-gcc",
			"x86_64-linux-gnu-gcc",
		}},
		{"386", "i686", []string{
			"zig", // Try Zig first
			"i686-linux-musl-gcc",
			"i686-linux-gnu-gcc",
		}},
	}

	successCount := 0

	for _, archInfo := range architectures {
		fmt.Printf("Building Linux %s (%s)...\n", archInfo.Arch, archInfo.Name)

		// Find cross-compiler for this architecture
		var cc string
		var useZig bool
		for _, possibleCC := range archInfo.CCs {
			if path, err := exec.LookPath(possibleCC); err == nil {
				cc = path
				useZig = (possibleCC == "zig")
				fmt.Printf("Found cross-compiler: %s\n", cc)
				break
			}
		}

		if len(cc) == 0 {
			fmt.Printf("Warning: No Linux %s cross-compiler found. Skipping.\n", archInfo.Arch)
			fmt.Println("Install options:")
			fmt.Println("  1. Zig (recommended): Download from https://ziglang.org/download/")
			fmt.Println("  2. musl-cross: Download from https://musl.cc/")
			continue
		}

		// Create architecture-specific output directory
		archOutPath := baseOutPath + "/" + archInfo.Arch
		if err := os.MkdirAll(archOutPath, 0755); err != nil {
			fmt.Printf("Failed to create output directory %s: %v\n", archOutPath, err)
			continue
		}

		env := []string{
			"CGO_ENABLED=1",
			"GOOS=linux",
			"GOARCH=" + archInfo.Arch,
		}

		// Configure compiler based on toolchain
		if useZig {
			// Use Zig as cross-compiler
			target := ""
			if archInfo.Arch == "amd64" {
				target = "x86_64-linux-musl"
			} else if archInfo.Arch == "386" {
				target = "x86-linux-musl" // Zig uses 'x86' not 'i386'
			}
			env = append(env, fmt.Sprintf("CC=%s cc -target %s", cc, target))
			env = append(env, fmt.Sprintf("CXX=%s c++ -target %s", cc, target))
		} else {
			// Use traditional cross-compiler
			env = append(env, "CC="+cc)
			if strings.Contains(cc, "musl") {
				// musl toolchain
				env = append(env, "CXX="+strings.Replace(cc, "-gcc", "-g++", 1))
			} else {
				// gnu toolchain
				env = append(env, "CXX="+strings.Replace(cc, "gcc", "g++", 1))
			}
		}

		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-trimpath", "-ldflags=-s -w", "-o", archOutPath+"/"+soName+".so", ".")
		cmd.Dir = goSrc
		cmd.Env = append(os.Environ(), env...)
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout

		if err := cmd.Run(); err != nil {
			fmt.Printf("Failed to build Linux %s: %v\n", archInfo.Arch, err)
			continue
		}
		fmt.Printf("Build for Linux %s completed successfully.\n", archInfo.Arch)
		successCount++
	}

	if successCount == 0 {
		return fmt.Errorf("failed to build any Linux architecture. Please install a cross-compilation toolchain (Zig or musl-cross)")
	}
	fmt.Printf("Linux build completed: %d/%d architectures succeeded\n", successCount, len(architectures))
	return nil
}

// BuildWindows compiles the project for Windows.
// Builds both 32-bit (386) and 64-bit (amd64) versions.
func BuildWindows() error {
	fmt.Println("Building for Windows...")

	architectures := []struct {
		Arch string
		CC   string
	}{
		{"amd64", "x86_64-w64-mingw32-gcc"},
		{"386", "i686-w64-mingw32-gcc"},
	}

	baseOutPath := outPath + "windows"
	successCount := 0

	for _, archInfo := range architectures {
		fmt.Printf("Building Windows %s...\n", archInfo.Arch)

		// Find the cross-compiler for this architecture
		cc, err := exec.LookPath(archInfo.CC)
		if err != nil {
			fmt.Printf("Warning: %s not found, skipping Windows %s build\n", archInfo.CC, archInfo.Arch)
			continue
		}
		fmt.Printf("Found Windows cross-compiler: %s\n", cc)

		// Create architecture-specific output directory
		archOutPath := baseOutPath + "/" + archInfo.Arch
		if err := os.MkdirAll(archOutPath, 0755); err != nil {
			fmt.Printf("Failed to create output directory %s: %v\n", archOutPath, err)
			continue
		}

		env := []string{
			"CGO_ENABLED=1",
			"GOOS=windows",
			"GOARCH=" + archInfo.Arch,
			"CC=" + cc,
		}

		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-trimpath", "-ldflags=-s -w", "-o", archOutPath+"/"+soName+".dll", ".")
		cmd.Dir = goSrc
		cmd.Env = append(os.Environ(), env...)
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout

		if err := cmd.Run(); err != nil {
			fmt.Printf("Failed to build Windows %s: %v\n", archInfo.Arch, err)
			continue
		}
		fmt.Printf("Build for Windows %s completed successfully.\n", archInfo.Arch)
		successCount++
	}

	if successCount == 0 {
		return fmt.Errorf("failed to build any Windows architecture")
	}
	fmt.Printf("Windows build completed: %d/%d architectures succeeded\n", successCount, len(architectures))
	return nil
}

// buildAndroid builds the Android library for the specified architecture.
func buildAndroid(aOutPath, arch, apiLevel string) error {
	fmt.Printf("Building for %s...\n", arch)

	ndkPath := os.Getenv("ANDROID_NDK_HOME")
	if ndkPath == "" {
		return fmt.Errorf("ANDROID_NDK_HOME environment variable is not set")
	}

	osSuffix := ""
	if runtime.GOOS == "windows" {
		osSuffix = ".cmd" //
	}

	// Detect the correct prebuilt directory
	// NDK typically provides darwin-x86_64 even on Apple Silicon (runs via Rosetta 2)
	prebuiltOS := runtime.GOOS
	if runtime.GOOS == "darwin" {
		// Try darwin-arm64 first, fallback to darwin-x86_64
		arm64Path := ndkPath + "/toolchains/llvm/prebuilt/darwin-arm64"
		x86Path := ndkPath + "/toolchains/llvm/prebuilt/darwin-x86_64"
		if _, err := os.Stat(arm64Path); err == nil {
			prebuiltOS = "darwin-arm64"
		} else if _, err := os.Stat(x86Path); err == nil {
			prebuiltOS = "darwin-x86_64"
		} else {
			return fmt.Errorf("cannot find Android NDK prebuilt directory (checked darwin-arm64 and darwin-x86_64)")
		}
	}
	ccBasePath := ndkPath + "/toolchains/llvm/prebuilt/" + prebuiltOS + "/bin/"

	var cc string
	switch arch {
	case "arm":
		cc = ccBasePath + "armv7a-linux-androideabi" + apiLevel + "-clang" + osSuffix
	case "arm64":
		cc = ccBasePath + "aarch64-linux-android" + apiLevel + "-clang" + osSuffix
	case "386":
		cc = ccBasePath + "i686-linux-android" + apiLevel + "-clang" + osSuffix
	case "amd64":
		cc = ccBasePath + "x86_64-linux-android" + apiLevel + "-clang" + osSuffix
	}

	env := []string{
		"CGO_ENABLED=1",
		"GOOS=android",
		"GOARCH=" + arch,
		"CC=" + cc,
	}
	cmd := exec.Command("go", "build", "-buildmode=c-shared", "-trimpath", "-ldflags=-s -w", "-o", aOutPath+"/"+arch+"/"+soName+".so", ".")
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	cmd.Dir = goSrc
	cmd.Env = append(os.Environ(), env...)
	return cmd.Run()
}
