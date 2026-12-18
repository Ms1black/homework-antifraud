$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
if(Test-Path .env){Write-Output '.env exists'; return}
Get-Content .env.example | Where-Object {$_ -like '*=replace_me' -or $_ -like 'GEO_MODE=*'} | ForEach-Object {$_.Replace('replace_me',[guid]::NewGuid().ToString('N'))} | Set-Content .env -Encoding ascii