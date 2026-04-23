[中文版本](./README_CN.md)

# Frontend Demo Guide

`atelier.html` is a plain static frontend for the image pipeline demo. It does not require a Node build pipeline, bundler, or separate frontend project by default.

## Recommended local workflow

Use the embedded Go demo for the normal development path:

```bash
go run ./cmd/demo
```

Then open:

```text
http://localhost:8080/atelier.html
```

This is the recommended mode because the static frontend and `/api/process` stay on the same origin.

## Static frontend deployment

You can export the frontend as static files with:

```bash
./script/deploy_frontend.sh
```

Or choose a custom output directory:

```bash
./script/deploy_frontend.sh ./frontend/dist
```

The script copies everything from `frontend/static/` into the target directory. After that:

1. Serve the generated directory from your web root or CDN.
2. Route `/api/process` and `/api/healthz` to the Go backend service.

## Optional frontend-only debugging

A standalone frontend project is optional. If you only want to inspect layout or styles, you can serve the static directory directly:

```bash
python3 -m http.server 4173 -d frontend/static
```

Notes:

- This mode is only for optional UI debugging.
- Real processing still depends on `/api/process`.
- For full interaction testing, keep using `go run ./cmd/demo`.

## Files

- `frontend/static/atelier.html`: workbench page
- `frontend/static/atelier.css`: workbench styling
- `frontend/static/app.js`: UI logic, i18n, preview, export, onboarding
- `script/deploy_frontend.sh`: static frontend export script
