---
type: design
title: si dist --container
status: si design · 2026-12-04 · waiting for the founder's go
description: Hand anyone a deck, a tutorial, a book, a course or a site as one image they run with the tool they already have. The image is the finished dist/ folder plus a Linux si that serves it.
tags: builds on si dist, docker · podman · Apple container, Kubernetes, 5 phases
---

## From one command to a running site

One command builds the image; any engine runs it.

```console
$ si dist my-tutorial/ --container
# then any of:
$ docker run -p 8080:7070 si/my-tutorial
$ container run --rm si/my-tutorial
> open http://localhost:8080
```

```flow
dir: LR
S[my-tutorial/] -->|build| D[dist/] -->|pack| C[dist-container/] -->|engine| I[image]
```

## What is inside the image

si is one static program, so the image needs no operating system.

```layers
site/ · 15 MB · the built dist/: pages, pictures, voice files · ok
/si · 42 MB · the Linux si of the same version · accent
scratch · 0 MB · no operating system, nothing to patch · dim
```

```dockerfile
FROM scratch
COPY bin/si-linux-${TARGETARCH} /si
COPY site/ /site/
USER 65532:65532
EXPOSE 7070
ENTRYPOINT ["/si", "serve", "/site", "--addr", "0.0.0.0:7070"]
```

| --serve | Entry point | For |
|---|---|---|
| `site` | `si serve /site` | readers: decks, articles, books, sites |
| `live` | `si serve /src` | a site that serves its own sources |
| `audience` | `si play /src --audience` | a talk with polls and Q&A |

## Finding the engine

`--engine` wins. Without it si takes the first tool that answers.

```steps
Apple container · `container system status` · macOS 26 on Apple Silicon; each container gets its own address on the Mac.
Docker · `docker info` · Docker Desktop, OrbStack, Colima, Rancher Desktop, Linux.
Podman · `podman info` · on a Mac the Podman machine must be running.
- None answers · · si writes dist-container/ and prints the one command to build it later.
```

## A lab, step by step

The lab's flow, written as lines and drawn beside them.

```markdown
Start → Declare a queue
Declare a queue → Publish
Publish → Consumed?
Consumed? → Done: yes
Consumed? → Publish: no
```

```flowchart
Start → Declare a queue
Declare a queue → Publish
Publish → Consumed?
Consumed? → Done: yes
Consumed? → Publish: no
```

## What it writes

```tree
dist/  # the built site
* dist-container/
  Containerfile  # docker, podman, buildah, container
  site/
  bin/si-linux-amd64
  bin/si-linux-arm64
  + k8s/  # with --k8s
  README.md
```

> [!WARNING]
> `--push si/my-tutorial` would go to Docker Hub's `si` namespace, which is not yours: give your own registry.

> [!IMPORTANT]
> To confirm while building: whether every Apple `container` version supports `-p` publishing.

## Phases

1. **Build and run.** `--container`, the engine detection, `--run`.
2. **Labs in the image.** `si lab`, the three layouts, the editor.
3. **Share.** `--push`, both architectures, `--compose`.
