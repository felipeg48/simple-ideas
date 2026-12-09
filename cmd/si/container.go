package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/home"
)

// si dist --container (spec docs/superpowers/specs/2026-12-04-dist-container.md,
// phase 1): after si dist has built dist/, write dist-container/ (a plain
// Containerfile, the site, a Linux si per platform, a README) and build the
// image with the first engine that answers: Apple container, Docker,
// Podman, nerdctl. --files-only writes the folder alone; --run starts it.

const containerPort = 7070

// engine is a tool that builds and runs images.
type engine struct {
	name, cmd string
	alive     []string // the arguments that answer when it is running
}

var engines = []engine{
	{"Apple container", "container", []string{"system", "status"}},
	{"Docker", "docker", []string{"info", "--format", "{{.ServerVersion}}"}},
	{"Podman", "podman", []string{"info", "--format", "{{.Version.Version}}"}},
	{"nerdctl", "nerdctl", []string{"info"}},
}

// findEngine is the engine to use: --engine, else the first that answers.
func findEngine(want string) (engine, []string, error) {
	var looked []string
	for _, e := range engines {
		if want != "" && want != e.cmd {
			continue
		}
		looked = append(looked, e.cmd)
		p, err := exec.LookPath(e.cmd)
		if err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		out, err := exec.CommandContext(ctx, p, e.alive...).CombinedOutput()
		cancel()
		if err == nil && (e.cmd != "container" || strings.Contains(string(out), "running")) {
			e.cmd = p
			return e, looked, nil
		}
	}
	if want != "" && len(looked) == 0 {
		return engine{}, nil, fmt.Errorf("--engine %q: use container, docker, podman or nerdctl", want)
	}
	return engine{}, looked, fmt.Errorf("no container engine answered (looked for %s)", strings.Join(looked, ", "))
}

var imageNameRE = regexp.MustCompile(`[^a-z0-9._-]+`)

// imageName is the default name: si/<the folder or file name>.
func imageName(src string) string {
	n := strings.ToLower(strings.TrimSuffix(filepath.Base(absOr(src)), filepath.Ext(src)))
	n = strings.Trim(imageNameRE.ReplaceAllString(n, "-"), "-.")
	if n == "" {
		n = "site"
	}
	return "si/" + n
}

// platforms are the linux/<arch> the image is built for: --platform, else
// this computer's architecture (an image you run here).
func platforms(flag string) ([]string, error) {
	if flag == "" {
		return []string{runtime.GOARCH}, nil
	}
	var out []string
	for _, p := range strings.Split(flag, ",") {
		arch, ok := strings.CutPrefix(strings.TrimSpace(p), "linux/")
		if !ok || (arch != "amd64" && arch != "arm64") {
			return nil, fmt.Errorf("--platform %q: use linux/amd64, linux/arm64 or both", p)
		}
		out = append(out, arch)
	}
	return out, nil
}

// linuxSI puts a Linux si for arch at dest: --si-binary, else the release
// of this version (checked against SHA256SUMS.txt, cached in
// ~/.si/cache/dist/), else, in si's own source folder, a cross-compiled one.
func linuxSI(arch, dest, given string, stdout io.Writer) error {
	if given != "" {
		if err := copyFile(given, dest); err != nil {
			return err
		}
		return os.Chmod(dest, 0o755)
	}
	tag := "v" + version
	cache := filepath.Join(home.Path("cache", ""), "dist", tag, "si-linux-"+arch)
	if _, err := os.Stat(cache); err != nil {
		if err := downloadLinuxSI(tag, arch, cache, stdout); err != nil {
			if built := crossCompile(arch, cache, stdout); built != nil {
				return fmt.Errorf("%v; and building it here: %v (give one with --si-binary)", err, built)
			}
		}
	}
	if err := copyFile(cache, dest); err != nil {
		return err
	}
	return os.Chmod(dest, 0o755)
}

func downloadLinuxSI(tag, arch, dest string, stdout io.Writer) error {
	name := fmt.Sprintf("si_%s_linux_%s", tag, arch)
	base := releases + "/download/" + tag + "/"
	client := &http.Client{Timeout: 5 * time.Minute}
	fmt.Fprintf(stdout, "  %-40s (downloading %s)\n", "si "+tag+" linux/"+arch, name)
	data, err := download(client, base+name, nil)
	if err != nil {
		return fmt.Errorf("no release %s for linux/%s: %v", tag, arch, err)
	}
	sums, err := download(client, base+"SHA256SUMS.txt", nil)
	if err != nil {
		return fmt.Errorf("checksums: %v", err)
	}
	got := sha256.Sum256(data)
	if want := sha256From(string(sums), name); want == "" || hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("%s does not match SHA256SUMS.txt (refusing)", name)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o755)
}

// crossCompile builds the Linux si from si's source when this is where it
// is run (a development build has no release to download).
func crossCompile(arch, dest string, stdout io.Writer) error {
	goBin, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("go is not installed")
	}
	if b, err := os.ReadFile("go.mod"); err != nil || !strings.Contains(string(b), "module github.com/felipeg48/simple-ideas") {
		return fmt.Errorf("this is not si's source folder")
	}
	fmt.Fprintf(stdout, "  %-40s (building it from this source)\n", "si linux/"+arch)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	cmd := exec.Command(goBin, "build", "-ldflags", "-s -w", "-o", dest, "./cmd/si")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+arch)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// containerfile is the image's recipe: a plain Dockerfile.
func containerfile(name, serveAs string, port int, archs []string) string {
	from, dir := "site", "/site"
	if serveAs == "live" {
		from, dir = "src", "/src"
	}
	return fmt.Sprintf(`# Written by si dist --container (si %s). Any engine builds it:
#   docker build -t %s .        podman build -t %s .
#   container build -t %s .     nerdctl build -t %s .
FROM scratch
ARG TARGETARCH=%s
COPY --chmod=755 bin/si-linux-${TARGETARCH} /si
COPY --chown=65532:65532 %s/ %s/
USER 65532:65532
EXPOSE %d 7071
HEALTHCHECK --interval=30s --timeout=3s CMD ["/si", "health", "http://127.0.0.1:%d/_si/health"]
ENTRYPOINT ["/si", "serve", "%s", "--addr", "0.0.0.0:%d", "--ops-addr", "0.0.0.0:7071"]
LABEL org.opencontainers.image.title=%q \
      org.opencontainers.image.source="https://simple-ideas.org" \
      org.simple-ideas.version=%q
`, version, name, name, name, name, archs[0], from, dir, port, port, dir, port, imageTitle(name), version)
}

// labSpec is what a lab image is made from (the lab's front matter: the
// page, or a course's _course.md, or the first lab page in the folder).
type labSpec struct {
	base, setup, start, files string // files: a folder to copy into /lab
}

func labSettings(src string) labSpec {
	var metas []deck.Meta
	var dirs []string
	if st, err := os.Stat(src); err == nil && !st.IsDir() {
		if d, err := deck.Parse(src); err == nil {
			metas, dirs = append(metas, d.Meta), append(dirs, filepath.Dir(src))
		}
	} else {
		if g, err := deck.LoadGuide(src); err == nil {
			metas, dirs = append(metas, g.Meta), append(dirs, src)
		}
		if files, err := deck.List(src); err == nil {
			for _, f := range files {
				if d, err := deck.Parse(f); err == nil && (d.IsLab() || d.Meta.Sandbox != "" || d.Meta.SandboxSetup != "") {
					metas, dirs = append(metas, d.Meta), append(dirs, filepath.Dir(f))
				}
			}
		}
	}
	sp := labSpec{base: "ubuntu:24.04"}
	for i, m := range metas {
		if sp.base == "ubuntu:24.04" {
			if m.LabBase != "" {
				sp.base = m.LabBase
			} else if m.Sandbox != "" && !strings.Contains(m.Sandbox, "dind") { // a Docker-in-Docker sandbox is the host's kind of box, not a lab image's base
				sp.base = m.Sandbox
			}
		}
		if sp.setup == "" {
			sp.setup = m.SandboxSetup
		}
		if sp.start == "" {
			sp.start = m.SandboxStart
		}
		if sp.files == "" && m.SandboxFiles != "" {
			sp.files = filepath.Join(dirs[i], m.SandboxFiles)
		}
	}
	return sp
}

// labContainerfile is a lab's image: its base, the setup run once at build
// time, si, the pages (rendered live with the drawer) and /lab, as a
// normal user.
func labContainerfile(name string, sp labSpec, port int, archs []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `# Written by si dist --container --lab (si %s). Any engine builds it:
#   docker build -t %s .        container build -t %s .
FROM %s
ARG TARGETARCH=%s
ENV DEBIAN_FRONTEND=noninteractive
`, version, name, name, sp.base, archs[0])
	if sp.setup != "" {
		fmt.Fprintf(&b, "RUN %s\n", sp.setup)
	}
	fmt.Fprintf(&b, `RUN id learner >/dev/null 2>&1 || useradd -m -s /bin/bash learner 2>/dev/null || adduser -D learner
COPY --chmod=755 bin/si-linux-${TARGETARCH} /usr/local/bin/si
COPY src/ /src/
COPY lab/ /lab/
COPY lab/ /lab.orig/
RUN chown -R learner /lab /src
USER learner
WORKDIR /lab
ENV HOME=/home/learner SHELL=/bin/bash
EXPOSE %d 7071
HEALTHCHECK --interval=30s --timeout=3s CMD ["si", "health", "http://127.0.0.1:%d/_si/health"]
`, port, port)
	entry := []string{"si", "lab", "/src", "--addr", fmt.Sprintf("0.0.0.0:%d", port), "--lab-dir", "/lab", "--ops-addr", "0.0.0.0:7071"}
	if sp.start != "" {
		entry = append(entry, "--start", sp.start)
	}
	q := make([]string, len(entry))
	for i, e := range entry {
		q[i] = fmt.Sprintf("%q", e)
	}
	fmt.Fprintf(&b, "ENTRYPOINT [%s]\nLABEL org.opencontainers.image.title=%q org.simple-ideas.version=%q\n", strings.Join(q, ", "), imageTitle(name), version)
	return b.String()
}

// runHint is how to run the image with an engine.
func runHint(cmd, image string, port int) string {
	if cmd == "" {
		cmd = "docker"
	}
	return fmt.Sprintf("%s run --rm -p 8080:%d %s", filepath.Base(cmd), port, image)
}

// containerize writes dist-container/ beside dist/ and builds the image.
func containerize(src string, o *options, stdout, stderr io.Writer) int {
	out := o.output // dist/, built
	archs, err := platforms(o.platform)
	if err != nil {
		return usageErr(stderr, err.Error())
	}
	if o.siBinary != "" && len(archs) > 1 {
		return usageErr(stderr, "--si-binary is one Linux si: give one --platform with it")
	}
	port := containerPort
	for _, a := range o.argv {
		if a == "--port" || strings.HasPrefix(a, "--port=") {
			port = o.port
		}
	}
	name := imageName(src)
	if o.tag != "" {
		name = o.tag
	}
	tag := name
	if !strings.Contains(path0(name), ":") {
		tag = name + ":" + time.Now().Format("2006-01-02")
	}
	latest := strings.SplitN(tag, ":", 2)[0] + ":latest"
	if i := strings.LastIndex(tag, ":"); i > strings.LastIndex(tag, "/") {
		latest = tag[:i] + ":latest"
	}

	dir := filepath.Join(filepath.Dir(filepath.Clean(out)), "dist-container")
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintf(stderr, "si: --container: %v\n", err)
		return exitProblems
	}
	content, payload := filepath.Join(dir, "site"), out
	var sp labSpec
	if o.lab {
		sp = labSettings(src)
		o.serveAs = "live" // a lab renders its pages live, with the drawer
	}
	if o.serveAs == "live" {
		content, payload = filepath.Join(dir, "src"), src
		if st, err := os.Stat(src); err == nil && !st.IsDir() {
			payload = filepath.Dir(src)
		}
	}
	if err := copyTreeSkip(payload, content, []string{out, dir, filepath.Join(filepath.Dir(filepath.Clean(out)), "dist-zip")}); err != nil {
		fmt.Fprintf(stderr, "si: --container: %v\n", err)
		return exitProblems
	}
	if o.lab {
		labDir := filepath.Join(dir, "lab")
		if err := os.MkdirAll(labDir, 0o755); err != nil {
			fmt.Fprintf(stderr, "si: --lab: %v\n", err)
			return exitProblems
		}
		if sp.files != "" {
			if err := copyTreeSkip(sp.files, labDir, nil); err != nil {
				fmt.Fprintf(stderr, "si: --lab: sandbox-files: %v\n", err)
				return exitProblems
			}
		}
	}
	for _, a := range archs {
		if err := linuxSI(a, filepath.Join(dir, "bin", "si-linux-"+a), o.siBinary, stdout); err != nil {
			fmt.Fprintf(stderr, "si: --container: %v\n", err)
			return exitProblems
		}
	}
	files := map[string]string{
		"Containerfile":    containerfile(tag, o.serveAs, port, archs),
		".containerignore": "# everything here goes into the image\n",
		"README.md":        containerReadme(tag, port),
	}
	if o.lab {
		files["Containerfile"] = labContainerfile(tag, sp, port, archs)
	}
	for f, body := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(body), 0o644); err != nil {
			fmt.Fprintf(stderr, "si: --container: %v\n", err)
			return exitProblems
		}
	}
	fmt.Fprintf(stdout, "  %-40s Containerfile, %s/, bin/ (%s)\n", filepath.ToSlash(dir)+"/", filepath.Base(content), strings.Join(archs, ", "))
	if o.filesOnly {
		fmt.Fprintf(stdout, "\n  Build it with any engine:\n    docker build -t %s %s\n", tag, filepath.ToSlash(dir))
		return exitOK
	}

	eng, looked, err := findEngine(o.engine)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v; the files are ready: build them with\n    docker build -t %s %s\n", err, tag, filepath.ToSlash(dir))
		if o.engine != "" {
			return exitProblems
		}
		_ = looked
		return exitOK
	}
	args := buildArgs(eng, tag, latest, archs, dir)
	t0 := time.Now()
	cmd := exec.Command(eng.cmd, args...)
	cmd.Stdout, cmd.Stderr = stderr, stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(stderr, "si: %s %s: %v\n", filepath.Base(eng.cmd), strings.Join(args, " "), err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "  %-40s %s, linux/%s, %.0fs\n", "image "+tag, eng.name, strings.Join(archs, " + linux/"), time.Since(t0).Seconds())
	fmt.Fprintf(stdout, "  %-40s\n", "image "+latest)
	if o.runIt {
		return runContainer(eng, latest, name, port, o.lab, stdout, stderr)
	}
	if o.lab {
		fmt.Fprintf(stdout, "\n  Run it (this computer only; the key is in its log):\n    %s run --rm -p 127.0.0.1:8080:%d %s\n", filepath.Base(eng.cmd), port, latest)
		return exitOK
	}
	fmt.Fprintf(stdout, "\n  Run it:\n    %s   → http://localhost:8080\n", runHint(eng.cmd, latest, port))
	return exitOK
}

// path0 is a name without its registry host (a host may have a :port).
func path0(name string) string {
	if i := strings.Index(name, "/"); i >= 0 && strings.ContainsAny(name[:i], ".:") {
		return name[i+1:]
	}
	return name
}

func buildArgs(e engine, tag, latest string, archs []string, dir string) []string {
	plats := make([]string, len(archs))
	for i, a := range archs {
		plats[i] = "linux/" + a
	}
	switch filepath.Base(e.cmd) {
	case "container":
		args := []string{"build", "-t", tag, "-t", latest, "-f", filepath.Join(dir, "Containerfile")}
		for _, a := range archs {
			args = append(args, "--arch", a)
		}
		return append(args, dir)
	case "docker":
		if len(archs) > 1 {
			return []string{"buildx", "build", "--platform", strings.Join(plats, ","), "-t", tag, "-t", latest, "-f", filepath.Join(dir, "Containerfile"), "--load", dir}
		}
	}
	return []string{"build", "--platform", strings.Join(plats, ","), "-t", tag, "-t", latest, "-f", filepath.Join(dir, "Containerfile"), dir}
}

// runContainer starts the image detached on localhost:8080 and says where.
func runContainer(e engine, image, name string, port int, lab bool, stdout, stderr io.Writer) int {
	cname := "si-" + strings.ReplaceAll(strings.TrimPrefix(path0(strings.SplitN(name, ":", 2)[0]), "si/"), "/", "-")
	rm := []string{"rm", "-f", cname}
	if filepath.Base(e.cmd) == "container" {
		rm = []string{"delete", "--force", cname}
	}
	exec.Command(e.cmd, rm...).Run() // an older run of the same lab
	args := []string{"run", "-d", "--rm", "--name", cname, "-p", fmt.Sprintf("127.0.0.1:8080:%d", port), "-p", "127.0.0.1:7071:7071", image}
	if out, err := exec.Command(e.cmd, args...).CombinedOutput(); err != nil {
		fmt.Fprintf(stderr, "si: %s %s: %v\n%s", filepath.Base(e.cmd), strings.Join(args, " "), err, out)
		return exitProblems
	}
	for i := 0; i < 50; i++ { // up when it answers
		if r, err := http.Get("http://127.0.0.1:8080/_si/health"); err == nil {
			r.Body.Close()
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	open, token := "http://localhost:8080", ""
	for i := 0; i < 20 && token == ""; i++ { // the operator token, from the log
		out, _ := exec.Command(e.cmd, "logs", cname).CombinedOutput()
		if m := opsTokenRE.FindStringSubmatch(string(out)); m != nil {
			token = m[1]
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if lab { // the key is in the lab's log
		logs := []string{"logs", cname}
		for i := 0; i < 20; i++ {
			out, _ := exec.Command(e.cmd, logs...).CombinedOutput()
			if m := labKeyRE.FindStringSubmatch(string(out)); m != nil {
				open += "/go/" + m[1]
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
	}
	fmt.Fprintf(stdout, "\n  Running as %s: %s\n  Stop it: %s %s\n", cname, open, filepath.Base(e.cmd), strings.Join(rm, " "))
	if token != "" {
		fmt.Fprintf(stdout, "  Operator: si ops http://localhost:7071 status --token %s\n", token)
	}
	return exitOK
}

func containerReadme(image string, port int) string {
	return fmt.Sprintf(`# %s

Built by si dist --container (si %s): the built site and a Linux si that
serves it, on port %d. No operating system inside.

    docker run --rm -p 8080:%d %s      # http://localhost:8080
    podman run --rm -p 8080:%d %s
    container run --rm -p 8080:%d %s   # Apple container
    nerdctl run --rm -p 8080:%d %s

Build it again from this folder with any engine:

    docker build -t %s .

https://simple-ideas.org
`, image, version, port, port, image, port, image, port, image, port, image, image)
}

// copyTreeSkip copies src into dst, leaving out the folders in skip.
func copyTreeSkip(src, dst string, skip []string) error {
	var skipAbs []string
	for _, s := range skip {
		skipAbs = append(skipAbs, absOr(s))
	}
	return filepath.Walk(src, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		ap := absOr(p)
		for _, s := range skipAbs {
			if ap == s && p != src {
				if fi.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		r, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, r)
		if fi.IsDir() {
			if strings.HasPrefix(fi.Name(), ".") && p != src {
				return filepath.SkipDir
			}
			return os.MkdirAll(t, 0o755)
		}
		if fi.Name() == buildRecordName {
			return nil
		}
		return copyFile(p, t)
	})
}

// health is si health [url]: exit 0 when the address answers 2xx (the
// image's HEALTHCHECK: a scratch image has no curl).
func health(args []string, stdout, stderr io.Writer) int {
	url := fmt.Sprintf("http://127.0.0.1:%d/_si/health", containerPort)
	if len(args) > 0 {
		url = args[0]
	}
	c := &http.Client{Timeout: 3 * time.Second}
	r, err := c.Get(url)
	if err != nil {
		fmt.Fprintf(stderr, "si health: %v\n", err)
		return exitProblems
	}
	r.Body.Close()
	if r.StatusCode/100 != 2 {
		fmt.Fprintf(stderr, "si health: %s\n", r.Status)
		return exitProblems
	}
	fmt.Fprintln(stdout, "ok")
	return exitOK
}

var labKeyRE = regexp.MustCompile(`key +([0-9A-Z]{4}-[0-9A-Z]{4})`)

// imageTitle is a name's last part without its tag: si/handbook:1 → handbook.
func imageTitle(name string) string {
	n := path0(name)
	if i := strings.LastIndex(n, ":"); i >= 0 {
		n = n[:i]
	}
	return n[strings.LastIndex(n, "/")+1:]
}

var opsTokenRE = regexp.MustCompile(`token (sio_[0-9a-f]{32})`)
