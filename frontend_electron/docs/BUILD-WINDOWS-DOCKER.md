# Windows EXE build with `electronuserland/builder:wine`

## Requirements

- Docker Desktop

## Build command

From the project root, run:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build-win-docker.ps1
```

The script will:

- start `electronuserland/builder:wine`
- use an isolated container `node_modules` volume to avoid Windows bind-mount file issues
- run `npm ci`
- execute `npm run build:win`
- write build outputs to `dist/`

## Output

After a successful build, the Windows installer `.exe` will be generated under `dist/`.

## Notes

- The app entry is `src/main.js`, so the packager is configured to include `src/**/*`.
- The builder config no longer packages `dist/**/*`; this avoids recursive packaging and missing-entry issues.
- `win.signAndEditExecutable` is disabled to avoid `rcedit` crashes inside `electronuserland/builder:wine`. This means EXE metadata/icon editing is skipped during the Docker build.
- If you need code signing later, add the relevant certificate environment variables to the Docker run command.
