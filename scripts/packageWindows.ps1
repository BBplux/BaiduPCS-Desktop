$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$version = (Get-Content package.json -Raw | ConvertFrom-Json).version
$baseVersion = ($version -split '-')[0]
$fileVersion = "$baseVersion.0"
$installScope = if ($env:WAILS_INSTALL_SCOPE) { $env:WAILS_INSTALL_SCOPE } else { 'machine' }
$out = Join-Path $PWD "release\v$version"
if (Test-Path $out) { throw "Output already exists: $out" }
$source = (New-Item -ItemType Directory -Path (Join-Path $out 'portable')).FullName
$prefix = Join-Path $out "BaiduPCS-Desktop-$version-win-x64"
$info = @{
  fixed = @{ file_version = $baseVersion; product_version = $baseVersion }
  info = @{ '0409' = @{ FileVersion = $version; ProductName = 'BaiduPCS-Desktop'; ProductVersion = $version; FileDescription = '网盘桌面' } }
}
$info | ConvertTo-Json -Depth 4 | Set-Content (Join-Path $out 'info.json') -Encoding utf8NoBOM
$resource = 'release_windows_amd64.syso'
$webviewBootstrapper = Join-Path $PWD 'build\MicrosoftEdgeWebview2Setup.exe'
if (Test-Path $resource) { throw "$resource already exists" }
try {
  wails3 generate syso -arch amd64 -icon build/appicon/logo.ico -manifest build/windows.manifest -info "$out/info.json" -out $resource
  go build -trimpath -tags production -ldflags '-s -w -H windowsgui' -o "$source\BaiduPCS-Desktop.exe" .
  Copy-Item LICENSE,NOTICE,THIRD_PARTY_NOTICES.md,licenses $source -Recurse
  Compress-Archive -Path "$source\*" -DestinationPath "$prefix-portable.zip"
  wails3 generate webview2bootstrapper -dir build
  makensis /V2 -INPUTCHARSET UTF8 "/DSOURCE=$source" "/DOUTPUT=$prefix-setup.exe" "/DVERSION=$version" "/DFILE_VERSION=$fileVersion" "/DINSTALL_SCOPE=$installScope" build/installer.nsi
} finally {
  if (Test-Path $resource) { Remove-Item -LiteralPath $resource }
  if (Test-Path $webviewBootstrapper) { Remove-Item -LiteralPath $webviewBootstrapper }
}
Get-FileHash "$prefix-setup.exe","$prefix-portable.zip" | ForEach-Object {
  "$($_.Hash.ToLowerInvariant())  $(Split-Path $_.Path -Leaf)"
} | Set-Content (Join-Path $out 'SHA256SUMS.txt') -Encoding ascii
