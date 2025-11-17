# 设置脚本执行策略（仅首次运行时需要，按需取消注释）
# Set-ExecutionPolicy RemoteSigned -Scope CurrentUser

# 获取项目根目录，因为脚本在根目录的script子目录，所以取当前脚本路径的父目录，即为项目根目录
$rootDir = Split-Path -Path $PSScriptRoot -Parent

# 切换到项目根目录（目的是在项目根目录执行go build，这样就能正确处理-trimpath）
Set-Location -Path "$rootDir"

# 设置输出目录
$outputDir = Join-Path $rootDir "bin"
if (-not (Test-Path $outputDir)) {
    New-Item -ItemType Directory -Path $outputDir
}

# 设置main.go所在的目录(根目录的cmd/version-tools子目录)
$mainDir = Join-Path $rootDir "cmd"
$mainDir = Join-Path $mainDir "version-tools"

# 定义构建函数
function Build-GoApp {
    param(
        [string]$goos,
        [string]$goarch,
        [string]$cc,
        [string]$cxx,
        [string]$output
    )

    # 设置环境变量
    $env:GOOS = $goos
    $env:GOARCH = $goarch
    $env:CGO_ENABLED = "1"
    if ($cc) { $env:CC = $cc }
    if ($cxx) { $env:CXX = $cxx }

    # 构建命令
    $ldflags = "-s -w"

    # 构建命令参数数组（关键：避免使用字符串拼接）
    $buildArgs = @(
        "build",
        "--ldflags", $ldflags,
        "-trimpath",
        # "-x",
        "-v",
        "-o", $output,
        $mainDir
    )

    Write-Host "正在构建：GOOS=$goos GOARCH=$goarch CC=$cc"
    Write-Host "执行命令：go $buildArgs"

    # 执行构建
    & go $buildArgs

    if ($LASTEXITCODE -ne 0) {
        Write-Error "构建失败：GOOS=$goos GOARCH=$goarch"
        exit 1
    }

    # 使用 UPX 压缩（如果已安装）
    if (Get-Command upx -ErrorAction SilentlyContinue) {
        Write-Host "正在压缩：$output"
        upx -9 $output
    }
}

# 构建 Windows amd64 版本
Build-GoApp `
    -goos "windows" `
    -goarch "amd64" `
    -cc "x86_64-w64-mingw32-gcc" `
    -cxx "x86_64-w64-mingw32-g++" `
    -output (Join-Path $outputDir "version-tools.exe")

# 构建 Linux amd64 版本
Build-GoApp `
    -goos "linux" `
    -goarch "amd64" `
    -cc "x86_64-pc-linux-gnu-gcc" `
    -cxx "x86_64-pc-linux-gnu-g++" `
    -output (Join-Path $outputDir "version-tools")

# 构建 Linux arm64 版本
Build-GoApp `
    -goos "linux" `
    -goarch "arm64" `
    -cc "aarch64-linux-gnu-gcc" `
    -cxx "aarch64-linux-gnu-g++" `
    -output (Join-Path $outputDir "version-tools_aarch64")