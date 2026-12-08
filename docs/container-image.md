# General-purpose si container image

`ghcr.io/felipeg48/si:vX.Y.Z` runs si without a host installation. It is
separate from `si dist --container`, which packages one specific project.
The default command starts Studio on port 7070 in the container.

```sh
docker run --rm -p 8734:7070 -v "$PWD:/workspace" ghcr.io/felipeg48/si:vX.Y.Z
```

Command-click the **open** URL in the startup log. Studio can edit files in
the mounted workspace. On Linux, the image runs as UID 1000; give that user
write access to the workspace. Docker's `-p 8734:7070` publishes on every
host interface; use `-p 127.0.0.1:8734:7070` when you want only this machine
to reach it. Studio still requires the token and accepts loopback Host values.
The image defaults `SI_STUDIO_PUBLIC_PORT` to 8734. For a different host port,
add `-e SI_STUDIO_PUBLIC_PORT=PORT` so the printed URL is correct; a container
cannot discover Docker's host port mapping itself.

The image entry point is `si`, so arguments select another command:

```sh
docker run --rm -v "$PWD:/workspace" ghcr.io/felipeg48/si:vX.Y.Z check /workspace
docker run --rm -v "$PWD:/workspace" ghcr.io/felipeg48/si:vX.Y.Z build /workspace -o /workspace/html
docker run --rm -p 8734:7070 -v "$PWD:/workspace" ghcr.io/felipeg48/si:vX.Y.Z play /workspace --addr 0.0.0.0:7070
```

The image includes a shell, Git, SSH client and CA certificates. It does not
include Chromium or FFmpeg, so PDF and video exports need those tools from a
different environment. The default Studio listener is allowed to bind to the
container interface only when `SI_STUDIO_CONTAINER=1`; the gateway still
requires its launch token and rejects non-loopback browser Host values and
cross-origin writes. The default command disables opening a browser in the
container.

Build locally with `docker build -f packaging/container/Dockerfile -t si:dev .`.
Third-party notices and license files are in `/usr/share/licenses/si/`.
External names and trademarks belong to their owners; inclusion does not
imply endorsement or limit commercial use beyond applicable license terms.
