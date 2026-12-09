#!powershell
#
# powershell -ExecutionPolicy Bypass -File .\scripts\build_windows.ps1
#
# gcloud auth application-default login

# Use "Continue" so that stderr output from native commands (e.g. CGo warnings)
# is not promoted to a terminating exception by the try/catch block.
# All native commands already check $LASTEXITCODE explicitly.
$ErrorActionPreference = "Continue"

mkdir -Force -path .\dist | Out-Null

function findVisualStudioInstall {
    if ($env:VSINSTALLDIR -and (Test-Path $env:VSINSTALLDIR)) {
        return $env:VSINSTALLDIR
    }

    $programFilesX86 = [Environment]::GetEnvironmentVariable("ProgramFiles(x86)")
    if ($programFilesX86) {
        $vswhere = Join-Path $programFilesX86 "Microsoft Visual Studio\Installer\vswhere.exe"
        if (Test-Path $vswhere) {
            $install = & $vswhere -latest -products * -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath 2>$null | Select-Object -First 1
            if ($install) {
                return $install
            }
        }
    }

    $instance = Get-CimInstance MSFT_VSInstance -Namespace root/cimv2/vs -ErrorAction SilentlyContinue | Sort-Object -Property Version -Descending | Select-Object -First 1
    if ($instance) {
        return $instance.InstallLocation
    }

    return $null
}

function findDumpbin {
    $dumpbin = Get-Command -Name "dumpbin.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($dumpbin) {
        return $dumpbin.Path
    }

    $vsInstall = findVisualStudioInstall
    if ($vsInstall) {
        $candidate = Get-ChildItem -Path (Join-Path $vsInstall "VC\Tools\MSVC\*\bin\Hostx64\x64\dumpbin.exe") -ErrorAction SilentlyContinue |
            Sort-Object -Property FullName -Descending |
            Select-Object -First 1
        if ($candidate) {
            return $candidate.FullName
        }
    }

    return $null
}

function normalizePathForCompare {
    param([string]$Path)

    if (-not $Path) {
        return ""
    }

    return ([IO.Path]::GetFullPath($Path).TrimEnd('\')).Replace('/', '\').ToLowerInvariant()
}

function convertToCMakePath {
    param([string]$Path)

    if (-not $Path) {
        return $Path
    }

    return ([IO.Path]::GetFullPath($Path)).Replace('\', '/')
}

function newCompilerPair($name, $cc, $cxx) {
    if ((Test-Path $cc) -and (Test-Path $cxx)) {
        return [pscustomobject]@{
            Name = $name
            CC = (Resolve-Path $cc).Path
            CXX = (Resolve-Path $cxx).Path
        }
    }
    return $null
}

function findWindowsCPUCompiler {
    $llvmMingwBins = @()
    if ($env:ProgramFiles) {
        $llvmMingwBins += Resolve-Path "$env:ProgramFiles\llvm-mingw-*-x86_64*\bin" -ErrorAction SilentlyContinue
    }
    if ($env:LOCALAPPDATA) {
        $llvmMingwBins += Resolve-Path "$env:LOCALAPPDATA\Microsoft\WinGet\Packages\MartinStorsjo.LLVM-MinGW*\llvm-mingw-*-x86_64*\bin" -ErrorAction SilentlyContinue
    }
    foreach ($bin in ($llvmMingwBins | Sort-Object -Property Path -Descending)) {
        $compiler = newCompilerPair "llvm-mingw" (Join-Path $bin.Path "x86_64-w64-mingw32-gcc.exe") (Join-Path $bin.Path "x86_64-w64-mingw32-g++.exe")
        if ($compiler) { return $compiler }
        $compiler = newCompilerPair "llvm-mingw" (Join-Path $bin.Path "gcc.exe") (Join-Path $bin.Path "g++.exe")
        if ($compiler) { return $compiler }
    }

    $compiler = newCompilerPair "MSYS2 clang64" "C:\msys64\clang64\bin\clang.exe" "C:\msys64\clang64\bin\clang++.exe"
    if ($compiler) { return $compiler }

    $compiler = newCompilerPair "MSYS2 UCRT64 GCC" "C:\msys64\ucrt64\bin\gcc.exe" "C:\msys64\ucrt64\bin\g++.exe"
    if ($compiler) { return $compiler }

    return $null
}

function msvcArchName {
    param([string]$Arch)

    switch -Regex ($Arch) {
        "^(arm64|aarch64)$" { return "arm64" }
        "^(amd64|x64|x86_64)$" { return "x64" }
        default { return $Arch }
    }
}

function hostMsvcArchName {
    try {
        if ((Get-CimInstance Win32_Processor | Select-Object -First 1).Architecture -eq 12) {
            return "arm64"
        }
    } catch {
        return "x64"
    }
    return "x64"
}

function ensureMsvcForNinja {
    param(
        [string]$TargetArch = $script:ARCH,
        [switch]$Optional
    )

    if ($env:CMAKE_GENERATOR -notlike "Ninja*") {
        if ($Optional) { return $true }
        return
    }

    $msvcTargetArch = msvcArchName $TargetArch
    $cl = Get-Command -Name "cl.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
    $needDevShell = -not $cl
    if ($cl -and $cl.Source -notmatch "[\\/]$msvcTargetArch[\\/]cl\.exe$") {
        $needDevShell = $true
    }

    if ($needDevShell) {
        $vsInstall = findVisualStudioInstall
        if ($vsInstall) {
            $devShell = Join-Path $vsInstall "Common7\Tools\Microsoft.VisualStudio.DevShell.dll"
            if (Test-Path $devShell) {
                Import-Module $devShell
                $hostArch = hostMsvcArchName
                Enter-VsDevShell -VsInstallPath $vsInstall -SkipAutomaticLocation -DevCmdArguments "-arch=$msvcTargetArch -host_arch=$hostArch -no_logo"
            }
        }
    }

    $cl = Get-Command -Name "cl.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
    if (-not $cl) {
        $message = "Ninja builds require MSVC cl.exe. Install Visual Studio C++ tools or run from a VS Developer shell."
        if ($Optional) {
            Write-Warning $message
            return $false
        }
        Write-Error $message
        exit(1)
    }
    if ($cl.Source -notmatch "[\\/]$msvcTargetArch[\\/]cl\.exe$") {
        $message = "Ninja build for $TargetArch requires MSVC $msvcTargetArch cl.exe, but PATH has $($cl.Source)"
        if ($Optional) {
            Write-Warning $message
            return $false
        }
        Write-Error $message
        exit(1)
    }
    if ($Optional) {
        Write-Host "MSVC $msvcTargetArch cl.exe available for Ninja builds"
        return $true
    }
    Write-Output "MSVC $msvcTargetArch cl.exe available for Ninja builds"
}

function saveEnvironment {
    $snapshot = @{}
    Get-ChildItem Env: | ForEach-Object {
        $snapshot[$_.Name] = $_.Value
    }
    return $snapshot
}

function restoreEnvironment {
    param($Snapshot)

    foreach ($item in Get-ChildItem Env:) {
        if (-not $Snapshot.ContainsKey($item.Name)) {
            Remove-Item "Env:$($item.Name)" -ErrorAction SilentlyContinue
        }
    }
    foreach ($name in $Snapshot.Keys) {
        Set-Item "Env:$name" $Snapshot[$name]
    }
}

function checkEnv {
    if ($null -ne $env:ARCH ) {
        $script:ARCH = $env:ARCH
    } else {
        # RuntimeInformation.OSArchitecture can report X64 on ARM64 Windows
        # when PowerShell itself is running under x64 emulation.
        $procArch = (Get-CimInstance Win32_Processor).Architecture
        switch ($procArch) {
            12 { $script:ARCH = "arm64" }
            9 { $script:ARCH = "amd64" }
            default {
                $arch=([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture)
                if ($null -ne $arch) {
                    $script:ARCH = ($arch.ToString().ToLower()).Replace("x64", "amd64")
                } else {
                    Write-Output "WARNING: old powershell detected, assuming amd64 architecture - set `$env:ARCH to override"
                    $script:ARCH="amd64"
                }
            }
        }
    }
    $script:TARGET_ARCH=$script:ARCH
    Write-host "Building for ${script:TARGET_ARCH}"
    Write-Output "Locating required tools and paths"
    $script:SRC_DIR=$PWD

    # Locate CUDA versions
    $cudaList=(get-item "C:\Program Files\NVIDIA GPU Computing Toolkit\CUDA\v*\bin\" -ea 'silentlycontinue')
    if ($cudaList.length -eq 0) {
        $d=(get-command -ea 'silentlycontinue' nvcc).path
        if ($null -ne $d) {
            $script:CUDA_DIRS=@($d| split-path -parent)
        }
    } else {
        # Favor newer patch versions if available
        $script:CUDA_DIRS=($cudaList | sort-object -Descending)
    }
    if ($script:CUDA_DIRS.length -gt 0) {
        Write-Output "Available CUDA Versions: $script:CUDA_DIRS"
    } else {
        Write-Output "No CUDA versions detected"
    }

    $arm64CCPath = (Get-Command -Name "aarch64-w64-mingw32-gcc.exe" -ErrorAction SilentlyContinue | Select-Object -First 1).Path
    $arm64CXXPath = (Get-Command -Name "aarch64-w64-mingw32-g++.exe" -ErrorAction SilentlyContinue | Select-Object -First 1).Path
    if (-not $arm64CCPath -or -not $arm64CXXPath) {
        $arm64Toolchain = Resolve-Path "C:\Program Files\llvm-mingw-*-x86_64*\bin" -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($arm64Toolchain) {
            $arm64CCPath = (Get-Item (Join-Path $arm64Toolchain.Path "aarch64-w64-mingw32-gcc.exe") -ErrorAction SilentlyContinue).FullName
            $arm64CXXPath = (Get-Item (Join-Path $arm64Toolchain.Path "aarch64-w64-mingw32-g++.exe") -ErrorAction SilentlyContinue).FullName
        }
    }
    # TODO: support other Windows ARM64 cross-compile toolchain layouts as needed.
    if ($arm64CCPath -and $arm64CXXPath -and $arm64CCPath -notlike "*\clangarm64\*" -and $arm64CXXPath -notlike "*\clangarm64\*") {
        $script:WINDOWS_ARM64_CROSS_COMPILE = $true
        $script:WINDOWS_ARM64_CC = $arm64CCPath
        $script:WINDOWS_ARM64_CXX = $arm64CXXPath
    } else {
        $script:WINDOWS_ARM64_CROSS_COMPILE = $false
    }

    # Locate ROCm installations
    $rocm7Dir=(get-item "C:\Program Files\AMD\ROCm\7.*" -ea 'silentlycontinue' | sort-object { [version]$_.Name } -Descending | select-object -First 1)
    if ($null -ne $rocm7Dir) {
        $script:HIP_PATH_V7=$rocm7Dir.FullName
    } elseif ($null -ne $env:HIP_PATH -and $env:HIP_PATH -match '[/\\]7\.') {
        $script:HIP_PATH_V7=$env:HIP_PATH
    }
    $rocm6Dir=(get-item "C:\Program Files\AMD\ROCm\6.*" -ea 'silentlycontinue' | sort-object { [version]$_.Name } -Descending | select-object -First 1)
    if ($null -ne $rocm6Dir) {
        $script:HIP_PATH_V6=$rocm6Dir.FullName
    } elseif ($null -ne $env:HIP_PATH -and $env:HIP_PATH -match '[/\\]6\.') {
        $script:HIP_PATH_V6=$env:HIP_PATH
    }
    # Default to v7
    $script:HIP_PATH=$script:HIP_PATH_V7
    if (-not $script:HIP_PATH) {
        $script:HIP_PATH=$script:HIP_PATH_V6
    }
    
    $inoSetup=(get-item "C:\Program Files*\Inno Setup*\")
    if ($inoSetup.length -gt 0) {
        $script:INNO_SETUP_DIR=$inoSetup[0]
    }

    $script:DIST_DIR="${script:SRC_DIR}\dist\windows-${script:TARGET_ARCH}"
    $env:CGO_ENABLED="1"
    if (-not $env:CGO_CFLAGS) {
        $env:CGO_CFLAGS = "-O3"
    }
    if (-not $env:CGO_CXXFLAGS) {
        $env:CGO_CXXFLAGS = "-O3"
    }
    Write-Output "Checking version"
    if (!$env:VERSION) {
        $data=(git describe --tags --first-parent --abbrev=7 --long --dirty --always)
        $pattern="v(.+)"
        if ($data -match $pattern) {
            $script:VERSION=$matches[1]
        }
    } else {
        $script:VERSION=$env:VERSION
    }
    $pattern = "(\d+[.]\d+[.]\d+).*"
    if ($script:VERSION -match $pattern) {
        $script:PKG_VERSION=$matches[1]
    } else {
        $script:PKG_VERSION="0.0.0"
    }
    Write-Output "Building Ollama $script:VERSION with package version $script:PKG_VERSION"

    # Note: Windows Kits 10 signtool crashes with GCP's plugin
    if ($null -eq $env:SIGN_TOOL) {
        ${script:SignTool}="C:\Program Files (x86)\Windows Kits\8.1\bin\x64\signtool.exe"
    } else {
        ${script:SignTool}=${env:SIGN_TOOL}
    }
    if ("${env:KEY_CONTAINER}") {
        if (Test-Path "${script:SRC_DIR}\ollama_inc.crt") {
            ${script:OLLAMA_CERT}=$(resolve-path "${script:SRC_DIR}\ollama_inc.crt")
            Write-host "Code signing enabled"
        } else {
            Write-Output "WARNING: KEY_CONTAINER is set but ollama_inc.crt not found at ${script:SRC_DIR}\ollama_inc.crt - code signing disabled"
        }
    } else {
        Write-Output "Code signing disabled - please set KEY_CONTAINERS to sign and copy ollama_inc.crt to the top of the source tree"
    }
    if (!$env:CMAKE_GENERATOR) {
        $ninja = Get-Command -Name "ninja.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($ninja) {
            $env:CMAKE_GENERATOR = "Ninja"
            Write-Output "Using CMake generator: Ninja"
        } else {
            Write-Output "Ninja not detected; using CMake default generator"
        }
    } else {
        Write-Output "Using CMake generator: $env:CMAKE_GENERATOR"
    }
    ensureMsvcForNinja
    if ($env:OLLAMA_BUILD_PARALLEL) {
        $script:JOBS=[int]$env:OLLAMA_BUILD_PARALLEL
    } else {
        # Use physical core count rather than logical processors (hyperthreads)
        # to avoid saturating the system during builds
        try {
            $cores = (Get-CimInstance Win32_Processor | Measure-Object -Property NumberOfCores -Sum).Sum
        } catch {
            $cores = 0
        }
        if ($cores -gt 0) {
            $script:JOBS = $cores
        } else {
            $script:JOBS = [Environment]::ProcessorCount
        }
    }
    Write-Output "Build parallelism: $script:JOBS (set OLLAMA_BUILD_PARALLEL to override)"
}


function cpu {
    mkdir -Force -path "${script:DIST_DIR}\" | Out-Null
    if ($script:ARCH -ne "arm64") {
        Remove-Item -ea 0 -recurse -force -path "${script:SRC_DIR}\dist\windows-${script:ARCH}"
        New-Item "${script:SRC_DIR}\dist\windows-${script:ARCH}\lib\ollama\" -ItemType Directory -ea 0

        $oldCC = $env:CC
        $oldCXX = $env:CXX
        $setCPUCompiler = $false
        try {
            if (-not $env:CC -and -not $env:CXX) {
                $cpuCompiler = findWindowsCPUCompiler
                if ($cpuCompiler) {
                    $env:CC = $cpuCompiler.CC
                    $env:CXX = $cpuCompiler.CXX
                    $setCPUCompiler = $true
                    Write-Output "Using $($cpuCompiler.Name) for Windows CPU backend variants"
                } else {
                    Write-Output "WARNING: llvm-mingw/MSYS2 compiler not found; CPU variants unsupported by MSVC will be skipped"
                }
            } elseif (-not $env:CC -or -not $env:CXX) {
                Write-Output "WARNING: set both CC and CXX for a custom Windows CPU compiler"
            }

            $cpuBuildDir = "${script:SRC_DIR}\build\llama-server-cpu"
            $cache = Join-Path $cpuBuildDir "CMakeCache.txt"
            if ($env:CXX -and (Test-Path $cache)) {
                $cachedCXX = Select-String -Path $cache -Pattern '^CMAKE_CXX_COMPILER:FILEPATH=(.*)$' | Select-Object -First 1
                if ($cachedCXX -and (normalizePathForCompare $cachedCXX.Matches[0].Groups[1].Value) -ne (normalizePathForCompare $env:CXX)) {
                    Write-Output "Reconfiguring Windows CPU build after compiler change"
                    Remove-Item -ea 0 -recurse -force -path $cpuBuildDir
                }
            }

            # Build llama-server from upstream source (CPU + base)
            & cmake -S llama\server --preset cpu_windows --install-prefix $script:DIST_DIR
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            $oldPath = $env:PATH
            if ($env:CXX -and [System.IO.Path]::IsPathRooted($env:CXX)) {
                # llama-ui-embed runs even with UI disabled; this ensures DLL dependencies are found.
                $cpuCompilerDir = Split-Path -Parent $env:CXX
                $env:PATH = "$cpuCompilerDir;$env:PATH"
            }
            & cmake --build build\llama-server-cpu --config Release --parallel $script:JOBS
            $env:PATH = $oldPath
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            & cmake --install build\llama-server-cpu --component llama-server --strip
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        } finally {
            if ($oldPath) {
                $env:PATH = $oldPath
            }
            if ($setCPUCompiler) {
                if ($null -eq $oldCC) {
                    Remove-Item Env:CC -ErrorAction SilentlyContinue
                } else {
                    $env:CC = $oldCC
                }
                if ($null -eq $oldCXX) {
                    Remove-Item Env:CXX -ErrorAction SilentlyContinue
                } else {
                    $env:CXX = $oldCXX
                }
            }
        }
    }
}

function cpuArm64 {
    if (-not $script:WINDOWS_ARM64_CROSS_COMPILE) {
        Write-Output "WARNING: skipping cpuArm64; Windows ARM64 cross-compiling is disabled due to missing tools"
        return
    }

    $arm64DistDir = "${script:SRC_DIR}\dist\windows-arm64"
    mkdir -Force -path "${arm64DistDir}\lib\ollama\" | Out-Null
    Remove-Item -ea 0 -recurse -force -path "${arm64DistDir}\lib\ollama"
    New-Item "${arm64DistDir}\lib\ollama\" -ItemType Directory -ea 0 | Out-Null

    # Cross-compile the Windows ARM64 CPU llama-server payload from an x64 host
    # with llvm-mingw. Upstream ggml only supports ARM CPU variant matrices on
    # Linux, Android, and Apple targets, so build one generic Windows ARM64 CPU
    # backend here instead of GGML_CPU_ALL_VARIANTS.
    $oldCC = $env:CC
    $oldCXX = $env:CXX
    $oldGenerator = $env:CMAKE_GENERATOR
    $oldGeneratorPlatform = $env:CMAKE_GENERATOR_PLATFORM
    $oldGeneratorToolset = $env:CMAKE_GENERATOR_TOOLSET
    $env:CC = $null
    $env:CXX = $null
    $env:CMAKE_GENERATOR_PLATFORM = $null
    $env:CMAKE_GENERATOR_TOOLSET = $null
    & cmake -S llama\server --preset cpu_arm64 --install-prefix $arm64DistDir
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    & cmake --build build\llama-server-cpu_arm64 --config Release --parallel $script:JOBS
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    & cmake --install build\llama-server-cpu_arm64 --component llama-server --strip
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    $env:CC = $oldCC
    $env:CXX = $oldCXX
    $env:CMAKE_GENERATOR = $oldGenerator
    $env:CMAKE_GENERATOR_PLATFORM = $oldGeneratorPlatform
    $env:CMAKE_GENERATOR_TOOLSET = $oldGeneratorToolset
}

function cuda11 {
    Write-Output "CUDA v11 is no longer supported"
}

function cudaCMakeArgs {
    param (
        [string]$cuda
    )

    $cudaRoot = convertToCMakePath $cuda
    $nvcc = "$cudaRoot/bin/nvcc.exe"
    $env:CUDACXX = $nvcc
    if ($env:CMAKE_GENERATOR -like "Ninja*") {
        return @("-DCUDAToolkit_ROOT:PATH=$cudaRoot", "-DCMAKE_CUDA_COMPILER:FILEPATH=$nvcc")
    }
    return @("-T", "cuda=$cuda", "-DCUDAToolkit_ROOT:PATH=$cudaRoot", "-DCMAKE_CUDA_COMPILER:FILEPATH=$nvcc")
}

function findCudaRoot {
    param (
        [string]$MajorVer,
        [string]$ExactVer
    )

    if ($ExactVer) {
        $envName = "CUDA_PATH_V$($ExactVer.Replace('.', '_'))"
        $candidates = @(
            [Environment]::GetEnvironmentVariable($envName),
            "C:\Program Files\NVIDIA GPU Computing Toolkit\CUDA\v$ExactVer"
        )

        foreach ($candidate in ($candidates | Where-Object { $_ } | Select-Object -Unique)) {
            if (Test-Path -LiteralPath (Join-Path $candidate "bin\nvcc.exe")) {
                return $candidate
            }
        }
    }

    if ("$script:CUDA_DIRS".Contains("v$MajorVer")) {
        foreach ($d in $Script:CUDA_DIRS){
            if ($d.FullName.Contains("v$MajorVer")) {
                if (test-path -literalpath (join-path -path $d -childpath "nvcc.exe" ) ) {
                    return ($d.FullName|split-path -parent)
                }
            }
        }
    }

    return $null
}

function cudaArm64CMakeArgs {
    param (
        [string]$cuda
    )

    $cudaRoot = convertToCMakePath $cuda
    $cudaArm64LibDir = Join-Path $cuda "lib\arm64"
    if (-not (Test-Path -LiteralPath $cudaArm64LibDir)) {
        Write-Error "CUDA at $cuda is missing Windows ARM64 import libraries under lib\arm64"
        exit(1)
    }

    $requiredLibs = @("cudart.lib", "cudart_static.lib", "cuda.lib", "cublas.lib", "cublasLt.lib")
    foreach ($lib in $requiredLibs) {
        $libPath = Join-Path $cudaArm64LibDir $lib
        if (-not (Test-Path -LiteralPath $libPath)) {
            Write-Error "CUDA at $cuda is missing Windows ARM64 import library $libPath"
            exit(1)
        }
    }

    $cudaLib = convertToCMakePath $cudaArm64LibDir
    $nvcc = "$cudaRoot/bin/nvcc.exe"
    $cl = Get-Command -Name "cl.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
    if (-not $cl -or $cl.Source -notmatch "[\\/]arm64[\\/]cl\.exe$") {
        Write-Error "CUDA Windows ARM64 builds require MSVC ARM64 cl.exe on PATH"
        exit(1)
    }
    $env:CUDACXX = $nvcc
    return @(
        "-DCUDAToolkit_ROOT:PATH=$cudaRoot",
        "-DCMAKE_CUDA_COMPILER:FILEPATH=$nvcc",
        "-DCUDAToolkit_LIBRARY_DIR:PATH=$cudaLib",
        "-DCUDA_CUDART:FILEPATH=$cudaLib/cudart.lib",
        "-DCUDA_cudart_LIBRARY:FILEPATH=$cudaLib/cudart.lib",
        "-DCUDA_cudart_static_LIBRARY:FILEPATH=$cudaLib/cudart_static.lib",
        "-DCUDA_cuda_driver_LIBRARY:FILEPATH=$cudaLib/cuda.lib",
        "-DCUDA_cublas_LIBRARY:FILEPATH=$cudaLib/cublas.lib",
        "-DCUDA_cublasLt_LIBRARY:FILEPATH=$cudaLib/cublasLt.lib"
    )
}

function cudaArm64UnavailableReason {
    param (
        [string]$cuda
    )

    $cudaArm64LibDir = Join-Path $cuda "lib\arm64"
    if (-not (Test-Path -LiteralPath $cudaArm64LibDir)) {
        return "missing Windows ARM64 import libraries under lib\arm64"
    }

    $requiredLibs = @("cudart.lib", "cudart_static.lib", "cuda.lib", "cublas.lib", "cublasLt.lib")
    foreach ($lib in $requiredLibs) {
        $libPath = Join-Path $cudaArm64LibDir $lib
        if (-not (Test-Path -LiteralPath $libPath)) {
            return "missing Windows ARM64 import library $libPath"
        }
    }

    return $null
}

function cudaArm64ArchitectureArgs {
    if ($env:OLLAMA_WOA_CUDA_ARCHITECTURES) {
        Write-Output "Overriding Windows ARM64 CUDA architectures: $env:OLLAMA_WOA_CUDA_ARCHITECTURES"
        return @("-DCMAKE_CUDA_ARCHITECTURES=$env:OLLAMA_WOA_CUDA_ARCHITECTURES")
    }

    return @()
}

function cudaCommon {
    param (
        [string]$cudaMajorVer,
        [string]$cudaExactVer
    )

    if ($script:ARCH -eq "arm64") {
        Write-Error "Use cudaArm64Common for Windows ARM64 CUDA builds"
        exit(1)
    }

    mkdir -Force -path "${script:DIST_DIR}\" | Out-Null
    $cuda = findCudaRoot $cudaMajorVer $cudaExactVer
    if ($cuda) {
        # Build llama-server CUDA backend from upstream source
        Write-Output "Building llama-server CUDA v$cudaMajorVer backend $cuda"
        $preset = "llama_cuda_v$($cudaMajorVer)_windows"
        $cudaToolsetArgs = cudaCMakeArgs $cuda
        $configureArgs = @("-S", "llama\server", "--preset", $preset) + $cudaToolsetArgs + @("--install-prefix", "$script:DIST_DIR")
        & cmake @configureArgs
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        & cmake --build "build\llama-server-cuda_v$cudaMajorVer" --config Release --parallel $script:JOBS
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        & cmake --install "build\llama-server-cuda_v$cudaMajorVer" --component llama-server --strip
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    } else {
        if ($cudaExactVer) {
            Write-Output "CUDA v$cudaExactVer not detected, skipping"
        } else {
            Write-Output "CUDA v$cudaMajorVer not detected, skipping"
        }
    }
}

function cudaArm64Common {
    param (
        [string]$cudaMajorVer,
        [string]$cudaExactVer,
        [switch]$Optional
    )

    $cuda = findCudaRoot $cudaMajorVer $cudaExactVer
    if ($cuda) {
        $arm64DistDir = "${script:SRC_DIR}\dist\windows-arm64"
        mkdir -Force -path "${arm64DistDir}\lib\ollama\" | Out-Null

        $unavailableReason = cudaArm64UnavailableReason $cuda
        if ($Optional -and $unavailableReason) {
            Write-Output "CUDA v$cudaMajorVer Windows ARM64 toolchain not detected ($unavailableReason), skipping"
            return
        }

        Write-Output "Building llama-server CUDA v$cudaMajorVer backend for Windows ARM64 $cuda"
        $oldEnvironment = saveEnvironment
        $oldGenerator = $env:CMAKE_GENERATOR
        try {
            $env:CMAKE_GENERATOR = "Ninja"
            if ($Optional -and -not (ensureMsvcForNinja "arm64" -Optional)) {
                Write-Output "CUDA v$cudaMajorVer Windows ARM64 toolchain not detected, skipping"
                return
            }
            if (-not $Optional) {
                ensureMsvcForNinja "arm64"
            }
            $cudaArgs = cudaArm64CMakeArgs $cuda
            $architectureArgs = cudaArm64ArchitectureArgs
            $configureArgs = @(
                "-S", "llama\server",
                "--preset", "llama_cuda_v$($cudaMajorVer)_windows_arm64",
                "-G", "Ninja",
                "--install-prefix", "$arm64DistDir"
            ) + $cudaArgs + $architectureArgs
            & cmake @configureArgs
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            & cmake --build "build\llama-server-cuda_v$($cudaMajorVer)_arm64" --target ggml-cuda --config Release --parallel $script:JOBS
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            & cmake --install "build\llama-server-cuda_v$($cudaMajorVer)_arm64" --component llama-server --strip
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        } finally {
            restoreEnvironment $oldEnvironment
            $env:CMAKE_GENERATOR = $oldGenerator
        }
    } else {
        if ($cudaExactVer) {
            Write-Output "CUDA v$cudaExactVer not detected, skipping Windows ARM64 build"
        } else {
            Write-Output "CUDA v$cudaMajorVer not detected, skipping Windows ARM64 build"
        }
    }
}

function cuda12 {
    if ($script:ARCH -eq "arm64") {
        Write-Output "CUDA v12 is not supported on ARM64, skipping"
        return
    }
    cudaCommon("12")
}

function cuda13 {
    if ($script:ARCH -eq "arm64") {
        cudaArm64Common "13" "13.4"
        return
    }
    cudaCommon "13" "13.0"
}

function cuda13Arm64 {
    cudaArm64Common "13" "13.4"
}

function cuda13Arm64Cross {
    cuda13Arm64
}

function cuda13Arm64IfAvailable {
    cudaArm64Common "13" "13.4" -Optional
}

function rocm6 {
    # KNOWN ISSUE: ROCm v6 on Windows is currently broken with upstream llama.cpp b8591+.
    # The vendors/hip.h guard (#if HIP_VERSION >= 60200000) assumes __hip_fp8_e4m3 exists,
    # but Windows ROCm 6.2 only has the _fnuz variant (__hip_fp8_e4m3_fnuz).
    # This causes a compile error in ggml-cuda/vendors/hip.h:240.
    # Use rocm7 instead, or wait for an upstream fix.
    mkdir -Force -path "${script:DIST_DIR}\" | Out-Null
    if ($script:ARCH -ne "arm64") {
        if ($script:HIP_PATH_V6) {
            Write-Output "WARNING: ROCm v6 build is currently broken (FP8 type mismatch). Skipping."
            Write-Output "Use rocm7 instead."
        } else {
            Write-Output "ROCm v6 not detected, skipping"
        }
    }
}

function rocm7 {
    mkdir -Force -path "${script:DIST_DIR}\" | Out-Null
    if ($script:ARCH -ne "arm64") {
        if ($script:HIP_PATH_V7) {
            Write-Output "Building llama-server ROCm v7 backend $script:HIP_PATH_V7"
            $rocmVersion = Split-Path -Leaf $script:HIP_PATH_V7
            if ($rocmVersion -notmatch '^(\d+)\.(\d+)') {
                Write-Output "Unable to determine ROCm version from $script:HIP_PATH_V7"
                exit(1)
            }
            $rocmBackend = "rocm_v$($Matches[1])_$($Matches[2])"
            $rocmPreset = "${rocmBackend}_windows"
            if (-Not (get-command -ErrorAction silent ninja)) {
                $NINJA_DIR=(gci -path (Get-CimInstance MSFT_VSInstance -Namespace root/cimv2/vs)[0].InstallLocation -r -fi ninja.exe).Directory.FullName
                $env:PATH="$NINJA_DIR;$env:PATH"
            }
            $oldHIPCXX = $env:HIPCXX
            $oldHIP_PLATFORM = $env:HIP_PLATFORM
            $oldCMAKE_PREFIX_PATH = $env:CMAKE_PREFIX_PATH
            $oldCC = $env:CC
            $oldCXX = $env:CXX
            $env:HIPCXX="${script:HIP_PATH_V7}\bin\clang++.exe"
            $env:HIP_PLATFORM="amd"
            $env:CMAKE_PREFIX_PATH="${script:HIP_PATH_V7}"
            $env:CC="${script:HIP_PATH_V7}\bin\clang.exe"
            $env:CXX="${script:HIP_PATH_V7}\bin\clang++.exe"
            & cmake -S llama\server --preset $rocmPreset -G Ninja `
                --install-prefix $script:DIST_DIR
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            $env:HIPCXX=$oldHIPCXX
            $env:HIP_PLATFORM=$oldHIP_PLATFORM
            $env:CMAKE_PREFIX_PATH=$oldCMAKE_PREFIX_PATH
            $env:CC=$oldCC
            $env:CXX=$oldCXX
            & cmake --build "build\llama-server-$rocmBackend" --config Release --parallel $script:JOBS
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            & cmake --install "build\llama-server-$rocmBackend" --component llama-server --strip
            if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        } else {
            Write-Output "ROCm v7 not detected, skipping"
        }
    }
}

function vulkan {
    if ($env:VULKAN_SDK) {
        Write-Output "Building llama-server Vulkan backend"
        # Use short build path to avoid Windows MAX_PATH issues — the Vulkan
        # shader generator uses ExternalProject_Add which creates deep nesting
        & cmake -S llama\server --preset vulkan -B build\ls-vk --install-prefix $script:DIST_DIR
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        & cmake --build build\ls-vk --config Release --parallel $script:JOBS
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
        & cmake --install build\ls-vk --component llama-server --strip
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    } else {
        Write-Output "Vulkan not detected, skipping"
    }
}

function mlxCuda13 {
    mkdir -Force -path "${script:DIST_DIR}\" | Out-Null
    $cudaMajorVer="13"
    if ($script:ARCH -ne "arm64") {
        $cudaExactVer = if ($env:OLLAMA_MLX_CUDA_VERSION) { $env:OLLAMA_MLX_CUDA_VERSION } else { "$cudaMajorVer.0" }
        $cuda = findCudaRoot $cudaMajorVer $cudaExactVer
        if ($cuda) {

            # Check for cuDNN - required for MLX CUDA backend
            # Supports two layouts:
            # 1. CI/zip extract: CUDNN\include\cudnn.h, lib\x64\, bin\x64\
            # 2. Official installer: CUDNN\v*\include\{cuda-ver}\cudnn.h, lib\{cuda-ver}\x64\, bin\{cuda-ver}\
            if ($env:CUDNN_INCLUDE_PATH -and $env:CUDNN_LIBRARY_PATH) {
                Write-Output "Using cuDNN from environment: $env:CUDNN_INCLUDE_PATH"
            } elseif (Test-Path "C:\Program Files\NVIDIA\CUDNN\include\cudnn.h") {
                # CI/zip layout (flat)
                $cudnnRoot = "C:\Program Files\NVIDIA\CUDNN"
                $env:CUDNN_ROOT_DIR = $cudnnRoot
                $env:CUDNN_INCLUDE_PATH = "$cudnnRoot\include"
                $env:CUDNN_LIBRARY_PATH = "$cudnnRoot\lib\x64"
                Write-Output "Found cuDNN at $cudnnRoot (flat layout)"
            } else {
                # Official installer layout (versioned)
                $cudnnRoot = $null
                $resolved = Resolve-Path -Path "C:\Program Files\NVIDIA\CUDNN\v*" -ErrorAction SilentlyContinue | Sort-Object -Descending | Select-Object -First 1
                if ($resolved -and (Test-Path "$($resolved.Path)\include\$cudaMajorVer.0\cudnn.h")) {
                    $cudnnRoot = $resolved.Path
                    $env:CUDNN_ROOT_DIR = $cudnnRoot
                    $env:CUDNN_INCLUDE_PATH = "$cudnnRoot\include\$cudaMajorVer.0"
                    $env:CUDNN_LIBRARY_PATH = "$cudnnRoot\lib\$cudaMajorVer.0\x64"
                    Write-Output "Found cuDNN at $cudnnRoot (official installer, CUDA $cudaMajorVer.0)"
                } else {
                    Write-Output "cuDNN not found - set CUDNN_INCLUDE_PATH and CUDNN_LIBRARY_PATH environment variables"
                    Write-Output "Skipping MLX build"
                    return
                }
            }

            Write-Output "Building MLX CUDA v$cudaMajorVer backend libraries $cuda"
            $oldCudaPath = $env:CUDA_PATH
            $oldCudaToolkitRoot = $env:CUDAToolkit_ROOT
            $oldCudaCxx = $env:CUDACXX
            $env:CUDA_PATH=$cuda
            $env:CUDAToolkit_ROOT=$cuda
            try {
                $cudaFlags = @()
                if ($env:OLLAMA_CMAKE_CUDA_FLAGS) {
                    $cudaFlags += "-DCMAKE_CUDA_FLAGS=$env:OLLAMA_CMAKE_CUDA_FLAGS"
                }
                $cudaToolsetArgs = cudaCMakeArgs $cuda
                $mlxDistDir = "${script:SRC_DIR}\dist\windows-amd64-mlx"
                $configureArgs = @("-S", ".", "-B", "build\mlx_cuda_v$cudaMajorVer", "-DCMAKE_BUILD_TYPE=Release", "-DOLLAMA_MLX_BACKENDS=cuda_v$cudaMajorVer") + $cudaToolsetArgs + $cudaFlags + @("-DOLLAMA_PAYLOAD_INSTALL_PREFIX=$script:DIST_DIR", "-DOLLAMA_MLX_PAYLOAD_INSTALL_PREFIX=$mlxDistDir", "--install-prefix", "$script:DIST_DIR")
                & cmake @configureArgs
                if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
                $buildArgs = @("--build", "build\mlx_cuda_v$cudaMajorVer", "--target", "ollama-mlx-cuda_v$cudaMajorVer", "--config", "Release", "--parallel", "$script:JOBS")
                if ($env:CMAKE_GENERATOR -notlike "Ninja*") {
                    $buildArgs += @("--", "/nodeReuse:false")
                }
                & cmake @buildArgs
                if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
            } finally {
                $env:CUDA_PATH=$oldCudaPath
                $env:CUDAToolkit_ROOT=$oldCudaToolkitRoot
                $env:CUDACXX=$oldCudaCxx
            }
        } else {
            Write-Output "CUDA v$cudaExactVer not detected - set OLLAMA_MLX_CUDA_VERSION to use a different CUDA v$cudaMajorVer toolkit"
            Write-Output "Skipping MLX build"
        }
    }
}

function withWindowsArm64GoEnv {
    param (
        [scriptblock]$body
    )
    $oldGOOS = $env:GOOS
    $oldGOARCH = $env:GOARCH
    $oldCGO_ENABLED = $env:CGO_ENABLED
    $oldCC = $env:CC
    $oldCXX = $env:CXX
    $oldPath = $env:PATH
    $compilerDir = Split-Path -Parent $script:WINDOWS_ARM64_CC
    $compiler = Split-Path -Leaf $script:WINDOWS_ARM64_CC
    $compilerXX = Split-Path -Leaf $script:WINDOWS_ARM64_CXX
    try {
        $env:GOOS = "windows"
        $env:GOARCH = "arm64"
        $env:CGO_ENABLED = "1"
        $env:PATH = "$compilerDir;$oldPath"
        $env:CC = $compiler
        $env:CXX = $compilerXX
        & $body
    } finally {
        $env:GOOS = $oldGOOS
        $env:GOARCH = $oldGOARCH
        $env:CGO_ENABLED = $oldCGO_ENABLED
        $env:CC = $oldCC
        $env:CXX = $oldCXX
        $env:PATH = $oldPath
    }
}

function buildOllamaCLI {
    param (
        [string]$distDir
    )
    mkdir -Force -path "${distDir}\" | Out-Null
    & go build -trimpath -ldflags "-s -w -X=github.com/ollama/ollama/version.Version=$script:VERSION -X=github.com/ollama/ollama/server.mode=release" -o "${distDir}\xollama.exe" .
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
}

function ollama {
    Write-Output "Building ollama CLI"
    buildOllamaCLI $script:DIST_DIR
}

# xollama: the GPU metrics sidecar (tools/gpu-sidecar), beside xollama.exe and
# outside lib\ollama, so it is in both installers and no part of the payload id.
# x64 only. Locked restore: every package version comes from its
# packages.lock.json. Without the .NET SDK the installer is built without it.
function gpuSidecar {
    if (!(Get-Command dotnet -ErrorAction SilentlyContinue)) {
        Write-Output "WARNING: skipping the GPU metrics sidecar; the .NET 8 SDK (dotnet) is not installed"
        return
    }
    Write-Output "Building the GPU metrics sidecar"
    $out = "${script:SRC_DIR}\dist\gpu-sidecar"
    Remove-Item -ea 0 -recurse -force -path $out
    & dotnet publish "${script:SRC_DIR}\tools\gpu-sidecar\xollama-gpu-sidecar.csproj" -c Release -r win-x64 -p:RestoreLockedMode=true -o $out
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    mkdir -Force -path "${script:SRC_DIR}\dist\windows-amd64\" | Out-Null
    Copy-Item -Force "${out}\xollama-gpu-sidecar.exe" "${script:SRC_DIR}\dist\windows-amd64\"
}

function ollamaArm64 {
    if (-not $script:WINDOWS_ARM64_CROSS_COMPILE) {
        Write-Output "WARNING: skipping ollamaArm64; Windows ARM64 cross-compiling is disabled due to missing tools"
        return
    }

    Write-Output "Building ollama CLI for arm64"
    withWindowsArm64GoEnv {
        buildOllamaCLI "${script:SRC_DIR}\dist\windows-arm64"
    }
}

function prepareApp {
    if ($script:APP_PREPARED) {
        return
    }

    Write-Output "Building Ollama App $script:VERSION with package version $script:PKG_VERSION"

    if (!(Get-Command npm -ErrorAction SilentlyContinue)) {
        Write-Output "npm is not installed. Please install Node.js and npm first:"
        Write-Output "   Visit: https://nodejs.org/"
        exit 1
    }

    if (!(Get-Command tsc -ErrorAction SilentlyContinue)) {
        Write-Output "Installing TypeScript compiler..."
        npm install -g typescript
    }
    if (!(Get-Command tscriptify -ErrorAction SilentlyContinue)) {
        Write-Output "Installing tscriptify..."
        go install github.com/tkrajina/typescriptify-golang-structs/tscriptify@latest
    }
    if (!(Get-Command tscriptify -ErrorAction SilentlyContinue)) {
        $env:PATH="$env:PATH;$(go env GOPATH)\bin"
    }

    Push-Location app/ui/app
    npm install
    if ($LASTEXITCODE -ne 0) { 
        Write-Output "ERROR: npm install failed with exit code $LASTEXITCODE"
        exit $LASTEXITCODE
    }

    Write-Output "Building React application..."
    npm run build
    if ($LASTEXITCODE -ne 0) { 
        Write-Output "ERROR: npm run build failed with exit code $LASTEXITCODE"
        exit $LASTEXITCODE
    }

    # Check if dist directory exists and has content
    if (!(Test-Path "dist")) {
        Write-Output "ERROR: dist directory was not created by npm run build"
        exit 1
    }

    $distFiles = Get-ChildItem "dist" -Recurse
    if ($distFiles.Count -eq 0) {
        Write-Output "ERROR: dist directory is empty after npm run build"
        exit 1
    }

    Pop-Location

    Write-Output "Running go generate"
    & go generate ./...
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    $script:APP_PREPARED = $true
}

function buildApp {
    param (
        [string]$arch
    )
	& go build -trimpath -ldflags "-s -w -H windowsgui -X=github.com/ollama/ollama/app/version.Version=$script:VERSION" -o .\dist\windows-xollama-app-${arch}.exe ./app/cmd/app/
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
}

function app {
    prepareApp
    buildApp $script:ARCH
}

function appArm64 {
    if (-not $script:WINDOWS_ARM64_CROSS_COMPILE) {
        Write-Output "WARNING: skipping appArm64; Windows ARM64 cross-compiling is disabled due to missing tools"
        return
    }

    prepareApp
    Write-Output "Building Ollama App for arm64"
    withWindowsArm64GoEnv {
        buildApp "arm64"
    }
}

function deps {
    # MSVC CRT DLLs (vcruntime140.dll, msvcp140.dll, etc.) are now bundled
    # directly alongside the executables by CMake's RUNTIME_DEPENDENCIES
    # mechanism during install. No need to download vc_redist.exe.
    Write-Output "deps: no external dependencies to download (CRT DLLs bundled by CMake install)"
}

function sign {
    # Copy install.ps1 to dist for release packaging
    Write-Output "Copying install.ps1 to dist"
    Copy-Item -Path "${script:SRC_DIR}\scripts\install.ps1" -Destination "${script:SRC_DIR}\dist\install.ps1" -ErrorAction Stop

    if ("${env:KEY_CONTAINER}") {
        Write-Output "Signing Ollama executables, scripts and libraries"
        & "${script:SignTool}" sign /v /fd sha256 /t http://timestamp.digicert.com /f "${script:OLLAMA_CERT}" `
            /csp "Google Cloud KMS Provider" /kc ${env:KEY_CONTAINER} `
            $(get-childitem -path "${script:SRC_DIR}\dist\windows-*" -r -include @('*.exe', '*.dll'))
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}

        Write-Output "Signing install.ps1"
        & "${script:SignTool}" sign /v /fd sha256 /t http://timestamp.digicert.com /f "${script:OLLAMA_CERT}" `
            /csp "Google Cloud KMS Provider" /kc ${env:KEY_CONTAINER} `
            "${script:SRC_DIR}\dist\install.ps1"
        if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
    } else {
        Write-Output "Signing not enabled"
    }
}

# payloadId is the identity of the engine payload the installer SHIPS, and it is
# the whole delta mechanism: the full installer writes it to
# lib\ollama\PAYLOAD_ID, the release publishes it as payload-id.txt, and
# app/updater/fork.go compares the two to decide whether an update needs the
# ~1.5 GB installer or the ~36 MB one.
#
# It hashes relative path + content digest for every file, sorted, over the same
# set of files the [Files] section installs -- so the excluded backends
# (cuda_v12, mlx_*) do NOT move it, or every release would look like a payload
# change and the split would buy nothing. Paths are lowercased and normalised so
# the id does not depend on enumeration order or on which drive it was built on.
function payloadId {
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $lines = New-Object System.Collections.Generic.List[string]
    foreach ($arch in @("amd64", "arm64")) {
        $root = "${script:SRC_DIR}\dist\windows-${arch}\lib\ollama"
        if (-not (Test-Path -Path $root)) { continue }
        $files = Get-ChildItem -Path $root -Recurse -File | Where-Object {
            # Mirror the installer's Excludes. Keep these in step with the
            # [Files] entries in app/xollama.iss or the id describes a payload
            # nobody installs.
            $rel = $_.FullName.Substring($root.Length).TrimStart('\')
            ($rel -notlike "cuda_v12\*") -and ($rel -notlike "mlx_*\*") -and ($rel -ne "PAYLOAD_ID")
        }
        foreach ($f in ($files | Sort-Object FullName)) {
            $rel = $f.FullName.Substring($root.Length).TrimStart('\').Replace('\','/').ToLowerInvariant()
            $h = (Get-FileHash -Algorithm SHA256 -Path $f.FullName).Hash.ToLowerInvariant()
            $lines.Add("${arch}/${rel} ${h}")
        }
    }
    if ($lines.Count -eq 0) {
        Write-Output "ERROR: no engine payload found under dist\windows-*\lib\ollama; build it before the installer"
        exit 1
    }
    $joined = ($lines | Sort-Object) -join "`n"
    $id = ($sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($joined)) | ForEach-Object { $_.ToString("x2") }) -join ""
    $out = "${script:SRC_DIR}\dist\payload-id.txt"
    [System.IO.File]::WriteAllText($out, $id)
    # Write-Host, never Write-Output: everything a function writes to the output
    # stream is part of what it returns, so the caller got this line AND the id,
    # and the update installer was built against the two joined by a space. It
    # then refused every install as "a different inference engine"
    # (v0.35.1-xollama.1, 2026-10-05).
    Write-Host "Engine payload id $id over $($lines.Count) files -> $out"
    return $id
}

function runISCC($defines) {
    if ($null -eq ${script:INNO_SETUP_DIR}) {
        Write-Output "ERROR: missing Inno Setup installation directory - install from https://jrsoftware.org/isdl.php"
        exit 1
    }
    cd "${script:SRC_DIR}\app"
    $env:PKG_VERSION=$script:PKG_VERSION
    $env:PKG_PAYLOAD_ID=$script:PKG_PAYLOAD_ID
    # opencoti's RAM-bandwidth service (pin component "membw"), staged beside
    # the engine. Its digest is what the installer's elevated step checks the
    # copy in %ProgramFiles% against (app/xollama-pawnio.iss). A pin without
    # the component leaves it empty, and the installer offers the driver alone.
    $membw = "${script:SRC_DIR}\dist\windows-amd64\lib\ollama\engines\oc-membw-svc.exe"
    $env:PKG_MEMBW_SHA256 = if (Test-Path $membw) { (Get-FileHash $membw -Algorithm SHA256).Hash.ToLowerInvariant() } else { "" }
    Write-Host "membw service: $(if ($env:PKG_MEMBW_SHA256) { $env:PKG_MEMBW_SHA256 } else { 'not in this pin' })"
    $args = @("/DARCH=$script:TARGET_ARCH") + $defines
    if ("${env:KEY_CONTAINER}") {
        $args += "/SMySignTool=${script:SignTool} sign /fd sha256 /t http://timestamp.digicert.com /f ${script:OLLAMA_CERT} /csp `$qGoogle Cloud KMS Provider`$q /kc ${env:KEY_CONTAINER} `$f"
    }
    & "${script:INNO_SETUP_DIR}\ISCC.exe" @args .\xollama.iss
    if ($LASTEXITCODE -ne 0) { exit($LASTEXITCODE)}
}

# requirePayloadId stops a build whose payload id is not a bare sha256: both
# installers are compiled against it, and the update-only one compares it to
# the installed lib\ollama\PAYLOAD_ID byte for byte.
function requirePayloadId {
    if ("$($script:PKG_PAYLOAD_ID)" -cnotmatch '^[0-9a-f]{64}$') {
        Write-Output "ERROR: the payload id is not a bare sha256: [$($script:PKG_PAYLOAD_ID)]"
        exit 1
    }
}

function installer {
    Write-Output "Building xOllama Installer"
    $script:PKG_PAYLOAD_ID = payloadId
    requirePayloadId
    runISCC @()
}

# installerUpdate builds the executables-only installer. It must run AFTER
# installer, because it reuses the payload id computed there -- and because a
# release that published the update without the full installer it is an update
# TO would be an update to nothing.
function installerUpdate {
    if (-not $script:PKG_PAYLOAD_ID) {
        Write-Output "ERROR: run the installer step first; the update installer is built against its payload id"
        exit 1
    }
    requirePayloadId
    Write-Output "Building xOllama update-only Installer"
    runISCC @("/DCORE=1")
}

function newZipJob($sourceDir, $destZip) {
    $use7z = [bool](Get-Command 7z -ErrorAction SilentlyContinue)
    Start-Job -ScriptBlock {
        param($src, $dst, $use7z)
        if ($use7z) {
            & 7z a -tzip -mx=7 -mmt=on $dst "${src}\*"
            if ($LASTEXITCODE -ne 0) { throw "7z failed with exit code $LASTEXITCODE" }
        } else {
            Compress-Archive -CompressionLevel Optimal -Path "${src}\*" -DestinationPath $dst -Force
        }
    } -ArgumentList $sourceDir, $destZip, $use7z
}

function newDependencyAuditJob($payloadDir, $label, $reportPath, $dependencyDirs = @()) {
    $dumpbin = findDumpbin
    if (-not $dumpbin) {
        throw "Unable to locate dumpbin.exe for dependency audit"
    }

    $dependencyDirText = [string]::Join([IO.Path]::PathSeparator, @($dependencyDirs))
    Start-Job -ScriptBlock {
        param($root, $name, $report, $dumpbinPath, $dependencyRootText)

        $ErrorActionPreference = "Stop"

        $systemDlls = @(
            "advapi32.dll", "bcrypt.dll", "cfgmgr32.dll", "combase.dll",
            "comctl32.dll", "comdlg32.dll", "crypt32.dll", "d3d12.dll",
            "dbghelp.dll", "dxcore.dll", "dxgi.dll", "gdi32.dll",
            "gdi32full.dll", "imm32.dll", "iphlpapi.dll", "kernel32.dll",
            "mpr.dll", "msasn1.dll", "msvcrt.dll", "ncrypt.dll",
            "normaliz.dll", "ntdll.dll", "ole32.dll", "oleaut32.dll",
            "powrprof.dll", "propsys.dll", "rpcrt4.dll", "sechost.dll",
            "secur32.dll", "setupapi.dll", "shell32.dll", "shlwapi.dll",
            "ucrtbase.dll", "user32.dll", "userenv.dll", "version.dll",
            "winhttp.dll", "winmm.dll", "ws2_32.dll"
        )
        $driverDlls = @(
            "nvcuda.dll", "nvml.dll", "vulkan-1.dll"
        )

        $dependencyRoots = @()
        if ($dependencyRootText) {
            $dependencyRoots = $dependencyRootText -split [regex]::Escape([IO.Path]::PathSeparator)
        }

        $availableRoots = @($root) + $dependencyRoots | Where-Object { $_ -and (Test-Path -Path $_) } | Select-Object -Unique
        $binaries = Get-ChildItem -Path $root -Recurse -File -Include *.dll,*.exe | Sort-Object FullName
        $available = @{}
        foreach ($availableRoot in $availableRoots) {
            foreach ($binary in (Get-ChildItem -Path $availableRoot -Recurse -File -Include *.dll,*.exe)) {
                $available[$binary.Name.ToLowerInvariant()] = $true
            }
        }

        $reportLines = [System.Collections.Generic.List[string]]::new()
        $reportLines.Add("Dependency roots:")
        foreach ($availableRoot in $availableRoots) {
            $reportLines.Add("  $availableRoot")
        }
        $reportLines.Add("")
        $missing = [System.Collections.Generic.List[string]]::new()

        foreach ($binary in $binaries) {
            $reportLines.Add("[$($binary.FullName)]")
            $output = & $dumpbinPath /nologo /dependents $binary.FullName 2>&1
            if ($LASTEXITCODE -ne 0) {
                throw "dumpbin failed for $($binary.FullName) with exit code $LASTEXITCODE"
            }

            foreach ($line in $output) {
                if ($line -match '^\s+([A-Za-z0-9._-]+\.dll)\s*$') {
                    $dep = $matches[1]
                    $depLower = $dep.ToLowerInvariant()
                    $reportLines.Add("  $dep")
                    if ($available.ContainsKey($depLower)) {
                        continue
                    }
                    if ($systemDlls -contains $depLower) {
                        continue
                    }
                    if ($driverDlls -contains $depLower) {
                        continue
                    }
                    if ($depLower -like 'api-ms-win-*.dll' -or $depLower -like 'ext-ms-*.dll') {
                        continue
                    }
                    $missing.Add("$($binary.FullName) -> $dep")
                }
            }
        }

        $reportDir = Split-Path -Parent $report
        if ($reportDir) {
            New-Item -ItemType Directory -Force -Path $reportDir | Out-Null
        }
        Set-Content -Path $report -Value $reportLines

        if ($missing.Count -gt 0) {
            $summary = [System.String]::Join([Environment]::NewLine, $missing)
            throw "Dependency audit failed for $name`n$summary"
        }
    } -ArgumentList $payloadDir, $label, $reportPath, $dumpbin, $dependencyDirText
}

function verifyWindowsArm64Binaries {
    param (
        [string]$payloadDir = "${script:SRC_DIR}\dist\windows-arm64"
    )

    $dumpbin = findDumpbin
    if (-not $dumpbin) {
        Write-Error "Unable to locate dumpbin.exe for Windows ARM64 binary verification"
        exit(1)
    }
    if (-not (Test-Path -Path $payloadDir)) {
        Write-Error "Windows ARM64 payload directory not found: $payloadDir"
        exit(1)
    }

    $binaries = Get-ChildItem -Path $payloadDir -Recurse -File -Include *.dll,*.exe | Sort-Object FullName
    if (-not $binaries) {
        Write-Error "No Windows binaries found under $payloadDir"
        exit(1)
    }

    $bad = [System.Collections.Generic.List[string]]::new()
    $arm64xCount = 0
    foreach ($binary in $binaries) {
        $output = & $dumpbin /nologo /headers $binary.FullName 2>&1
        if ($LASTEXITCODE -ne 0) {
            $bad.Add("$($binary.FullName): dumpbin failed with exit code $LASTEXITCODE")
            continue
        }

        $machineLine = $output | Where-Object { $_ -match '^\s*[0-9A-Fa-f]+\s+machine\s+\(' } | Select-Object -First 1
        if (-not $machineLine) {
            $bad.Add("$($binary.FullName): unable to determine PE machine type")
            continue
        }
        if ($machineLine -match '\(ARM64X\)') {
            $arm64xCount++
            continue
        }
        if ($machineLine -notmatch '^\s*AA64\s+machine\s+\(ARM64\)') {
            $bad.Add("$($binary.FullName): $machineLine")
        }
    }

    if ($bad.Count -gt 0) {
        Write-Error "Windows ARM64 binary verification failed:`n$([string]::Join([Environment]::NewLine, $bad))"
        exit(1)
    }
    Write-Output "Verified $($binaries.Count) Windows ARM64/ARM64X binaries under $payloadDir ($arm64xCount ARM64X)"
}

function stageComponents($mainDir, $stagingDir, $pattern, $readmePrefix) {
    $components = Get-ChildItem -Path "${mainDir}\lib\ollama" -Directory -Filter $pattern -ErrorAction SilentlyContinue
    if ($components) {
        Remove-Item -ea 0 -r $stagingDir
        mkdir -Force -path "${stagingDir}\lib\ollama" | Out-Null
        Write-Output "Extract this ${readmePrefix} zip file to the same location where you extracted xollama-windows-amd64.zip" > "${stagingDir}\README_${readmePrefix}.txt"
        foreach ($dir in $components) {
            Write-Output "  Staging $($dir.Name)"
            Move-Item -path $dir.FullName -destination "${stagingDir}\lib\ollama\$($dir.Name)"
        }
        return $true
    }
    return $false
}

function restoreComponents($mainDir, $stagingDir) {
    if (Test-Path -Path "${stagingDir}\lib\ollama") {
        foreach ($dir in (Get-ChildItem -Path "${stagingDir}\lib\ollama" -Directory)) {
            Move-Item -path $dir.FullName -destination "${mainDir}\lib\ollama\$($dir.Name)"
        }
    }
    Remove-Item -ea 0 -r $stagingDir
}

function zip {
    $jobs = @()
    $distDir = "${script:SRC_DIR}\dist"
    $amd64Dir = "${distDir}\windows-amd64"

    # Remove any stale zip files before starting
    Remove-Item -ea 0 "${distDir}\xollama-windows-*.zip"

    try {
        if (Test-Path -Path $amd64Dir) {
            # Stage ROCm into its own directory for independent compression.
            if (stageComponents $amd64Dir "${distDir}\windows-amd64-rocm" "rocm_v*" "ROCm") {
                Write-Output "Generating ${distDir}\xollama-windows-amd64-rocm.zip"
                $jobs += newZipJob "${distDir}\windows-amd64-rocm" "${distDir}\xollama-windows-amd64-rocm.zip"
                $jobs += newDependencyAuditJob "${distDir}\windows-amd64-rocm" "windows-amd64-rocm" "${distDir}\dependency-audit-windows-amd64-rocm.txt" $amd64Dir
            }

            # Stage the legacy CUDA 12 payload into its own zip. It is the only
            # payload with code for compute 5.x/6.x/7.0 (Maxwell, Pascal,
            # Volta) -- cuda_v13 floors at 7.5 and so does opencoti-llamafile,
            # so a Tesla V100 is served from here or runs on the CPU. Splitting
            # it out is also what keeps the base zip and xOllamaSetup.exe clear
            # of GitHub's 2 GiB release-asset cap.
            if (stageComponents $amd64Dir "${distDir}\windows-amd64-cuda12" "cuda_v12" "CUDA12") {
                Write-Output "Generating ${distDir}\xollama-windows-amd64-cuda12.zip"
                $jobs += newZipJob "${distDir}\windows-amd64-cuda12" "${distDir}\xollama-windows-amd64-cuda12.zip"
                $jobs += newDependencyAuditJob "${distDir}\windows-amd64-cuda12" "windows-amd64-cuda12" "${distDir}\dependency-audit-windows-amd64-cuda12.txt" $amd64Dir
            }

            # Stage MLX into its own zip. Since upstream #17956, CMake installs
            # the MLX overlay into its own staging directory -- it shares the
            # CUDA libraries with the GGML cuda_v13 payload rather than carrying
            # its own -- so this checks for that directory instead of copying the
            # mlx_* components.
            if (Test-Path -Path "${distDir}\windows-amd64-mlx\lib\ollama") {
                Write-Output "Generating ${distDir}\xollama-windows-amd64-mlx.zip"
                $jobs += newZipJob "${distDir}\windows-amd64-mlx" "${distDir}\xollama-windows-amd64-mlx.zip"
                $jobs += newDependencyAuditJob "${distDir}\windows-amd64-mlx" "windows-amd64-mlx" "${distDir}\dependency-audit-windows-amd64-mlx.txt" $amd64Dir
            }

            # Compress the main amd64 zip (without rocm/mlx)
            Write-Output "Generating ${distDir}\xollama-windows-amd64.zip"
            $jobs += newZipJob $amd64Dir "${distDir}\xollama-windows-amd64.zip"
            $jobs += newDependencyAuditJob $amd64Dir "windows-amd64" "${distDir}\dependency-audit-windows-amd64.txt"
        }

        $arm64Dir = "${distDir}\windows-arm64"
        if (Test-Path -Path $arm64Dir) {
            if ((Test-Path -Path "${arm64Dir}\xollama.exe") -and (Test-Path -Path "${arm64Dir}\lib\ollama\llama-server.exe")) {
                verifyWindowsArm64Binaries $arm64Dir
                Write-Output "Generating ${distDir}\xollama-windows-arm64.zip"
                $jobs += newZipJob $arm64Dir "${distDir}\xollama-windows-arm64.zip"
                $jobs += newDependencyAuditJob $arm64Dir "windows-arm64" "${distDir}\dependency-audit-windows-arm64.txt"
            } else {
                Write-Output "Skipping ${distDir}\xollama-windows-arm64.zip; missing ARM64 xollama.exe or llama-server.exe"
            }
        }

        if ($jobs.Count -gt 0) {
            Write-Output "Waiting for $($jobs.Count) parallel zip jobs..."
            $jobs | Wait-Job | Out-Null
            $failed = $false
            foreach ($job in $jobs) {
                if ($job.State -eq 'Failed') {
                    Write-Error "Zip job failed: $($job.ChildJobs[0].JobStateInfo.Reason)"
                    $failed = $true
                }
                Receive-Job $job
                Remove-Job $job
            }
            if ($failed) { throw "One or more zip jobs failed" }
        }
    } finally {
        # Always restore staged components back into the main tree
        restoreComponents $amd64Dir "${distDir}\windows-amd64-rocm"
    }
}

function clean {
    Remove-Item -ea 0 -r "${script:SRC_DIR}\dist\"
    Remove-Item -ea 0 -r "${script:SRC_DIR}\build\"
}

checkEnv
try {
    if ($($args.count) -eq 0) {
        cpu
        cpuArm64
        cuda12
        cuda13
        if ($script:ARCH -ne "arm64") {
            cuda13Arm64IfAvailable
        }
        rocm7
        vulkan
        mlxCuda13
        ollama
        gpuSidecar
        ollamaArm64
        app
        appArm64
        deps
        sign
        installer
        zip
    } else {
        for ( $i = 0; $i -lt $args.count; $i++ ) {
            Write-Output "running build step $($args[$i])"
            & $($args[$i])
        } 
    }
} catch {
    Write-Error "Build Failed: $($_.Exception.Message)"
    Write-Error "$($_.ScriptStackTrace)"
} finally {
    set-location $script:SRC_DIR
    $env:PKG_VERSION=""
}
