# Getting Started with the gittuf Metadata Visualizer

The visualizer consists of a frontend and backend, which must both be built and
run in order to use the visualizer. You may do this via a Docker container, or
manually.

## Running with Docker

Ensure that you have [Docker] installed on your computer before proceeding.

### Frontend

```bash
docker compose up --build
# App at http://localhost:3000
```

### Backend

```bash
docker build -t visualizer-go-backend -f go-backend/Dockerfile .
# The backend listens on port 8080 by default, and the frontend connects to
# http://localhost:8080 unless NEXT_PUBLIC_API_BASE_URL is set.
docker run --rm -p 8080:8080 visualizer-go-backend
# Optional: use a different port, e.g. 9000 (also point the frontend at it
# via NEXT_PUBLIC_API_BASE_URL):
docker run --rm -e PORT=9000 -p 9000:9000 visualizer-go-backend
```

## Manual Setup

Ensure that you have both [npm] and [Go] installed on your computer before
proceeding.

### Backend

First, start the backend:

Go (Gin) on port 8080 (default):

```bash
cd go-backend
go mod download
go run cmd/server/main.go    # set PORT to listen on a different port
```

### Frontend

Next, start the frontend:

```bash
cd frontend
npm install
npm run dev                # http://localhost:3000
```

Open http://localhost:3000 and follow the UI to fetch a repository, browse
commits, view/compare metadata, and analyze changes.

If the backend runs on a different host or port, copy `frontend/.env.example`
to `frontend/.env.local`, set `NEXT_PUBLIC_API_BASE_URL`, and restart
`npm run dev`.

## Frontend usage

From the home page:

1. Enter a repository:
   - Remote: full Git URL (e.g., `https://github.com/gittuf/gittuf.git`)
   - Local: absolute path to a local Git repo
2. Click “Fetch Repository” to load commits.
3. Explore tabs:
   - Commits — browse commit list
   - Visualization — interactive JSON tree
   - Compare — diff metadata between two commits
   - Analysis — summary charts of changes over time
4. Switch between `root.json` and `targets.json` when supported.

[Docker]: https://docs.docker.com/engine/install/
[npm]: https://docs.npmjs.com/downloading-and-installing-node-js-and-npm
[Go]: https://go.dev/doc/install
