$ErrorActionPreference = "Stop"

$projectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$distDir = Join-Path $projectRoot "dist"
$cacheRoot = Join-Path $projectRoot ".cache"
$electronCache = Join-Path $cacheRoot "electron"
$electronBuilderCache = Join-Path $cacheRoot "electron-builder"

New-Item -ItemType Directory -Force -Path $distDir | Out-Null
New-Item -ItemType Directory -Force -Path $electronCache | Out-Null
New-Item -ItemType Directory -Force -Path $electronBuilderCache | Out-Null

$projectMount = $projectRoot -replace '\\', '/'
$electronCacheMount = $electronCache -replace '\\', '/'
$electronBuilderCacheMount = $electronBuilderCache -replace '\\', '/'

docker run --rm `
  --volume "${projectMount}:/project" `
  --volume /project/node_modules `
  --volume "${electronCacheMount}:/root/.cache/electron" `
  --volume "${electronBuilderCacheMount}:/root/.cache/electron-builder" `
  --workdir /project `
  --env ELECTRON_CACHE=/root/.cache/electron `
  --env ELECTRON_BUILDER_CACHE=/root/.cache/electron-builder `
  electronuserland/builder:wine `
  /bin/bash -lc "npm ci && npm run build:win"
