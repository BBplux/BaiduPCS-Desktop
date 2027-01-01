$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$version = (Get-Content package.json -Raw | ConvertFrom-Json).version
$out = Join-Path $PWD "release/v$version"
if (Test-Path $out) { throw "Output already exists: $out" }
$source = (New-Item -ItemType Directory -Path "$out/portable").FullName
$prefix = "$out/BaiduPCS-Desktop-$version-win-x64"
$info = @{
  fixed = @{ file_version = ($version -split '-')[0]; product_version = ($version -split '-')[0] }
  info = @{ '0409' = @{ FileVersion = $version; ProductName = 'BaiduPCS-Desktop'; ProductVersion = $version; FileDescription = '网盘桌面' } }
}
$info | ConvertTo-Json -Depth 4 | Set-Content "$out/info.json" -Encoding utf8NoBOM
$resource = 'release_windows_amd64.syso'
if (Test-Path $resource) { throw "$resource already exists" }
try {
  wails3 generate syso -arch amd64 -icon build/appicon/logo.ico -manifest build/windows.manifest -info "$out/info.json" -out $resource
  go build -trimpath -tags production -ldflags '-s -w -H windowsgui' -o "$source/BaiduPCS-Desktop.exe" .
} finally {
  if (Test-Path $resource) { Remove-Item -LiteralPath $resource }
}
Copy-Item LICENSE,NOTICE,THIRD_PARTY_NOTICES.md,licenses $source -Recurse
Compress-Archive -Path "$source/*" -DestinationPath "$prefix-portable.zip"
makensis /V2 "/DSOURCE=$source" "/DOUTPUT=$prefix-setup.exe" "/DVERSION=$version" build/installer.nsi
Get-FileHash "$prefix-setup.exe","$prefix-portable.zip" | ForEach-Object {
  "$($_.Hash.ToLowerInvariant())  $(Split-Path $_.Path -Leaf)"
} | Set-Content "$out/SHA256SUMS.txt" -Encoding ascii
