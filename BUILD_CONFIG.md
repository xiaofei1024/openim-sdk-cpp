# 构建配置说明

## 已配置的工具链

### 1. Android NDK ✅
- **路径**: `/Users/wood/Library/Android/sdk/ndk/26.3.11579264`
- **环境变量**: `ANDROID_NDK_HOME`
- **支持架构**: arm, arm64, 386, amd64
- **最低 API 级别**: 21 (NDK 26+ 要求)

### 2. Windows 交叉编译工具链 ✅
- **工具**: `mingw-w64` (已通过 Homebrew 安装)
- **编译器**: 
  - 64位: `x86_64-w64-mingw32-gcc` (amd64)
  - 32位: `i686-w64-mingw32-gcc` (386)
- **路径**: `/opt/homebrew/bin/`
- **说明**: 自动构建 32 位和 64 位两个版本
- **输出目录**: 
  - `shared/windows/amd64/libopenimsdk.dll` (64位)
  - `shared/windows/386/libopenimsdk.dll` (32位)

### 3. Linux 交叉编译 ✅
- **方法**: 使用 Zig 交叉编译工具链（已安装并配置）
- **工具**: Zig 0.15.2 (通过 Homebrew 安装)
- **支持的架构**:
  - 64位: `amd64` (x86_64-linux-musl)
  - 32位: `386` (x86-linux-musl)
- **构建方式**: 
  - 运行 `mage buildLinux` 会自动使用 Zig 交叉编译
  - 或者运行 `mage build` 会包含 Linux 构建
- **说明**: 构建脚本会自动检测并使用 Zig 工具链，无需手动配置

### 4. macOS ✅
- **支持的架构**:
  - 64位: `arm64` (Apple Silicon)
  - 64位: `amd64` (Intel x86_64)
- **说明**: 支持在 Apple Silicon Mac 上交叉编译 Intel 版本
- **输出目录**: 
  - `shared/macos/arm64/libopenimsdk.dylib` (Apple Silicon)
  - `shared/macos/amd64/libopenimsdk.dylib` (Intel)

### 5. iOS ✅
- **支持的架构**: `arm64` (64位)
- **说明**: 主要用于 iOS 设备
- **输出目录**: `shared/ios/libopenimsdk.dylib`

## 构建命令

### 构建所有平台
```bash
mage build
```

### 单独构建
```bash
# Android
mage buildAndroid

# Windows
mage buildWindows

# macOS
mage buildMacOS

# iOS
mage buildIOS

# Linux (使用 Docker)
mage buildLinux
```

## 当前状态

- ✅ Go 版本: 1.24.1
- ✅ Android: 已配置，支持 API 21+，所有架构（arm, arm64, 386, amd64）
- ✅ Windows: 已配置，支持 32 位（386）和 64 位（amd64）
- ✅ macOS: 支持 arm64 和 amd64 两种架构
- ✅ iOS: 支持 arm64
- ✅ Linux: 使用 Docker 构建（支持 32 位和 64 位）

## 架构支持矩阵

| 平台 | 32位 (386) | 64位 (amd64/arm64) | 说明 |
|------|-----------|-------------------|------|
| Android | ✅ arm | ✅ arm64, amd64 | 所有架构都支持 |
| Windows | ✅ 386 | ✅ amd64 | 自动构建两个版本 |
| Linux | ✅ 386 | ✅ amd64 | 使用 Docker 自动构建 |
| macOS | - | ✅ arm64, amd64 | 支持 Apple Silicon 和 Intel |
| iOS | - | ✅ arm64 | 仅支持 64 位 |

*Linux 在 macOS 上交叉编译受限，建议使用 Docker 或 Linux 机器构建

