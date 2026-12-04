# `si dist --container` (design, 2026-12-04)

Status: phase 1 DONE (v5.2.0); labs (phase 2) approved, next. Built as designed, with two changes: the default platform is this computer's (two need `--platform`), and Apple `container` 1.x publishes ports with `-p` like the others.

The goal: hand anyone a deck, a tutorial, a book, a course or a site as one
image they run with the tool they already have:

```bash
si dist my-tutorial/ --container
docker run -p 8080:7070 si/my-tutorial         # open http://localhost:8080
podman run -p 8080:7070 si/my-tutorial
container run --rm si/my-tutorial               # Apple's container on macOS 26
kubectl apply -f dist-container/k8s/            # or --deploy
```

## What goes in the image

`si dist` already writes `dist/`: every page built, self-contained, decks
voiced for auto-play. The image is that folder plus a Linux si to serve it:

```dockerfile
# dist-container/Containerfile (written by si dist; a plain Dockerfile)
FROM scratch
ARG TARGETARCH
COPY bin/si-linux-${TARGETARCH} /si
COPY site/ /site/
USER 65532:65532
EXPOSE 7070
HEALTHCHECK CMD ["/si", "health", "http://127.0.0.1:7070/"]
ENTRYPOINT ["/si", "serve", "/site", "--addr", "0.0.0.0:7070"]
LABEL org.opencontainers.image.title="my-tutorial" \
      org.opencontainers.image.source="https://simple-ideas.org" \
      org.simple-ideas.version="4.15.0"
```

- **No OS.** si is a static Go binary (no cgo), so the image is `FROM
  scratch`: the binary (about 42 MB) and the pages. Nothing else to patch.
- **The Linux si** comes from the release that matches the running si
  (`si_v<version>_linux_<arch>`, checked against `SHA256SUMS.txt`, cached in
  `~/.si/cache/dist/`), the same download `si selfupdate` does. A
  development build (no release) cross-compiles itself when Go is installed,
  else asks for `--si-binary <file>`.
- **Both architectures** (`linux/amd64`, `linux/arm64`) by default, so the
  same image runs on an Intel server and an Apple Silicon Mac.
- **Runs as a non-root user**, read-only, port 7070 inside.

### What serves it: `--serve`

| `--serve` | Entry point | For |
|---|---|---|
| `site` (default) | `si serve /site` on the built `dist/` | readers: decks, articles, guides, books, courses, sites; nothing renders at request time |
| `live` | `si serve /src` on the Markdown, rendered per request | a site that should show its own source tree; no `si build` step |
| `audience` | `si play /src --audience` | a talk with polls, Q&A and word clouds served from the container; the presenter's key is printed in the container's log |

`si play`'s presenter-only parts (the terminal drawer, the Studio, the
teleprompter remote) stay loopback-only inside the container, so they can
never be reached through a published port. Sandbox labs need Docker and do
not run inside the image; `si dist --container` warns about lab pages and
builds them as plain pages.

## The command

```text
si dist <dir|file.md> --container [options]
```

| Option | Default | What it does |
|---|---|---|
| `--container` | | write `dist-container/` and build the image |
| `--tag NAME[:TAG]` | `si/<name>:<version>` and `:latest` | the image name; `<name>` is the folder (or file) name, `<version>` the content's `version:` front matter or the date |
| `--engine docker\|podman\|container\|nerdctl` | detected | which tool builds and runs it |
| `--files-only` | | write `dist-container/` only: Containerfile, the site, the binaries; build nothing |
| `--platform linux/amd64,linux/arm64` | both | the architectures |
| `--serve site\|live\|audience` | `site` | what the entry point serves |
| `--port 7070` | 7070 | the port inside the image |
| `--run` | | after the build, run it detached and print the address |
| `--push REGISTRY/REPO[:TAG]` | | push the image (`ghcr.io/me/my-tutorial`); a dry run unless `--yes` |
| `--k8s` | | also write `dist-container/k8s/` (Deployment, Service, optional Ingress) |
| `--host docs.example.com` | | with `--k8s`, an Ingress for that host |
| `--replicas 2` | 1 | with `--k8s` |
| `--deploy` | | `kubectl apply` the manifests to the current context; a dry run unless `--yes` |
| `--compose` | | also write `compose.yaml` |
| `--si-binary FILE` | | use this Linux si instead of the release download |

si.conf may hold defaults so a project builds the same way every time:

```yaml
dist.container.tag: ghcr.io/acme/handbook
dist.container.engine: podman
dist.container.serve: site
dist.container.port: 7070
dist.k8s.host: handbook.example.com
```

## Finding the engine

`--engine` wins. Without it si looks, in this order, and takes the first
that answers (not merely installed):

1. **Apple `container`** (macOS 26 on Apple Silicon): `container system
   status` reports running. It builds with `container build`, runs with
   `container run`; each container gets its own address on the Mac, which si
   prints (`http://192.168.64.5:7070`); `-p` publishing is used when the
   installed version supports it.
2. **Docker** (Docker Desktop, OrbStack, Colima, Rancher Desktop, Linux
   Docker): `docker info` answers. Multi-arch through `docker buildx`; when
   buildx is missing, the host's architecture only, with a note.
3. **Podman**: `podman info` answers (on a Mac the Podman machine must be
   running). Multi-arch through `podman build --platform … --manifest`.
4. **nerdctl** (containerd, Lima): `nerdctl info` answers.

None answering: si writes `dist-container/` (as `--files-only`), says which
tools it looked for, and prints the one command to build it later.
`si doctor` lists the engines it found, the same way.

The Kubernetes side is found separately: `kubectl` on the PATH and a current
context (`kubectl config current-context`).

## What it writes

```text
dist/                         the built site (si dist, as today)
dist-container/
  Containerfile               a plain Dockerfile: docker, podman, buildah, container
  .containerignore
  site/                       a copy of dist/ (or the sources with --serve live)
  bin/si-linux-amd64          the Linux si for each platform
  bin/si-linux-arm64
  compose.yaml                with --compose
  k8s/                        with --k8s
    deployment.yaml           image, port 7070, probes on /, non-root, read-only
    service.yaml              ClusterIP, port 80 → 7070
    ingress.yaml              with --host
  README.md                   how to run it with each engine, and what is inside
```

And it prints what it did and how to run it:

```text
si dist my-tutorial/ --container
  dist/                                    38 pages, 6 voiced decks
  dist-container/                          Containerfile, site/, bin/ (amd64, arm64)
  image si/my-tutorial:2026-12-04          docker (OrbStack), linux/amd64 + linux/arm64, 58 MB
  image si/my-tutorial:latest

  Run it:
    docker run -p 8080:7070 si/my-tutorial      → http://localhost:8080
  Share it:
    si dist my-tutorial/ --container --push ghcr.io/you/my-tutorial --yes
```

## Kubernetes

- `--k8s` writes the manifests; `--deploy` applies them with `kubectl` to the
  current context, after printing the context name and the image. Like `si
  publish`, it is a dry run (`kubectl apply --dry-run=client`, the YAML
  printed) unless `--yes`.
- The cluster must be able to pull the image. With `--push` it uses the
  pushed name. Without it, si loads the image into a local cluster when it
  recognises one from the context name: kind (`kind load docker-image`),
  minikube (`minikube image load`), k3d (`k3d image import`), and Docker
  Desktop, OrbStack and Rancher Desktop, which share the engine's images.
  Any other cluster without `--push` is an error that says so.
- Podman runs the same manifests without a cluster:
  `podman kube play dist-container/k8s/deployment.yaml`, printed as a third
  way to run it.

## What si check says

- `--serve site` on a project with lab pages: build it with `--lab` for
  working terminals; without it the lab pages are plain pages.
- A deck with `--serve site` that uses polls or Q&A: the audience features
  need `--serve audience`.
- `--push` to a name without a registry host (`si/my-tutorial`): Docker Hub's
  `si` namespace is not yours; give your own (`ghcr.io/you/…`).

## Changes elsewhere in si

- `si health <url>`: a tiny HTTP check for the image's HEALTHCHECK (scratch
  images have no curl). Exit 0 on a 2xx.
- `si serve` answers `GET /_si/health` (200, no page), for probes that should
  not render a page.
- `si serve` reads `SI_ADDR`, `SI_BASE_PATH` (served under `/docs/` behind
  an Ingress) from the environment.

## Labs in the image (phase 2)

A lab course (RULES §37: lab pages, the terminal drawer, Run buttons,
`<!-- check: -->`, `/lab`, `sandbox-setup:`) ships as one image in which the
container is the lab's box: si, the learner's shell and the lab's tools live
in the same Ubuntu image. Nothing runs on the host.

```bash
si dist rabbitmq-course/ --container --lab
docker run --rm -p 127.0.0.1:8080:7070 si/rabbitmq-course
#  → si prints: open http://localhost:8080/go/7Q2M-4KXD   (the key)
```

### The image

```dockerfile
FROM ubuntu:24.04                        # lab-base:, default ubuntu:24.04
RUN apt-get update && apt-get install -y rabbitmq-server   # sandbox-setup:, at build time
COPY bin/si-linux-${TARGETARCH} /usr/local/bin/si
COPY site/ /site/
COPY lab/ /lab/
RUN useradd -m learner && chown -R learner /lab
USER learner
WORKDIR /lab
EXPOSE 7070
ENTRYPOINT ["si", "lab", "/site", "--addr", "0.0.0.0:7070"]
```

- `si lab` is the single-learner twin of `si class start`: it serves the
  course, and every terminal tab, Run button and check runs in this
  container (a local shell as `learner`, never a host).
- `sandbox-setup:` (already the lab's preparation) runs at build time, so
  the learner starts with everything installed; `sandbox-start:` (new) runs
  when the container starts (`rabbitmq-server -detached`).
- The lab's files are in `/lab`, owned by the learner; a `/lab` volume keeps
  work across runs (`-v rabbitmq-work:/lab`).

### What the learner sees

Three layouts, `lab-layout:` in the front matter or si.conf, `split` by
default; the learner can switch:

- **`split`**: the document on the left, the terminal on the right; the
  editor is a tab beside the terminal. The page for most labs.
- **`ide`**: files and editor on the left, the document in the middle, the
  terminal under them. For labs that are mostly editing code.
- **`drawer`**: the document full width, the terminal in the drawer that
  slides up (si play's drawer, as labs have today). For reading-heavy labs.

Each step's Run button types the command into the terminal; each check shows
✓ or ✗ beside its step and in a progress strip at the top; the editor saves
to `/lab` (⌘S), with the file tree, unsaved dots, and a Reset that restores a
file from the image.

### Docker inside the lab

Most labs do not need it: install the tool in the image (`apt-get install
rabbitmq-server`), which is smaller, faster and needs no privileges.
`lab-docker: on` is for labs that teach Docker itself; the image then runs
`dockerd` inside, and the learner's container needs extra rights:

| Engine | Command si prints |
|---|---|
| Docker with sysbox | `docker run --runtime=sysbox-runc -p 127.0.0.1:8080:7070 …` (safer, the sandbox labs' runtime) |
| Docker | `docker run --privileged -p 127.0.0.1:8080:7070 …` (with a warning) |
| Podman | `podman run --privileged …` (rootless Podman-in-Podman) |
| Apple container | `container run …` (each container is its own small VM) |

### Security defaults

- The lab page asks for a key, printed in the container's log
  (`/go/<key>`, a seat cookie, as `si class` does).
- The suggested command publishes to the local machine only
  (`-p 127.0.0.1:8080:7070`).
- `--lab-open` makes the suggested command publish on every address and
  says plainly that anyone who has the key gets a shell.
- The learner is a normal user; no sudo unless `lab-sudo: on`.

### Options

| Option or key | What it does |
|---|---|
| `--lab` | the lab image (Ubuntu, `si lab`) instead of the scratch site image |
| `lab-base: ubuntu:24.04` | the base image (`debian:12`, `python:3.12`, …) |
| `sandbox-setup:` | commands run at build time (already in §37) |
| `sandbox-start:` | commands run when the container starts |
| `lab-docker: on` | Docker inside the lab |
| `lab-layout: split\|ide\|drawer` | the learner's page |
| `lab-editor: off` | no editor (terminal only) |
| `lab-sudo: on` | the learner may use sudo |
| `--lab-open` | the suggested command publishes on every address |

## Phases

1. `--container`, `--files-only`, `--tag`, `--engine`, the engine detection,
   the Linux binary download, `--serve site|live`, `--run`; `si health`.
   RULES (the distribution section), the manual, the docs site's Download or
   a new "Share it" page.
2. **Labs in the image:** `--lab`, `si lab`, the three layouts, the editor,
   `sandbox-start:`, `lab-docker:`, the key and the local-only default.
3. `--push`, multi-arch for each engine, `--compose`, `--serve audience`.
4. `--k8s`, `--host`, `--replicas`, `--deploy`, local cluster loading,
   `podman kube play`.
5. Later: a class on Kubernetes, a pod per learner (`si class` at scale).
