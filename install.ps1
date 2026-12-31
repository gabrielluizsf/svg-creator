# Downloads svgm, builds it, and installs it with the opencode skill, for this
# user only. Windows, in PowerShell:
#   irm https://raw.githubusercontent.com/gabrielluizsf/svg-creator/main/install.ps1 | iex
#
#   $env:SVGM_REF              branch, tag or commit to install (default main)
#   $env:SVGM_BIN              where the command goes
#   $env:OPENCODE_CONFIG_DIR   the opencode folder (default ~\.config\opencode)

# In a block of its own, so that nothing set here stays in the user's session.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the bar makes downloads very slow
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        throw 'Go was not found: install it from https://go.dev/dl/'
    }
    $ref = if ($env:SVGM_REF) { $env:SVGM_REF } else { 'main' }
    $bin = if ($env:SVGM_BIN) { $env:SVGM_BIN } else { Join-Path $env:LOCALAPPDATA 'Programs\svgm' }
    $config = if ($env:OPENCODE_CONFIG_DIR) { $env:OPENCODE_CONFIG_DIR } else { Join-Path (Join-Path $HOME '.config') 'opencode' }
    $skill = Join-Path (Join-Path $config 'skills') 'svg-modeler'
    $examples = Join-Path $skill 'examples'
    $work = Join-Path ([IO.Path]::GetTempPath()) ('svgm-' + [guid]::NewGuid())
    New-Item -ItemType Directory -Path $work | Out-Null

    try {
        Write-Host "downloading svg-creator ($ref)"
        $zip = Join-Path $work 'source.zip'
        Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/gabrielluizsf/svg-creator/archive/$ref.zip" -OutFile $zip
        Expand-Archive -Path $zip -DestinationPath (Join-Path $work 'source')
        $source = (Get-ChildItem -Directory (Join-Path $work 'source') | Select-Object -First 1).FullName

        New-Item -ItemType Directory -Force -Path $bin, $examples | Out-Null
        $bin = (Resolve-Path $bin).Path
        $exe = Join-Path $bin ('svgm' + (go env GOEXE))
        Push-Location $source
        try {
            go build -trimpath -o $exe ./cmd/svgm
            if ($LASTEXITCODE -ne 0) { throw 'the build failed' }
        } finally {
            Pop-Location
        }
        Copy-Item -Force (Join-Path $source 'skill/svg-modeler/SKILL.md') $skill
        Copy-Item -Force (Join-Path $source 'examples/*') $examples
    } finally {
        Remove-Item -Recurse -Force $work
    }
    Write-Host "installed: $exe"
    Write-Host "installed: $skill"

    if (($env:Path -split [IO.Path]::PathSeparator) -notcontains $bin) {
        if ($env:OS -eq 'Windows_NT') {
            # Read without expanding, so that entries like %USERPROFILE% stay as they are.
            $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
            $user = $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
            if (($user -split ';') -notcontains $bin) {
                $new = if ($user) { $user.TrimEnd(';') + ';' + $bin } else { $bin }
                $key.SetValue('Path', $new, 'ExpandString')
                # Setting any variable tells the running programs that these changed.
                [Environment]::SetEnvironmentVariable('SVGM_REFRESH', '1', 'User')
                [Environment]::SetEnvironmentVariable('SVGM_REFRESH', $null, 'User')
            }
            $key.Close()
            Write-Host "added to your PATH: $bin (open a new terminal to use it)"
        } else {
            Write-Host "warning: $bin is not in your PATH"
        }
    }
    if (-not (Get-Command blender -ErrorAction SilentlyContinue)) {
        Write-Host "note: Blender was not found in the PATH; only 'svgm blender' needs it"
    }
    Write-Host 'Open opencode again and ask for an SVG.'
}
