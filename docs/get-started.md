# Getting Started with the gittuf Metadata Visualizer

The visualizer consists of a frontend and backend, which must both be built and
run in order to use the visualizer. You may do this via a Docker container, or
manually.

## Running with Docker

Ensure that you have [Docker] installed on your computer before proceeding.

- Run `docker compose up --build` from the repository root to start both services.
- Frontend available at http://localhost:3000.
- Backend available at http://localhost:8080.
- Stop both services using `docker compose down`.

## Manual Setup

Ensure that you have both [npm] and [Go] installed on your computer before
proceeding.

### Backend

First, build and start the backend:

Go (Gin) on port 8080:

```bash
cd go-backend
go mod download
PORT=8080 go run cmd/server/main.go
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

## Frontend usage

From the home page:

1. Enter a repository:
   - Remote: full Git URL (e.g., `https://github.com/gittuf/gittuf.git`)
   - Local: absolute path to a local Git repo
   > **Note:** When using Docker, local repositories must be mounted into the backend container. Use the repository's path inside the container instead of its host machine path.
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
