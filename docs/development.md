# gittuf Visualizer Development

This document contains details on the visualizer's structure and backend API,
intended for aiding development. 

## Repository layout

- `frontend/` — Next.js 16, Tailwind CSS, shadcn, Radix UI; ReactFlow/Chart.js
  for visualizations
- `go-backend/` — Gin, go-git/v5, structured logging, CORS configuration

- The UI (Next.js) talks to an API backend which:
  - Clones a repository (remote) or reads a local repository
  - Lists commits
  - Fetches and decodes gittuf metadata blobs (e.g., metadata/root.json,
    metadata/targets.json)
  - `go-backend/` Go (Gin) — default port 8080 (configurable via `PORT`)
    (The frontend connects to `http://localhost:8080` by default, configurable
    via `NEXT_PUBLIC_API_BASE_URL`.)

## Backend API

Both backends expose the same core endpoints. The Go backend also includes a
`/health` endpoint.

- Remote repository (by URL)
  - `POST /commits`
    - body: `{ "url": "https://github.com/user/repo.git" }`
    - returns: array of commits `[{ hash, message, author, date }]`
  - `POST /metadata`
    - body: `{ "url": "...", "commit": "<sha>" }`
    - returns: decoded `root.json` and `targets.json` metadata for the
      specified commit
  - `POST /metadata-single`
    - body: `{ "url": "...", "commit": "<sha>", "file": "root.json|targets.json" }`
    - returns: decoded metadata JSON from `metadata/<file>` at the specified
      commit
  - `POST /policy-query`
    - body: `{ "url": "...", "commit": "<sha>", "branch": "main", "changedPath": "src/app.ts" }`
    - returns: matched rule, required approvals, and authorized users for the
      queried branch/path

- Local repository (by folder path)
  - `POST /commits-local`
    - body: `{ "path": "/absolute/path/to/local/repo" }`
    - returns: array of commits from `refs/gittuf/policy`
  - `POST /metadata-local`
    - body: `{ "path": "...", "commit": "<sha>" }`
    - returns: decoded `root.json` and `targets.json` metadata for the
      specified commit
  - `POST /metadata-local-single`
    - body: `{ "path": "...", "commit": "<sha>", "file": "root.json|targets.json" }`
    - returns: decoded metadata JSON from `metadata/<file>` at the specified
      commit
  - `POST /policy-query-local`
    - body: `{ "path": "...", "commit": "<sha>", "branch": "main", "changedPath": "src/app.ts" }`
    - returns: matched rule, required approvals, and authorized users for the
      queried branch/path

- Health (Go backend only)
  - `GET /health` → `{ "status": "Looks good!" }`

Notes:
- The backend fetches commits from the `refs/gittuf/policy` ref for
  both remote and local repositories.
- Metadata blobs are expected under `metadata/root.json` or
  `metadata/targets.json` in the tree of the given commit.

## Configuration and CORS

- API URL
  - The frontend calls the backend at `http://localhost:8080` by default.
    Override with `NEXT_PUBLIC_API_BASE_URL` (set in `frontend/.env.local` or
    the shell environment before `npm run dev` / `npm run build`; see
    `frontend/.env.example`).
- CORS
  - Go backend: default allowed origins include `http://localhost:3000` and
    `http://localhost:5173`. Update in `cmd/server/main.go` if needed.

## Development scripts

Frontend:
```bash
npm run dev      # start Next.js dev server
npm run build    # build for production
npm start        # start production server
npm run lint     # lint
```

Backend:
- Go: `go run cmd/server/main.go` (see `go-backend/README.md`), ensure Go ≥1.25
  and Git are installed.

## Troubleshooting

- “Failed to fetch commits/metadata”
  - Verify the backend is running and reachable at the configured URL.
  - Confirm the repository contains gittuf metadata under `metadata/root.json`
    or `metadata/targets.json` at the selected commit(s).
  - For local repositories, ensure the path is absolute and points to a valid
    `.git` repo.
