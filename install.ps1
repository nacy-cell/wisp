# Install wisp on Windows and add it to the user PATH.
#
# Usage:
#   irm https://github.com/nacy-cell/wisp/releases/latest/download/install.ps1 | iex
#
# Environment:
#   WISP_VERSION       release tag to install (default: latest)
#   WISP_INSTALL_DIR   install directory (default: %LOCALAPPDATA%\wisp\bin)
#   WISP_BASE_URL      download base URL (for mirrors/testing)
#   WISP_NO_PATH=1     do not modify the user PATH
#   WISP_SKILL=1       also install the Claude Code skill
#   WISP_SKILL_DIR     skill directory (default: $HOME\.claude\skills)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

    function Get-ExpectedHash([string]$Name, [string]$ChecksumFile) {
        foreach ($line in Get-Content -Path $ChecksumFile) {
            if ($line -match '^([0-9a-fA-F]{64})\s+\*?(.+?)\s*$') {
                if ($matches[2] -eq $Name) { return $matches[1] }
            }
        }
        return $null
    }

    function Assert-Checksum([string]$Path, [string]$Name, [string]$ChecksumFile) {
        $expected = Get-ExpectedHash -Name $Name -ChecksumFile $ChecksumFile
        if (-not $expected) { throw "no checksum for $Name" }
        $actual = (Get-FileHash -Path $Path -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actual -ne $expected.ToLowerInvariant()) { throw "checksum mismatch for $Name" }
    }

    $repo = 'nacy-cell/wisp'

    $procArch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    switch ($procArch.ToUpperInvariant()) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { throw "unsupported architecture: $procArch" }
    }

    $tag = $env:WISP_VERSION
    if (-not $tag -or $tag -eq 'latest') {
        $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/latest" -Headers @{ 'User-Agent' = 'wisp-installer' }
        $tag = $release.tag_name
    }
    if (-not $tag -or $tag -notmatch '^v') {
        throw 'could not determine the release tag'
    }

    $baseUrl = $env:WISP_BASE_URL
    if (-not $baseUrl) { $baseUrl = "https://github.com/$repo/releases/download/$tag" }
    $baseUrl = $baseUrl.TrimEnd('/')
    $asset = "wisp-windows-$arch.zip"

    $installDir = $env:WISP_INSTALL_DIR
    if (-not $installDir) {
        $localAppData = if ($env:LOCALAPPDATA) { $env:LOCALAPPDATA } else { Join-Path $HOME 'AppData\Local' }
        $installDir = Join-Path $localAppData 'wisp\bin'
    }
    $installDir = [IO.Path]::GetFullPath($installDir)

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("wisp-install-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        $archive = Join-Path $tmp $asset
        $checksums = Join-Path $tmp 'checksums.txt'
        Write-Host "downloading wisp $tag (windows/$arch)..."
        Invoke-WebRequest -Uri "$baseUrl/$asset" -OutFile $archive -UseBasicParsing
        Invoke-WebRequest -Uri "$baseUrl/checksums.txt" -OutFile $checksums -UseBasicParsing

        Assert-Checksum -Path $archive -Name $asset -ChecksumFile $checksums

        Expand-Archive -Path $archive -DestinationPath $tmp -Force
        $exe = Join-Path $tmp 'wisp.exe'
        if (-not (Test-Path -Path $exe)) { throw 'archive does not contain wisp.exe' }

        New-Item -ItemType Directory -Force -Path $installDir | Out-Null
        $destination = Join-Path $installDir 'wisp.exe'
        Copy-Item -Path $exe -Destination $destination -Force
        Write-Host "wisp $tag installed to $destination"

        $skipPath = $env:WISP_NO_PATH -in @('1', 'true', 'yes')
        if ($skipPath) {
            Write-Host 'skipped PATH update (WISP_NO_PATH=1)'
            Write-Host "add $installDir to PATH manually to run wisp by name"
        } else {
            $pathScope = if ($env:WISP_PATH_SCOPE) { $env:WISP_PATH_SCOPE } else { 'User' }
            $userPath = [Environment]::GetEnvironmentVariable('Path', $pathScope)
            $entries = @()
            if ($userPath) { $entries = @($userPath -split ';' | Where-Object { $_ }) }
            $normalized = $installDir.TrimEnd('\')
            $present = @($entries | Where-Object { $_.TrimEnd('\') -ieq $normalized }).Count -gt 0
            if (-not $present) {
                $newPath = (@($installDir) + $entries) -join ';'
                [Environment]::SetEnvironmentVariable('Path', $newPath, $pathScope)
                Write-Host "added $installDir to the $pathScope PATH"
            } else {
                Write-Host "$installDir is already on the $pathScope PATH"
            }

            $sessionEntries = @()
            if ($env:Path) { $sessionEntries = @($env:Path -split ';' | Where-Object { $_ }) }
            $sessionPresent = @($sessionEntries | Where-Object { $_.TrimEnd('\') -ieq $normalized }).Count -gt 0
            if (-not $sessionPresent) { $env:Path = "$installDir;$env:Path" }
            Write-Host 'open a new terminal to use wisp from other shells'
        }

        $skillRequested = $env:WISP_SKILL -in @('1', 'true', 'yes')
        if ($skillRequested) {
            $skillAsset = 'wisp-skill.zip'
            $skillArchive = Join-Path $tmp $skillAsset
            Write-Host 'downloading Claude Code skill...'
            Invoke-WebRequest -Uri "$baseUrl/$skillAsset" -OutFile $skillArchive -UseBasicParsing
            Assert-Checksum -Path $skillArchive -Name $skillAsset -ChecksumFile $checksums

            $skillDir = $env:WISP_SKILL_DIR
            if (-not $skillDir) {
                $homeDir = if ($HOME) { $HOME } else { $env:USERPROFILE }
                $skillDir = Join-Path $homeDir '.claude\skills'
            }
            $skillDir = [IO.Path]::GetFullPath($skillDir)
            New-Item -ItemType Directory -Force -Path $skillDir | Out-Null
            Expand-Archive -Path $skillArchive -DestinationPath $skillDir -Force
            Write-Host "Claude Code skill installed to $(Join-Path $skillDir 'wisp')"
            Write-Host 'restart Claude Code (or open a new session) to use /wisp'
        }
    } finally {
        Remove-Item -Path $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}