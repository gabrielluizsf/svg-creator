# Builds the svgm command and installs it with the opencode skill, for this
# user only. Windows.
#   -Bin          where the command goes
#   OPENCODE_CONFIG_DIR   the opencode folder (default ~\.config\opencode)
param([string]$Bin)
$ErrorActionPreference = 'Stop'

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw 'Go was not found: install it from https://go.dev/dl/'
}
if (-not $Bin) { $Bin = Join-Path $env:LOCALAPPDATA 'Programs\svgm' }
$config = $env:OPENCODE_CONFIG_DIR
if (-not $config) { $config = Join-Path (Join-Path $HOME '.config') 'opencode' }
$skill = Join-Path (Join-Path $config 'skills') 'svg-modeler'
$examples = Join-Path $skill 'examples'
New-Item -ItemType Directory -Force -Path $Bin, $examples | Out-Null
$Bin = (Resolve-Path $Bin).Path

Push-Location $PSScriptRoot
try {
    $exe = Join-Path $Bin ('svgm' + (go env GOEXE))
    go build -trimpath -o $exe ./cmd/svgm
    if ($LASTEXITCODE -ne 0) { throw 'the build failed' }
    Copy-Item -Force skill/svg-modeler/SKILL.md $skill
    Copy-Item -Force examples/fox.json, examples/bird.json, examples/fox3d.py $examples
} finally {
    Pop-Location
}
Write-Host "installed: $exe"
Write-Host "installed: $skill"

$separator = [IO.Path]::PathSeparator
if (($env:Path -split $separator) -notcontains $Bin) {
    if ($env:OS -eq 'Windows_NT') {
        # Read without expanding, so that entries like %USERPROFILE% stay as they are.
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        $user = $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
        if (($user -split ';') -notcontains $Bin) {
            $new = if ($user) { $user.TrimEnd(';') + ';' + $Bin } else { $Bin }
            $key.SetValue('Path', $new, 'ExpandString')
            # Setting any variable tells the running programs that these changed.
            [Environment]::SetEnvironmentVariable('SVGM_REFRESH', '1', 'User')
            [Environment]::SetEnvironmentVariable('SVGM_REFRESH', $null, 'User')
        }
        $key.Close()
    }
    Write-Host "added to your PATH: $Bin (open a new terminal to use it)"
}
if (-not (Get-Command blender -ErrorAction SilentlyContinue)) {
    Write-Host "note: Blender was not found in the PATH; only 'svgm blender' needs it"
}
Write-Host 'Open opencode again and ask for an SVG.'
