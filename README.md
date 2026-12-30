# StrangeWare-Dashboard
**What is StrangeWare?** StrangeWare is a self-hosted server project created by me (renuno-frinardi) for my homelab stuff. StrangeWare refers to the project as a whole including the base server framework and all of the service inside it, which was made from scratch (hopefully) by me. This project was created to help me deepen my understanding about server related stuff, software engineering, and distributed systems

![Dashboard Looks](docs/dashboard-look.png)

**What is Dashboard?** Dashboard or specifically this repo, is a from scratch server dashboard made by using only pure HTML, CSS, and JS as the frontend and Go as the backend. All this program then containerized inside a docker image that will automatically published everytime a new update is commmitted to main branch

## Project Structure
The structure of the project are devided into documentation, source code, and the github workflows

```
├── docs                    # Docs needed for dashboard                
├── README.md
└── src
    ├── backend
    │   ├── Dockerfile      # Dockerfile image setup for backend
    │   ├── go.mod
    │   ├── go.sum
    │   ├── internal        # Backend go request handler
    │   │   ├── collector
    │   │   ├── config
    │   │   ├── handlers
    │   │   └── server
    │   └── main.go         # Main backend server entry point
    └── frontend
        ├── assets          # Assets needed for frontend stuff
        ├── css             # Styling sheets for frontend
        ├── Dockerfile      # Dockerfile image setup for frontend
        ├── index.html
        ├── js              # Javascript for frontend
        └── routing         # Pages routing
            ├── go.mod
            └── main.go     # Main frontend server entry point
```

## Publish Docker images

The **Docker** workflow publishes images on pushes to `main` and release tags..

- `ghcr.io/renuno-frinardi/strangeware-dashboard-backend`
- `ghcr.io/renuno-frinardi/strangeware-dashboard-frontend`

Builds from `main` publish `main` and `latest` tags. Both images also receive a
`sha-<full-commit-sha>` tag so a Compose deployment can pin the same revision.

## Author Notes

This project is being maintained and developed solely by renuno-frinardi.
