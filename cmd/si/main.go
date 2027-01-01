// Command si turns markdown into animated, fluid HTML slide decks.
//
//	si play <dir|file.md> [--addr 127.0.0.1:7070] [--open] [--css path]...
//	si [build] <dir|file.md> --output <dir> [--css path]...
//	si check <dir|file.md>
//	si new <name>
//	si rules
//	si --export css-rules|rules|conf|example [--output path]
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/felipeg48/simple-ideas/internal/bookexport"
	"github.com/felipeg48/simple-ideas/internal/brand"
	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/tools"
	"github.com/felipeg48/simple-ideas/internal/videdit"
	"github.com/felipeg48/simple-ideas/internal/webdemo"
	"html"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"text/tabwriter"
	"time"

	docs "github.com/felipeg48/simple-ideas/docs"
	"github.com/felipeg48/simple-ideas/examples"
	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/docsite"
	"github.com/felipeg48/simple-ideas/internal/pinned"
	"github.com/felipeg48/simple-ideas/internal/qr"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/serve"
	"github.com/felipeg48/simple-ideas/internal/skill"
	"github.com/felipeg48/simple-ideas/internal/studio"
	"github.com/felipeg48/simple-ideas/internal/tui"
	"github.com/felipeg48/simple-ideas/internal/ui"
)

const version = "7.2.0"

// Exit codes.
const (
	exitOK       = 0
	exitProblems = 1 // deck problems or a runtime error
	exitUsage    = 2
)

const usage = `si: markdown in, animated fluid HTML slide decks out

Usage:
  si play <file.md> --terminal [--notes [--speaker NAME]] [--dump N --size WxH]
        present in the terminal (no browser); --notes is the teleprompter (--speaker: one
        speaker's script, speakers:), in a second
        terminal; --dump prints one slide and exits
  si play <dir|file.md> [--addr 127.0.0.1:7070] [--open] [--no-reload] [--css <dir|file.css>]... [--remote[=tp,draw,clicker]]
        serve the decks, rendered from markdown on every request, live reload on change
        --no-reload keeps open pages stable when files beside a deck change during a demo
        --autoplay opens each deck ready to present itself (the Auto-play bar, key v): its
        Notes: read aloud with the deck's voice, an advance at each [CLICK]
        --pdf keeps pdfs/<name>.pdf beside each deck: missing or older than the deck (or its
        includes), it is built in the background with a progress line; the index links every PDF
        --bundle <dir> serves a built preview folder (the native app's si_native_preview
        bundle, or si build output) as the deck's page until the first change, so Play does
        not draw the deck again; media it lacks come from beside the deck, media it inlined
        are linked; a native bundle's settings (no user si.conf) hold after a change too
        --ready prints one line when pages are served, for a client that starts si play
        before its window opens: si-ready {"url":"http://127.0.0.1:7070/talk.html"}, the only
        line on stdout (the others go to stderr); GET /_si/ready answers {"ready":true,...}
        (false while setup: steps run)
  si play --skilljar <course> [--addr 127.0.0.1:7070] [--no-open]
        preview a course (_course.md) as Skilljar's learner view shows it: course page,
        curriculum, lessons, videos, SCORM quizzes; built as si publish --to skilljar builds it,
        in a temp folder (nothing in the course is written, nothing is sent)
  si serve <dir|file.md> [--addr 127.0.0.1:7070] [--open] [--css <dir|file.css>]...
        serve everything for readers, live: decks, articles, guides (with their
        navigation) and labs; like play, without the terminal drawer
        play and serve run a deck's own setup:, start:, stop: and cleanup: (front matter, in the
        order written): setup: and start: before the talk (a "getting ready" page meanwhile),
        start: programs kept running while serving, stop:, the programs, cleanup: on quit (Ctrl-C)
  si play|serve|build github:owner/repo@REF/path[.md|/] ["https://…/talk.md · sha256 HEX"] [--trust]
        a deck (or a folder of them) from a repo at a tag or commit (fetched once into
        ~/.si/cache/repos, its layout kept) or from a pinned URL; code from elsewhere is shown
        and asked about once per pin (~/.si/trusted); --trust says yes for this run (CI)
  si --web [dir] [--addr 127.0.0.1:7070] [--no-open]   the Studio: edit, preview and check decks in the browser (loopback only)
  si --terminal [dir]   the Studio in the terminal: files, live preview, problems, Rehearse, Present, Lab; edits in $EDITOR
  si [build] <dir|file.md> [--output html/] [--css <dir|file.css>]... [--no-inline-media] [--pdf]
        write one self-contained HTML file per deck plus index.html; a project whose si.conf has a
        structure: block (folders, each with the kinds that go there: deck, deck:pdf, html/:zip, ...)
        builds each kind into its folder, links rewritten, bundles zipped last (RULES.md, Project structure)
        si build and si dist are incremental: a second run keeps what did not change (an unchanged
        guide is not built again; a page's PDF, video, pictures and voice are kept) and shows a
        progress bar on a terminal; --force builds everything again
        --pdf also renders each deck to pdfs/<name>.pdf and adds a PDF badge to the index tiles
        (a book: book.pdf, paginated, contents with page numbers)
        --audio makes a chapter-indexed M4B audiobook from a book's written content (needs ffmpeg)
        --chapters <A,B|A..B> selects book chapters for one PDF or audiobook
        --split-chapters writes one PDF or M4B per chapter
        --md --docx --rtf --epub  a book, guide or article for a publisher: md/<book>.md and one
        .md per chapter (images in md/images/), book.docx (Word), book.rtf, book.epub
        --handout[=slides|lines|points|notes] also prints handouts/<name>.pdf for the audience: slides
        only by default (no speaker text); lines adds space to write, points / notes the speaker's text
        --mp4 [--dwell 3] also films each deck to <name>.mp4 (1080p): every slide and build step, held
        for its share of (N min) or --dwell seconds, the transitions and canvas morphs as they move;
        aspect: 9:16 films 1080x1920 for Shorts and Reels (captions: words, music: hackbeat · 12%);
        a deck with [TERM …] / [BROWSER …] cues is filmed on si play's page, its setup: and start:
        run first and stop: / cleanup: after, as si play runs them
        --dissolve films stills dissolving into each other instead of the motion (faster)
        --size 720p films at 1280x720 (two thirds of any aspect): less memory, for small CI runners
        --no-live does not run a filmed deck's setup:, start:, stop: and cleanup:
        --narration <dir|latest> a recording from the teleprompter's Record button paces each view
        as you spoke it, with your voice
        --voice <engine[:name]> narrates the video from the Notes: instead (kokoro:af_heart,
        kokoro:am_michael, system; needs ffmpeg)
        --autoplay[=inline] voices every part of the Notes: for auto-play (v) into
        <name>.voice/<slide>-<part>.m4a beside the page (=inline: inside it); needs ffmpeg
  si dist <dir|file.md> [-o dist/] [--voice engine:name] [--autoplay=inline] [--zip]
        the build to hand out: si build into dist/, every deck voiced for auto-play (v); needs ffmpeg
        for the voice
        --voice <engine:name> the voice for every deck (kokoro:af_heart, clone:<name>, system); without
        it, each deck's voice: or si.conf's
        --zip also writes dist-zip/<name>.zip beside dist/
        --container also writes dist-container/ (a plain Containerfile, the site, a Linux si) and
        builds an image with the first engine that answers (Apple container, docker, podman,
        nerdctl): docker run -p 8080:7070 si/<name>
        --engine <name> the container engine to use
        --tag <NAME[:TAG]> the image's name
        --platform <list> linux/amd64,linux/arm64 (default: this computer's)
        --serve <site|live> what the image serves
        --files-only writes the folder, no image
        --run starts the image on localhost:8080
        --si-binary <FILE> the Linux si to put in the image
        --lab (with --container) a lab image: Ubuntu (lab-base:, or the lab's sandbox:), sandbox-setup:
        run at build time, sandbox-files: in /lab, and si lab as its entry point; run it with
        docker run --rm -p 127.0.0.1:8080:7070 si/<name> and open the key link from its log
  si lab <dir|file.md> [--addr 127.0.0.1:7070] [--key K] [--lab-dir D] [--start "cmd"]
        one learner's lab: the pages with the terminal drawer, Run buttons and checks running on this
        machine in --lab-dir; opened with a key (printed; $SI_LAB_KEY or --key to fix it): anyone with
        the key gets a shell. The entry point of a --lab image. The page is a workspace: lab-layout:
        split|focus|drawer|ide, lab-tabs:, tab= on a fence, <!-- hint: -->, <!-- open: -->, <!-- shell: -->,
        check · as "…"; progress kept in /lab/.si-progress.json, ↺ resets the lab from /lab.orig; an
        activity bar hides or shows the contents, the lesson and the terminal and sets the text size; the
        terminal's edge resizes. On a terminal: o open · r reset (twice) · q quit
  si ops [url] status|push <files>|pull <file>|content <dir>|undo|logs|lab put|reset|key|progress|login
        the operator's client for a running si serve or si lab (the operator API on port 7071):
        fix files in place, undo, read the log, give a learner a file, reset the lab or make a new key
        --ops-addr <addr> another operator API address
        --token <T> the operator token (else $SI_OPERATOR_TOKEN or si ops login)
  si health [url]
        exit 0 when the address answers (default http://127.0.0.1:7070/_si/health; the image's HEALTHCHECK)
  si record [folder] [--title TEXT] [--notes] [--ai 'command'|--ai openai:MODEL] [--device N|NAME] [--lang CODE] [--no-live]
        record the microphone in the terminal (default recordings/): ● REC, the level, a live transcript,
        marks and notes, the folder's files (si meeting record is the same command)
        --notes write a type: transcript page after you quit
        --ai <command> fill that page's summary, decisions and actions
        --devices list the microphones
        --no-live no live transcript
  si meeting list [folder]   Studio recordings (default ./meetings): parts, size, transcripts
  si meeting import <file.txt|srt|vtt> [-o folder]
  si meeting transcribe <audio|video|recording folder> [-o folder] [--engine auto|mlx-whisper|whisper-cpp] [--model MODEL]
  si meeting speaker <folder> <segment-id> <name|unknown>
  si meeting draft <folder> [--ai 'command'|--ai openai:MODEL]; si meeting review|approve <folder>
        transcribe locally, draft source-linked notes, then review and approve follow-up documents
  si [build] <map.md> [--svg] [--png [--scale 2]] [--pdf] [--mp4]
        mind map pages: every map as <name>-<id>.svg / .png (2D, theme and watermark
        baked in), pdfs/<name>.pdf with one page per map (map › links work), and
        <name>.mp4: the first map's Play as video, in 3D when the page is view: 3d
        (--mp4 needs ffmpeg); a view: 3d page: --png is <name>.png (and <name>-<id>.png per
        map when it has several) and --pdf a one-page
        pdfs/<name>.pdf of the 3D view (software WebGL, default camera, --scale up to 4);
        no SVG of the 3D view (raster only): --svg writes the 2D maps
  si [build] <deck.md|article.md> [--png [--scale 2]] [--svg]
        every chart fence as a picture: <name>-chart-<n>.png / .svg of its final step and,
        with more than one step, <name>-chart-<n>-step-<k>.png / .svg; a 3D chart is PNG only
  si [build] <timeline.md|infographic.md> [--png [--scale 2]] [--pdf] [--svg]
        timelines and infographics: <name>.png, pdfs/<name>.pdf (a timeline: paged and
        -compact) and <name>.svg, the frame as a vector picture with real text,
        gradients, shadows and the web fonts it uses
  si [build] <infographic.md> [--gif] [--mp4] [--fps 15] [--scale S] [--size phone,square,...]
        an animated infographic (animate: build|loop): <name>.gif (720 px wide, loops for
        loop, plays once for build) and <name>.mp4 (full size; needs ffmpeg); --size films
        each size: <name>-<size>.gif / .mp4 / .png
  si [build] <diagram.md> [--png] [--jpg] [--pdf] [--svg] [--gif] [--mp4] [--scale S]
        delivery diagrams (kanban, gantt, sequence, cfd, burndown, cycle-time, throughput, state,
        flowchart, class, wbs, storymap; type: diagram): the frame as
        <name>.png / .jpg / .svg and pdfs/<name>.pdf at its last step, the animation as .gif / .mp4;
        in any page --png / --svg also writes <name>-diagram-<n>-step-<k>.png per step
  si [build] <cards.md> [--pdf] [--mp4 [--dwell 2] [--size story|square]]
        a flash card page: --pdf prints cut-out sheets (backs lined up for double-sided
        paper), --mp4 films each card's front, turn and back (1920x1080; story 1080x1920);
        si play cards.md --terminal studies it in the terminal
  si [build] <card.md> [--pdf[=fold]] [--png] [--mp4] [--gif] [--size square|story] [--for names.csv]
        a greeting card: --pdf prints A5 sheets (fold: one A4 sheet), --png the front and the
        inside, --mp4 / --gif a film of it opening; --for makes a card per line of the CSV
        (columns to, from, occasion, photo, message, name) as <card>-<name>.html
  si code <file.md> [--id show] [--png [--scale 2]] [--svg] [--gif] [--mp4] [-o dir]
        code windows and shows: one <file>-<id>-<n>.png / .svg per step (window,
        backdrop and callouts) and <file>-<id>.gif / .mp4, the whole show animated
  si publish <file.md> --to linkedin|devto|hashnode|ghost|wordpress [--url URL] [--base-url URL] [--canonical URL] [--public] [--copy] [--yes]
        a deck to LinkedIn as a document post (its PDF), an article as a LinkedIn link
        post or to dev.to / Hashnode; a dry run that prints the requests unless --yes
  si publish <page.md> --to email --mail-to a@x[,b@y] | --for people.csv [--subject S] [--message M] [--from F] [--pdf] [--gif] [--upload s3|gcs|azure [--link-days N]] [--yes]
        the page's text in the mail, its .md (and PDF) attached, one per person; --for: a CSV with an email column
        ({column} fills the subject and message; a greeting card per line; --gif: the card opening, moving in the mail); --upload: signed links
        to the built page and PDF in a bucket (big decks). Login: si publish login email
  si publish <article.md> --to linkedin|medium --assist [--base-url URL]
        post assist, for editors with no API (LinkedIn articles, Medium): a Chrome window
        you log in to once (kept in ~/.si/assist/), si fills the title and the article,
        you read it and press Publish (si never sends your password or posts)
  si publish <course> --to skilljar [--base-url URL | --file-urls FILE] [--course-id ID] [--domain D [--slug S] [--catalog]] [--yes]
        a course (_course.md) to Skilljar: sections, HTML lessons, videos and SCORM lessons; the videos
        and packages go to <course>/.si/publish/skilljar/; Skilljar fetches them through a temporary
        tunnel (cloudflared), from --base-url (that folder online), or from --file-urls (a file of
        "<file> <url>" lines: signed URLs of a private bucket; behind a company proxy and in CI),
        else si uploads them; --domain also publishes it
        to that Skilljar domain (--slug its URL path, --catalog shown in the catalog); --course-id
        publishes into that existing course instead of a new one: its id, URL, domains and learning
        paths stay, its curriculum is replaced (lessons of the same title and kind keep their ids)
  si skilljar list | get <course> [--json]
        the organization's courses; one course (a course folder or a course id): its lessons and
        every domain it is published to, with slug and address (read only)
  si skilljar publish|unpublish <course> --domain D [--slug S] [--catalog] [--yes]
  si skilljar rm <course> [--yes]
        publish a course to a domain or take it off one; delete a course (cannot be undone);
        a dry run unless --yes
  si publish <video folder|post.md> [--to youtube,instagram] [--private] [--yes] [--again]
        a video to every platform its post.md names (type: post, to: youtube, instagram):
        the title, the shared text plus each platform's own section, tags, subtitles, the date,
        thumbnail:; the post records each link, and a later run sends only what is new (a
        thumbnail forgotten the first time); --again posts the video once more
  si publish <video folder> --to youtube [--private] [--yes]
        a filmed video to your YouTube channel: title, description, tags, files and the
        publish date from the folder's youtube.txt; private until that date; the .srt as subtitles
  si publish <video folder> --to instagram [--yes]
        the folder's 9:16 video as an Instagram Reel, captioned from its instagram.txt (or youtube.txt)
  si publish login email --url smtp.host[:port] --user U --token PASSWORD | --provider gmail|outlook --user ADDRESS [--client-id ID]
        a mail login; how to set up Gmail, Outlook, iCloud, Yahoo, Fastmail and the buckets: simple-ideas.org/features/email.html
  si publish login linkedin|devto|hashnode|ghost|wordpress|skilljar|youtube|instagram [--token T] [--user-id ID] [--client-id ID --client-secret S] [--client-file F] [--url site] [--user name]
  si publish logout [email|s3|gcs|azure|linkedin|devto|hashnode|ghost|wordpress|skilljar|youtube|instagram]
        store or forget a login (publish.<service>.* lines in ~/.si/si.conf, mode 0600; see docs/publish.md)
  si qr <text|URL|-> [-o name[.png|.jpg|.svg|.pdf]] [--png --jpg --svg --pdf | --type png,svg] [--terminal]
        a QR code (default qr.png, 1024 px)
        --wifi <SSID> [--password P] [--security WPA|WEP] encodes a Wi-Fi network
        --vcard <card.vcf> encodes a contact
        --ec <L|M|Q|H> the error correction (default M, raised when it fits)
        --style <square|dots> the look of the modules
        --fg <#rrggbb> the colour of the code
        --bg <#rrggbb|none> the background (none: transparent)
        --quiet <4> the margin, in modules
        --size <1024|5cm> pixels for PNG/JPG, the print size for PDF, the SVG width
        --logo <picture.png|.jpg|.svg> [--logo-size 20] puts a picture in the middle (level H;
        refused, with the size that fits, when the code could not be read)
  si mcp [dir]
        an MCP server on stdio for AI agents, working in dir (default: here): tools si_check (problems
        with file and line), si_rules (one section of the format), si_new, si_build, si_qr,
        si_screenshot (a slide as a picture), si_diagram (one diagram fence checked, as SVG and
        text), and for a native client (versioned, in memory):
        si_native_preview (HTML; protocol 2 adds a media bundle; protocol 3, a long-lived
        session: kept workspace copy, content-addressed media, slide and section hashes,
        patches for SI.patch), si_native_release, si_native_invalidate, si_native_motion,
        si_native_mindmap, si_native_theme_preview, si_native_outline, si_native_slide,
        si_native_index (definitions and references with ranges), si_native_rename
        (edits, nothing written)
        (docs/native-preview.md) and si_native_review (a keyed review link over files the
        client sends, docs/native-review.md). Claude Code: claude mcp add si -- si mcp
  si ca [trust|untrust]
        si's certificate authority for si play --remote --https: where it is and its fingerprint;
        trust adds it to this computer's trusted certificates (macOS asks for your password),
        so this laptop's browser shows the remote pages as secure too; untrust takes it out
  si mindmap import <file.opml|.mm|.xmind|.mmd> [-o out.md]
        turn an OPML, FreeMind, XMind or Mermaid mindmap file into a mind map page
  si mindmap export <map.md> --to opml|freemind|xmind|xmind8|mermaid [--map id] [-o file|-]
        write a mind map in another format (XMind and XMind 8 with xmind8: every map, one sheet each)
  si diagram import <file.mmd|.puml|.sql> [-o page.md]
        turn a Mermaid (flowchart, sequence, class, state, er), PlantUML (sequence, class,
        activity, use case, state, entity) or SQL schema (CREATE TABLE → er) file into an si
        diagram fence on stdout, or a type: diagram page with -o; what si cannot draw is
        named on stderr
  si diagram export <page.md> --mermaid|--plantuml [-o dir]
        write each flowchart, activity, class, sequence, state, usecase and er fence of a page
        as <page>-<n>.mmd or .puml beside it; what the format cannot say is named on stderr
  si demo test <script.md> [--feature "Name"] [--junit report.xml] [-o dir]
        run a web demo script (type: demo with app:, a URL or the app's folder) in headless
        Chrome as a test: clicks, typing, expectations; report.html + report.json in
        demo-out/<script>/, exit 1 on a failure; --junit writes JUnit XML for CI
  si demo run <script.md> [--feature "Name"] [--with captions,…] [--voice engine:name] [--viewport phone|tablet|WxH] [-o dir]
        the same steps filmed with a drawn cursor, notes and blurred secrets, narrated from
        the Say: lines (kokoro, system, elevenlabs, openai): one file, <script>.mp4 with a
        chapter per feature; --with captions, silent, audio, subtitles, transcript, chapters,
        clips, report, readme, vertical (9:16), highlight (about 60 s) or all (si demo --help)
  si demo draft <https://site> [--out file.md] [--pages 6]
        read a site headless (same origin, robots.txt obeyed, no clicks) and write a first
        promo script from its own words, ready for si demo test
  si voice say "text" [--voice engine:name] [-o out.wav] | list [engine]
        say a line aloud with the narration voice (like macOS say; -o saves a WAV), list voices
  si voice install|uninstall kokoro [--dir D]
        set up Kokoro, the natural offline voice, in one command (a Python venv + model files)
  si voice login|logout elevenlabs|openai
        keep a cloud voice's API key in your own si.conf (0600), never in a project's
  si music list | play <name> [seconds] | get <name> | credit <name>
        si's music library for narrated videos (music: hackbeat · 12% in a deck): free tracks,
        fetched once and checked; play hears a preview, credit prints the line to publish with it
  si sandbox host init|start|stop|status|rm
        the si-sandbox Colima VM where labs' Docker boxes run: Docker, sysbox (boxes run
        unprivileged), no host folder mounted; init sizes it to 3/4 of this machine's memory
  si sandbox build <dir> -t name:tag | try <lab.md|image>
        build a lab image into the sandbox host; start a box and open a shell in it
        si play of a lab with sandbox: <image> first makes its Docker box there: the drawer's
        tabs open in it, ✓ Check runs in it, [x](sandbox:8080) opens its ports; removed on
        quit. --trusted-sandbox lets it run privileged on a host without sysbox
  si class [new <course> --seats N | --roster people.csv | list | codes <id> | start <id> | rm <id>]
        classes on this machine: a seat code per learner, a Docker box per seat from the
        course's sandbox:, shared with --tunnel or --https; learners reach only their own
        box's shells. si class alone opens the planner (a keyed page on this machine)
  si doctor
        the optional programs si can use (Chrome, ffmpeg, git, …): found or not, and
        how to install each on this computer
  si task add "text" [--project N --priority high --due DATE --who ana --est 2h] | add project "Name"
  si task modify "text" --task N | done N | reopen N | start N | stop [N] | rm N
  si task list [--project N] [--all] [--output html|md|adoc|kanban|gantt|json] [-o file]
        a task list kept in tasks.md (type: task, found here or in a folder above):
        projects, priority, owner, due dates, time per task (start/stop); si play
        tasks.md shows it as a page with a board and a table per project
  si flashcard from talk.md | export cards.md | import notes.txt [-o file] [--title T]
        flash cards: draft a page from a talk's Points:, write Anki's import file,
        or read an Anki (or tab-separated) file into a type: flashcard page
  si view <file> [--theme name]
        a file in the terminal, like bat: an si file opens with a card of what it is
        (type, slides, minutes, speakers, problems), Markdown and AsciiDoc as a coloured
        page, other text highlighted; Tab picks a link, Enter follows it (a web address
        asks first, then opens the browser), Backspace goes back. Piped: plain text
  si help [topic|topics|all] [--pretty] [--format json|tab|html]
        short topic index by default; a topic gives focused help, all gives the full reference;
        --pretty opens a searchable terminal viewer; formats are for scripts or standalone HTML
  si rehearse <file.md> [--narration <dir|latest>]
        the pace of a recording (the teleprompter's Record button): per slide, planned
        (Notes: (N min)), spoken, and the words per minute of its script
  si check <dir|file.md> [--budget]
        validate decks: title, directives, assets, includes; exit 1 on a problem. A project with a
        structure: also checks every folder of sources and warns about the map: a bundle that would
        be empty, a kind with no folder, a source in another kind's folder
        --budget also fails pages over 1 MB (3D: 1.5 MB); budget.page / budget.3d in si.conf set it
  si new <name> [--type deck|article|guide|book|course|site|website|page|lab|demo|mindmap|mindmap3d|codeshow|timeline|infographic|architecture|design|status|flashcard|greeting|screenplay|playscript]
        [--kind resume|portfolio|landing]
        scaffold <name>/ with a deck that uses every rule; with --type, a small
        starter of that type (<name>.md, or a <name>/ folder for guide, book,
        course and site), added to the menu of the guide or site it is created in; a website
        starts from a kind with --type website --kind resume (or --type resume)
  si new <name> --template talk|lesson|demo|workshop|pitch
        <name>.md: a deck with the shape of a talk (story, number, before and after, a call to
        action), a lesson (objectives, idea, exercise, recap), a live demo (terminal cues), a
        workshop (agenda, labs, break) or a pitch (problem, traction, market, team, ask), with
        Notes: and Points: to rewrite
  si new <name> --structure
        a project with a structure map: si.conf with the structure: block, its folders,
        the deck in md/ (plain si new does the same when <name>/si.conf has a structure:)
  si fix <dir|file.md>... [--write]
        turn raw-HTML components into si syntax: <span class="hl"> into ==text==,
        the pill into <!-- badge -->, the logo lockup into <!-- logo -->, simple card
        grids into <!-- cards -->; prints what would change, writes with --write
  si new-canvas <name>
        scaffold <name>.svg (a working animated canvas) + <name>.md to preview it
  si migrate <dir|file> [--output dir] [--ai "<command>"]
        print an editorial-migration prompt for an existing deck (pipe it to an
        AI agent, or run it with --ai "claude -p" / --ai "gemini", etc.)
  si manual [--slides] [--pdf] [--output dir]
        render the built-in user manual as self-contained HTML (and PDF with --pdf)
  si selfinstall [dir] [--yes]
        copy this si binary into a bin folder (asks, default: where si already is,
        else ~/.local/bin), then say whether it is on your PATH and how to add it
  si selfupdate
        download the latest release binary for this OS/arch (checksum-verified) and
        replace the running si; needs write access to si's install directory
  Use si without installing it (Docker or a compatible engine):
        docker run --rm -p 8734:7070 -v "$PWD:/workspace" ghcr.io/felipeg48/si:latest
        the default is Studio; command-click its printed link. Add check /workspace
        or build /workspace -o /workspace/html after the image for other commands.
        See https://simple-ideas.org/download.html for versioned tags and details.
  si rules
        print the markdown rules (RULES.md); every rule, the manual and live examples
        are on https://simple-ideas.org/
  si report [--feature] [--open]
        print (or open) a new GitHub issue for a problem, or with --feature for an idea,
        with the version and OS filled in
  si theme list [--community]
        list the built-in themes (name, display name, aliases) for --theme / theme:;
        --community lists the shared themes of the community repo (theme: community:<name>)
  si theme check <file.css>       (also: si check <file.css>)
        a theme file's unknown tokens, wrong values and WCAG contrast in light and dark
  si theme export <name|file.css> [--format css|dtcg] [-o <file>]
        a theme as one shareable file: its tokens and looks, with -o its fonts in fonts/
        beside it (inlined on stdout), or as W3C Design Tokens JSON with --format dtcg
  si theme import <file.css|file.tokens.json|https://…|community:<name>> [-o <dir>] [--use]
        check a theme and copy it into themes/ (or <dir>); --use also writes theme: into si.conf
  si theme from <logo.png|jpg|gif|svg> [-o <dir|file.css>] [--name N] [--accent '#hex'] [--use]
        a theme from a logo's colours, light and dark, every pair WCAG AA; themes/<name>.css
  si --export css-rules|rules|conf|example|themes|agent-rules|docs-site|player [--output <path>]
        css-rules: starter stylesheet with every --si-* token and .si-* hook
        rules:     RULES.md
        conf:      a starter si.conf with the default keys and features
        example:   an example to copy from (default output: ./si-example); --type picks it:
                   deck (default; also slides, mindmap: the showcase with its mind maps), article, guide (also tutorial), lab, book (also reference), course, demo, site, infographic, video (a recording and its edit), all
        themes:    one sample deck per built-in theme (default: ./si-themes)
        docs-site: the si docs site source (rules pages generated from RULES.md, the manual,
                   live examples; default: ./si-docs-site); then si build it
        player:    the video player for pages si did not build: si-player.css, si-player.js, a README and
                   demo.html (default: ./si-player, or si --export player <dir>); data-video="clip.mp4" elements become players
        agent-rules: CLAUDE.md + AGENTS.md telling a coding agent how to write si decks
        skill:     the si Agent Skill (SKILL.md + references/, default .claude/skills/si/); in Claude Code:
                   /plugin marketplace add felipeg48/simple-ideas, then /plugin install si@simple-ideas
                   (default: the current dir; -o - prints it; never overwrites)

Flags (GNU style, before or after the path):
  -o, --output <path>   output directory (build) or file (export)
      --css <path>      user stylesheet file or directory; repeatable; loads after the theme
      --theme <name>    built-in theme (si theme list: studio, paper, mono, slate, twilight, forest, sunrise, neon, newsprint), a .css theme file or an https:// URL; overrides theme: front matter
      --conf <path>     read si.conf (key remaps, feature toggles, default theme); default: si.conf next to the deck
      --title <text>    build, play: title for the index page — its <title> and <h1> (default: the source dir name)
      --site-title <text> alias for --title: the site or landing page title (--site <text> still works, with a warning)
      --ai <command>    migrate: pipe the migration prompt to this agent command (e.g. "claude -p")
      --addr <host:port> play address (default 127.0.0.1:7070)
      --recordings <dir> --web: where Record meeting saves and lists recordings (default <dir>/meetings)
      --remote[=tp,draw,clicker] play: a second, keyed listener for a tablet or phone on your network: tp = teleprompter, draw = draw pad, clicker = phone remote (default: all)
      --remote-addr <host:port> play: the --remote address (default 0.0.0.0, the play port + 1)
      --tunnel          play: --audience over a temporary public HTTPS address (Cloudflare quick tunnel; needs
                        cloudflared), for a remote audience on a video call; only the audience side, gone at exit
      --audience        play: the room follows the talk on their phones (a separate key; no notes, no control);
                        <!-- qr: audience --> on a slide shows the code; works with --remote and --https
      --https[=tailscale] play --remote, --audience, --review: serve those pages over HTTPS, with si's own certificate authority
                        (each phone trusts it once, from the "first time" code) or a Tailscale certificate
      --relay           play, serve: a course's result events go through this server's /_si/relay, signed
                        with webhook-secret and forwarded to its webhook:, on any address (always on loopback)
      --class           serve, play: the live class view of a course: learners' pages send their events here too (kept in
                        .si/class/<date>.jsonl); /_si/class shows learners by lessons, who is stuck, quiz questions, CSV
                        (loopback, or the keyed link si prints); with --terminal the class shows as text in the terminal
      --offline         code: / diff: use the cache only (CI, a plane); fails on what was never fetched
      --no-instructor   build: leave the instructor demo scripts (type: demo) out of a participant build
      --instructor      build a course (_course.md) for the instructor: the demos' runbooks, the decks' teleprompter,
                        instructor notes, lab solutions open (the default build is the learner's)
      --zip             also write the whole output folder as <name>.zip beside it (decks, a course, any folder)
      --scorm[=single]  build a course: also write <course>-scorm12.zip (SCORM 1.2) beside the output folder, one SCO
                        per lesson, or one for the whole course with =single
      --no-film         build a course: do not film its web demo lessons (si demo run) when their video is missing or old
      --open            play: open the browser
      --view <look>     play, serve, build, check on a terminal: ledger (default), badges, checklist or steps;
                        also SI_VIEW or ui.view: in si.conf (the flag wins, then SI_VIEW, the project's si.conf, yours);
                        piped output, NO_COLOR=1 or TERM=dumb print the plain lines. si play on a terminal: m shows
                        the live monitor (CPU, memory, shells, links, open pages, the slide, recent reloads), o opens
                        the browser, q quits
      --dev             play: hot reload — morph changed slides in place (keeps the current slide, step and overview)
      --no-inline-media build: copy images and videos next to the HTML instead of data URIs (also shares three.js, as below)
      --share-assets    build: write three.js once into _si/ beside the pages and link it, instead of inlining it into every page with a 3D mind map
      --review          play, serve: a keyed link (port + 2) where reviewers on your network leave comments on slides and sections
      --review-addr <host:port> the --review address (default 0.0.0.0, the port + 2)
      --pdf             build: also render each deck to pdfs/<name>.pdf and link it from the index tiles (needs headless Chrome);
                        play: build the missing and stale pdfs/<name>.pdf in the background, with progress;
                        a course: <course>-workbook.pdf (with --instructor, <course>-instructor-guide.pdf)
      --export <what>   css-rules, rules, conf, example, themes, agent-rules, skill or player
  -h, --help            this help
      --version         print the version (--version --verbose: build, links, credits)

Example:
  si --css css/ --output html/ md/
`

// handoutFlag is --handout (each deck's handout:, else slides only) or
// --handout=slides|lines|points|notes (every deck). By default a handout
// carries no speaker text; points (Points:) and notes (the Notes: script) are
// asked for by name.
type handoutFlag string

func (h *handoutFlag) IsBoolFlag() bool { return true }
func (h *handoutFlag) String() string   { return string(*h) }
func (h *handoutFlag) Set(v string) error {
	switch v {
	case "true":
		*h = "deck" // each deck's own handout:, else slides
	case "false":
		*h = ""
	case "slides", "grid", "lines", "points", "notes":
		*h = handoutFlag(handoutMode(v))
	default:
		return fmt.Errorf("--handout=%q: use slides, lines, points or notes", v)
	}
	return nil
}

// pdfFlag is --pdf, or --pdf=fold: a greeting card on an A4 sheet folded
// across instead of one A5 sheet per side.
type pdfFlag struct{ on, fold *bool }

func (f *pdfFlag) IsBoolFlag() bool { return true }
func (f *pdfFlag) String() string   { return "" }
func (f *pdfFlag) Set(v string) error {
	switch v {
	case "true", "flat":
		*f.on, *f.fold = true, false
	case "fold":
		*f.on, *f.fold = true, true
	case "false":
		*f.on, *f.fold = false, false
	default:
		return fmt.Errorf("--pdf=%q: use --pdf, or --pdf=fold for a greeting card", v)
	}
	return nil
}

// scormFlag is --scorm (one SCO per lesson) or --scorm=single (one SCO for
// the whole course).
type scormFlag string

func (f *scormFlag) IsBoolFlag() bool { return true }
func (f *scormFlag) String() string   { return string(*f) }
func (f *scormFlag) Set(v string) error {
	switch v {
	case "true", "lesson":
		*f = "lesson"
	case "false":
		*f = ""
	case "single":
		*f = "single"
	default:
		return fmt.Errorf("--scorm=%q: use --scorm (one SCO per lesson) or --scorm=single", v)
	}
	return nil
}

// httpsFlag is --https (si's own certificate authority) or --https=tailscale.
// autoplayFlag is --autoplay (si play: decks open ready to auto-play; si
// build: the voice files beside each page) or --autoplay=inline (si build:
// the voice inside the page).
type autoplayFlag string

func (a *autoplayFlag) IsBoolFlag() bool { return true }
func (a *autoplayFlag) String() string   { return string(*a) }
func (a *autoplayFlag) Set(v string) error {
	switch v {
	case "true", "files":
		*a = "files"
	case "inline":
		*a = "inline"
	case "false":
		*a = ""
	default:
		return fmt.Errorf("--autoplay=%q: use --autoplay or --autoplay=inline", v)
	}
	return nil
}

type httpsFlag string

func (h *httpsFlag) IsBoolFlag() bool { return true }
func (h *httpsFlag) String() string   { return string(*h) }
func (h *httpsFlag) Set(v string) error {
	switch v {
	case "true", "local":
		*h = "local"
	case "false":
		*h = ""
	case "tailscale":
		*h = "tailscale"
	default:
		return fmt.Errorf("--https=%q: use --https (si's own certificate) or --https=tailscale", v)
	}
	return nil
}

// remoteFlag is --remote (every role) or --remote=tp,draw (only these).
type remoteFlag struct{ roles []string }

func (r *remoteFlag) IsBoolFlag() bool { return true }
func (r *remoteFlag) String() string   { return strings.Join(r.roles, ",") }
func (r *remoteFlag) Set(v string) error {
	if v == "true" {
		r.roles = append([]string(nil), serve.RemoteRoles...)
		return nil
	}
	r.roles = nil
	if v == "false" {
		return nil
	}
	for _, w := range strings.Split(v, ",") {
		w = strings.TrimSpace(w)
		if _, ok := serve.RemoteRoleNames[w]; !ok {
			return fmt.Errorf("unknown --remote role %q (use %s)", w, strings.Join(serve.RemoteRoles, ", "))
		}
		r.roles = append(r.roles, w)
	}
	return nil
}

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

type options struct {
	output, addr, export, theme, conf, title, ai string
	// si task
	taskFile, taskProject, taskID, taskPriority, taskDue, taskWho, taskEst string
	all                                                                    bool
	kind                                                                   string // --type of --export example
	siteKind                                                               string // si new --type website --kind resume|portfolio|landing
	remoteAddr                                                             string
	bundle                                                                 string // si play --bundle DIR: a built preview folder served until the first change
	ready                                                                  bool   // si play --ready: the si-ready line once pages are served
	recordings                                                             string // si --web --recordings DIR
	siteOld                                                                string // the old --site <text>, now --site-title
	remote                                                                 remoteFlag
	https                                                                  httpsFlag    // si play --remote --https[=tailscale]
	handout                                                                handoutFlag  // si build --handout[=points|lines|grid]
	autoplay                                                               autoplayFlag // si play --autoplay; si build --autoplay[=inline]
	voice                                                                  string       // si build --mp4 --voice engine[:name]: narrate from the Notes:
	open, help, pretty, ver, verbose, feature                              bool
	noInline, pdf, slides, dev, web, noOpen, noReload, private, force      bool
	audio                                                                  bool     // book audiobook
	pdfFold                                                                bool     // --pdf=fold: a greeting card printed to fold
	forCSV                                                                 string   // si build card.md --for names.csv: a greeting card per row
	template                                                               string   // si new --template talk|lesson|demo|workshop|pitch
	argv                                                                   []string // the command line as given (si build: what changes the output)
	bar                                                                    *buildBar
	container, filesOnly, runIt, lab                                       bool   // si dist --container [--lab]
	tag, engine, platform, serveAs, siBinary                               string // si dist --container
	key, labDir, labStart                                                  string // si lab
	operator, opsAddr                                                      string // si serve, si lab: the operator API
	lines                                                                  int    // si ops logs --lines
	share                                                                  bool   // --share-assets
	md, docx, rtf, epub                                                    bool   // si build <book|guide|article> --md --docx --rtf --epub
	chapters                                                               multi  // book PDF chapter slugs, lists or ranges
	splitChapters                                                          bool
	write                                                                  bool // si fix --write
	terminal, notes                                                        bool // si play --terminal [--notes]; si --terminal
	dump                                                                   int  // si play --terminal --dump N
	size                                                                   string
	speaker                                                                string    // si play --terminal --notes --speaker Ana
	serveMode                                                              bool      // si serve: play without the terminal (everything, for readers)
	offline                                                                bool      // code: / diff: from the cache only
	noInstructor                                                           bool      // si build: leave type: demo scripts out (a participant build)
	instructor, zip, noFilm                                                bool      // si build course/: --instructor, --zip, --no-film
	scorm                                                                  scormFlag // si build course/ --scorm[=single]
	svg, png                                                               bool      // si build: mind map pages also as SVG / PNG
	scale                                                                  float64   // si build --png: device pixels per CSS pixel
	dwell                                                                  float64   // si build deck.md --mp4: seconds on every slide view
	budget                                                                 bool      // si check --budget: fail pages over the size budget
	review                                                                 bool      // si serve / si play --review: a keyed listener for reviewers' comments
	reviewAddr                                                             string    // --review-addr
	to, mapID                                                              string    // si mindmap export --to, --map
	mermaid, plantuml                                                      bool      // si diagram export --mermaid / --plantuml
	gif                                                                    bool      // si code --gif; si build infographic.md --gif
	fps                                                                    int       // si build infographic.md --gif --fps (15)
	sizeSet, scaleSet                                                      bool      // --size, --scale given (an infographic's sizes; its GIF/MP4 width)
	showID                                                                 string    // si code --id
	url, token, clientID, clientSecret, user, clientFile, userID           string    // si publish
	canonical, baseURL, fileURLs                                           string    // si publish
	mailTo, subject, message, from, provider, upload                       string    // si publish --to email
	linkDays                                                               int
	letter                                                                 bool       // book.paper: letter in si.conf: document PDFs, .docx and .rtf on US Letter
	domain, slug, courseID                                                 string     // si skilljar, si publish --to skilljar: the domain to publish to, its URL path; --course-id: publish into that existing course (#56)
	catalog, json                                                          bool       // si skilljar: shown in the domain's catalog; JSON output
	yes, copy, assist, public, mp4, again                                  bool       // si publish --yes/--copy/--assist/--public/--again; --mp4
	community                                                              bool       // si theme list --community
	skilljar                                                               bool       // si play --skilljar: the course as Skilljar's learner view
	dissolve                                                               bool       // --mp4 --dissolve: stills that dissolve, not the filmed motion
	noLive                                                                 bool       // --mp4 --no-live: film a deck's cues without running its setup:/start:
	narration                                                              string     // --mp4 --narration <dir|latest>: the teleprompter's recording paces and voices the video
	port                                                                   int        // si publish login linkedin: the loopback redirect port
	qrEC, qrLogo, qrStyle, qrFG, qrBG, qrName                              string     // si qr
	qrWifi, qrPassword, qrSecurity, qrVCard                                string     // si qr --wifi / --vcard
	qrLogoSize                                                             float64    // si qr --logo-size, percent of the width
	qrQuiet                                                                int        // si qr --quiet, modules
	qrJPG, qrECSet                                                         bool       // si qr --jpg; --ec given
	audience                                                               bool       // si play --audience: the room follows the talk on their phones
	tunnel                                                                 bool       // si play --tunnel: the audience side on a temporary public address
	relay                                                                  bool       // si play / si serve --relay: /_si/relay on any address (always on loopback)
	class                                                                  bool       // si serve / si play --class: the live class view (/_si/class)
	format                                                                 string     // si theme export --format css|dtcg
	use                                                                    bool       // si theme import --use: write theme: into si.conf
	accent                                                                 string     // si theme from --accent: keep this colour
	trust                                                                  bool       // si play/build/serve github:…/a URL: run code from elsewhere without asking (CI)
	trustedSandbox                                                         bool       // si play --trusted-sandbox: a lab's box may run privileged on a host without sysbox
	structure                                                              bool       // si new --structure: the project structure map and its folders
	staged                                                                 bool       // a structured build's inner pass (writes the flat layout to staging)
	userPDF                                                                bool       // a structured build: --pdf was given, not only a map's deck:pdf
	srcDirs                                                                []string   // more folders of sources (a project structure's folders)
	collect                                                                *collected // what the inner pass copied and inlined, for the structure
	with                                                                   string     // si build edit.md --with captions,vertical (a video edit's variants)
	view                                                                   string     // --view ledger|badges|checklist|steps: the terminal look (look.go)
	css                                                                    multi
	args                                                                   []string
}

// parseArgs accepts GNU-style long flags anywhere on the command line:
// `si --css css/ --output html/ md/` and `si md/ -o html/` both work.
func parseArgs(argv []string, stderr io.Writer) (*options, error) {
	o := &options{argv: argv}
	fl := flag.NewFlagSet("si", flag.ContinueOnError)
	fl.SetOutput(io.Discard)
	fl.StringVar(&o.output, "output", "", "")
	fl.StringVar(&o.output, "out", "", "")
	fl.StringVar(&o.output, "o", "", "")
	fl.StringVar(&o.addr, "addr", "127.0.0.1:7070", "")
	fl.StringVar(&o.recordings, "recordings", "", "")
	fl.Var(&o.remote, "remote", "")
	fl.StringVar(&o.remoteAddr, "remote-addr", "", "")
	fl.StringVar(&o.bundle, "bundle", "", "")
	fl.BoolVar(&o.ready, "ready", false, "")
	fl.Var(&o.https, "https", "")
	fl.Var(&o.handout, "handout", "")
	fl.Var(&o.autoplay, "autoplay", "")
	fl.StringVar(&o.voice, "voice", "", "")
	fl.StringVar(&o.with, "with", "", "")
	fl.StringVar(&o.view, "view", "", "")
	fl.StringVar(&o.export, "export", "", "")
	fl.StringVar(&o.kind, "type", "", "")
	fl.StringVar(&o.siteKind, "kind", "", "")
	fl.BoolVar(&o.offline, "offline", false, "")
	fl.BoolVar(&o.noInstructor, "no-instructor", false, "")
	fl.BoolVar(&o.instructor, "instructor", false, "")
	fl.Var(&o.scorm, "scorm", "")
	fl.BoolVar(&o.zip, "zip", false, "")
	fl.BoolVar(&o.noFilm, "no-film", false, "")
	fl.BoolVar(&o.open, "open", false, "")
	fl.StringVar(&o.taskFile, "file", "", "")
	fl.StringVar(&o.taskProject, "project", "", "")
	fl.StringVar(&o.taskID, "task", "", "")
	fl.StringVar(&o.taskPriority, "priority", "", "")
	fl.StringVar(&o.taskDue, "due", "", "")
	fl.StringVar(&o.taskWho, "who", "", "")
	fl.StringVar(&o.taskEst, "est", "", "")
	fl.BoolVar(&o.all, "all", false, "")
	fl.BoolVar(&o.dev, "dev", false, "")
	fl.BoolVar(&o.web, "web", false, "")
	fl.BoolVar(&o.noOpen, "no-open", false, "")
	fl.BoolVar(&o.noReload, "no-reload", false, "")
	fl.BoolVar(&o.noInline, "no-inline-media", false, "")
	fl.BoolVar(&o.share, "share-assets", false, "")
	fl.BoolVar(&o.structure, "structure", false, "")
	fl.Var(&pdfFlag{&o.pdf, &o.pdfFold}, "pdf", "")
	fl.BoolVar(&o.audio, "audio", false, "")
	fl.BoolVar(&o.md, "md", false, "")
	fl.BoolVar(&o.docx, "docx", false, "")
	fl.BoolVar(&o.rtf, "rtf", false, "")
	fl.BoolVar(&o.epub, "epub", false, "")
	fl.Var(&o.chapters, "chapters", "")
	fl.BoolVar(&o.splitChapters, "split-chapters", false, "")
	fl.BoolVar(&o.svg, "svg", false, "")
	fl.BoolVar(&o.png, "png", false, "")
	fl.Float64Var(&o.scale, "scale", 2, "")
	fl.Float64Var(&o.dwell, "dwell", 0, "")
	fl.StringVar(&o.to, "to", "", "")
	fl.BoolVar(&o.mermaid, "mermaid", false, "")
	fl.BoolVar(&o.plantuml, "plantuml", false, "")
	fl.StringVar(&o.mapID, "map", "", "")
	fl.BoolVar(&o.gif, "gif", false, "")
	fl.StringVar(&o.forCSV, "for", "", "")
	fl.StringVar(&o.template, "template", "", "")
	fl.IntVar(&o.fps, "fps", 0, "")
	fl.StringVar(&o.showID, "id", "", "")
	fl.StringVar(&o.url, "url", "", "")
	fl.StringVar(&o.token, "token", "", "")
	fl.StringVar(&o.user, "user", "", "")
	fl.StringVar(&o.userID, "user-id", "", "")
	fl.StringVar(&o.clientID, "client-id", "", "")
	fl.StringVar(&o.clientSecret, "client-secret", "", "")
	fl.StringVar(&o.clientFile, "client-file", "", "")
	fl.BoolVar(&o.private, "private", false, "")
	fl.BoolVar(&o.force, "force", false, "")
	fl.BoolVar(&o.container, "container", false, "")
	fl.BoolVar(&o.filesOnly, "files-only", false, "")
	fl.BoolVar(&o.runIt, "run", false, "")
	fl.StringVar(&o.tag, "tag", "", "")
	fl.StringVar(&o.engine, "engine", "", "")
	fl.StringVar(&o.platform, "platform", "", "")
	fl.StringVar(&o.serveAs, "serve", "site", "")
	fl.StringVar(&o.siBinary, "si-binary", "", "")
	fl.StringVar(&o.key, "key", "", "")
	fl.StringVar(&o.operator, "operator", "on", "")
	fl.StringVar(&o.opsAddr, "ops-addr", "", "")
	fl.IntVar(&o.lines, "lines", 0, "")
	fl.StringVar(&o.labDir, "lab-dir", "", "")
	fl.StringVar(&o.labStart, "start", "", "")
	fl.BoolVar(&o.lab, "lab", false, "")
	fl.StringVar(&o.canonical, "canonical", "", "")
	fl.StringVar(&o.baseURL, "base-url", "", "")
	fl.StringVar(&o.fileURLs, "file-urls", "", "")
	fl.StringVar(&o.mailTo, "mail-to", "", "")
	fl.StringVar(&o.subject, "subject", "", "")
	fl.StringVar(&o.message, "message", "", "")
	fl.StringVar(&o.from, "from", "", "")
	fl.StringVar(&o.provider, "provider", "", "")
	fl.StringVar(&o.upload, "upload", "", "")
	fl.IntVar(&o.linkDays, "link-days", 7, "")
	fl.StringVar(&o.domain, "domain", "", "")
	fl.StringVar(&o.slug, "slug", "", "")
	fl.StringVar(&o.courseID, "course-id", "", "")
	fl.BoolVar(&o.catalog, "catalog", false, "")
	fl.BoolVar(&o.json, "json", false, "")
	fl.BoolVar(&o.yes, "yes", false, "")
	fl.BoolVar(&o.again, "again", false, "")
	fl.BoolVar(&o.copy, "copy", false, "")
	fl.BoolVar(&o.assist, "assist", false, "")
	fl.BoolVar(&o.community, "community", false, "")
	fl.BoolVar(&o.skilljar, "skilljar", false, "")
	fl.BoolVar(&o.public, "public", false, "")
	fl.BoolVar(&o.mp4, "mp4", false, "")
	fl.StringVar(&o.narration, "narration", "", "")
	fl.BoolVar(&o.dissolve, "dissolve", false, "")
	fl.BoolVar(&o.noLive, "no-live", false, "")
	fl.BoolVar(&o.budget, "budget", false, "")
	fl.BoolVar(&o.review, "review", false, "")
	fl.StringVar(&o.reviewAddr, "review-addr", "", "")
	fl.IntVar(&o.port, "port", 8723, "")
	fl.BoolVar(&o.write, "write", false, "")
	fl.BoolVar(&o.terminal, "terminal", false, "")
	fl.BoolVar(&o.notes, "notes", false, "")
	fl.StringVar(&o.speaker, "speaker", "", "")
	fl.IntVar(&o.dump, "dump", 0, "")
	fl.StringVar(&o.size, "size", "100x30", "")
	fl.BoolVar(&o.help, "help", false, "")
	fl.BoolVar(&o.help, "h", false, "")
	fl.BoolVar(&o.pretty, "pretty", false, "")
	fl.BoolVar(&o.ver, "version", false, "")
	fl.BoolVar(&o.verbose, "verbose", false, "")
	fl.BoolVar(&o.feature, "feature", false, "")
	fl.Var(&o.css, "css", "")
	fl.StringVar(&o.theme, "theme", "", "")
	fl.StringVar(&o.conf, "conf", "", "")
	fl.StringVar(&o.title, "title", "", "")
	fl.StringVar(&o.title, "site-title", "", "")
	fl.StringVar(&o.siteOld, "site", "", "") // deprecated alias of --site-title; --site is kept for site features
	fl.StringVar(&o.ai, "ai", "", "")
	fl.BoolVar(&o.slides, "slides", false, "")
	fl.StringVar(&o.qrEC, "ec", "M", "")
	fl.StringVar(&o.qrLogo, "logo", "", "")
	fl.Float64Var(&o.qrLogoSize, "logo-size", 20, "")
	fl.StringVar(&o.qrStyle, "style", "square", "")
	fl.StringVar(&o.qrFG, "fg", "", "")
	fl.StringVar(&o.qrBG, "bg", "", "")
	fl.StringVar(&o.qrName, "name", "", "")
	fl.IntVar(&o.qrQuiet, "quiet", 4, "")
	fl.BoolVar(&o.qrJPG, "jpg", false, "")
	fl.StringVar(&o.qrWifi, "wifi", "", "")
	fl.StringVar(&o.qrPassword, "password", "", "")
	fl.StringVar(&o.qrSecurity, "security", "WPA", "")
	fl.StringVar(&o.qrVCard, "vcard", "", "")
	fl.BoolVar(&o.audience, "audience", false, "")
	fl.BoolVar(&o.tunnel, "tunnel", false, "")
	fl.BoolVar(&o.relay, "relay", false, "")
	fl.BoolVar(&o.class, "class", false, "")
	fl.StringVar(&o.format, "format", "", "")
	fl.BoolVar(&o.use, "use", false, "")
	fl.StringVar(&o.accent, "accent", "", "")
	fl.BoolVar(&o.trust, "trust", false, "")
	fl.BoolVar(&o.trustedSandbox, "trusted-sandbox", false, "")
	for {
		if err := fl.Parse(argv); err != nil {
			return nil, err
		}
		argv = fl.Args()
		if len(argv) == 0 {
			break
		}
		if argv[0] == "--" {
			o.args = append(o.args, argv[1:]...)
			break
		}
		o.args = append(o.args, argv[0])
		argv = argv[1:]
	}
	fl.Visit(func(f *flag.Flag) {
		o.qrECSet = o.qrECSet || f.Name == "ec"
		o.sizeSet = o.sizeSet || f.Name == "size"
		o.scaleSet = o.scaleSet || f.Name == "scale"
	})
	if o.siteOld != "" {
		fmt.Fprintln(stderr, "si: warning: --site <text> is now --site-title <text>")
		if o.title == "" {
			o.title = o.siteOld
		}
	}
	return o, nil
}

func main() {
	quickUpdateNotice(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(argv []string, stdout, stderr io.Writer) int {
	render.SIVersion = version // course result events carry it
	if len(argv) > 0 && (argv[0] == "record" || len(argv) > 1 && argv[0] == "meeting" && argv[1] == "record") {
		return runRecord(argv[1+boolInt(argv[0] == "meeting"):], stdout, stderr)
	}
	if len(argv) > 0 && argv[0] == "meeting" {
		return runMeeting(argv[1:], stdout, stderr)
	}
	if len(argv) > 0 && argv[0] == "demo" { // its own flags (--feature takes a name)
		return runDemo(argv[1:], stdout, stderr)
	}
	if len(argv) > 0 && argv[0] == "voice" { // its own flags
		return runVoice(argv[1:], stdout, stderr)
	}
	if len(argv) > 0 && argv[0] == "music" {
		return runMusic(argv[1:], stdout, stderr)
	}
	if len(argv) > 0 && argv[0] == "sandbox" { // its own flags (sandbox.go)
		return runSandbox(argv[1:], stdout, stderr)
	}
	if len(argv) > 0 && argv[0] == "class" { // its own flags (class.go)
		return runClass(argv[1:], stdout, stderr)
	}
	o, err := parseArgs(argv, stderr)
	if err != nil {
		return usageErr(stderr, strings.Replace(err.Error(), "flag provided but not defined: -", "unknown option --", 1))
	}
	loadPrivateThemes(o)
	if o.ver {
		printVersion(stdout, o.verbose)
		return exitOK
	}
	deck.Offline = o.offline
	if o.theme != "" {
		lower := strings.ToLower(o.theme)
		if !strings.HasSuffix(lower, ".css") && !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			name := assets.CanonicalTheme(o.theme)
			if _, ok := assets.Themes[name]; !ok {
				return usageErr(stderr, fmt.Sprintf("unknown theme %q (see: si theme list)", o.theme))
			}
			if assets.PrivateThemeLocked(o.theme) {
				fmt.Fprintf(stderr, "warning: --theme %q is private and not switched on (SI_PRIVATE_THEMES or private-themes: in si.conf); using studio\n", o.theme)
			}
			o.theme = name
		}
	}
	// si --terminal [dir]: the Studio in the terminal (si play x --terminal is the presenter)
	if o.terminal && !o.class && !o.help && (len(o.args) == 0 || len(o.args) == 1 && isDir(o.args[0])) {
		dir := "."
		if len(o.args) == 1 {
			dir = o.args[0]
		}
		self, _ := os.Executable()
		err := tui.Studio(dir, tui.StudioOptions{Theme: o.theme, Self: self,
			Run: func(args []string, out io.Writer) int { return run(args, out, out) }})
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		return exitOK
	}
	if o.web && !o.help {
		if len(o.args) > 1 {
			return usageErr(stderr, "--web takes at most one [dir]")
		}
		dir := "."
		if len(o.args) == 1 {
			dir = o.args[0]
		}
		return web(dir, o, stdout, stderr)
	}
	if o.help || (len(o.args) == 0 && o.export == "") {
		fmt.Fprint(stdout, helpIndex(helpCatalogFromUsage(), false)) // the short index; si help all is the full reference
		if o.help {
			return exitOK
		}
		return exitUsage // no command given
	}
	if o.export != "" {
		return export(o, stdout, stderr)
	}
	cmd, rest := o.args[0], pinned.JoinTarget(o.args[1:])
	if o.pretty && cmd != "help" {
		return usageErr(stderr, "--pretty is for si help")
	}
	if code, bad := setView(cmd, rest, o, stderr); bad {
		return code
	}
	switch cmd {
	case "help":
		return runHelp(rest, o, stdout, stderr)
	case "version":
		printVersion(stdout, o.verbose)
		return exitOK
	case "report":
		u := brand.IssueURL(o.feature, version, "CLI", brand.OS())
		fmt.Fprintln(stdout, u)
		if o.open {
			openBrowser(u)
		}
		return exitOK
	case "rules":
		fmt.Fprint(stdout, docs.Rules)
		return exitOK
	case "theme", "themes":
		return themeCmd(rest, o, stdout, stderr)
	case "play":
		if len(rest) != 1 {
			if len(o.remote.roles) > 0 {
				return usageErr(stderr, "play needs one <dir|file.md> (pick remote roles with --remote=tp,draw, no space)")
			}
			return usageErr(stderr, "play needs one <dir|file.md>")
		}
		src, code := deckTarget(rest[0], o, stderr)
		if src == "" {
			return code
		}
		return play(src, o, stdout, stderr)
	case "serve":
		if len(rest) != 1 {
			return usageErr(stderr, "serve needs one <dir|file.md>")
		}
		if len(o.remote.roles) > 0 {
			return usageErr(stderr, "--remote is for si play (the presenter); si serve has no teleprompter remote")
		}
		o.serveMode = true
		src, code := deckTarget(rest[0], o, stderr)
		if src == "" {
			return code
		}
		return play(src, o, stdout, stderr)
	case "doctor":
		return doctor(stdout)
	case "rehearse":
		if len(rest) != 1 {
			return usageErr(stderr, "rehearse needs one <file.md> (and a recording: the teleprompter's Record button in si play)")
		}
		return rehearse(rest[0], o, stdout, stderr)
	case "check":
		if len(rest) != 1 {
			return usageErr(stderr, "check needs one <dir|file.md>")
		}
		if strings.HasSuffix(strings.ToLower(rest[0]), ".css") {
			return checkThemeFile(rest[0], stdout, stderr)
		}
		dir := rest[0]
		if st, err := os.Stat(dir); err == nil && !st.IsDir() {
			dir = filepath.Dir(dir)
		}
		cfg := config.Load(o.conf, filepath.Join(dir, "si.conf"))
		for _, w := range cfg.Warnings { // an API key in a project si.conf, a typo: file and line
			fmt.Fprintf(stderr, "warning: %s\n", w)
		}
		b := cfg.Budget
		if o.budget && b.Page == 0 {
			b.Page = defaultBudget.Page
		}
		if o.budget && b.ThreeD == 0 {
			b.ThreeD = defaultBudget.ThreeD
		}
		if st := cfg.Structure; st != nil && dir == rest[0] && !deck.IsGuideDir(dir) {
			return checkStructured(dir, st, b, stdout, stderr)
		}
		return check(rest[0], b, stdout, stderr)
	case "new":
		if len(rest) != 1 {
			return usageErr(stderr, "new needs a <name>")
		}
		if o.siteKind != "" { // --kind resume alone means a website of that kind
			switch strings.ToLower(o.kind) {
			case "", "site", "website":
				o.kind = o.siteKind
			default:
				return usageErr(stderr, "--kind goes with --type website")
			}
		}
		if o.template != "" { // a deck with the shape of a talk, a lesson, a demo, a workshop or a pitch
			t := strings.ToLower(o.template)
			if !slices.Contains(studio.Templates, t) {
				return usageErr(stderr, fmt.Sprintf("--template %s: use %s", o.template, strings.Join(studio.Templates, ", ")))
			}
			if o.kind != "" && o.kind != "deck" {
				return usageErr(stderr, "--template makes a deck; leave out --type")
			}
			return newStarter(rest[0], "template:"+t, stdout, stderr)
		}
		if o.kind != "" {
			return newStarter(rest[0], o.kind, stdout, stderr)
		}
		if o.structure || hasStructure(rest[0]) { // the project's folders, sources in its markdown folder
			return newStructured(rest[0], stdout, stderr)
		}
		return scaffold(rest[0], stdout, stderr)
	case "fix":
		if len(rest) < 1 {
			return usageErr(stderr, "fix needs a <dir|file.md>")
		}
		return fixComponents(rest, o.write, stdout, stderr)
	case "new-canvas":
		if len(rest) != 1 {
			return usageErr(stderr, "new-canvas needs a <name>")
		}
		return scaffoldCanvas(rest[0], stdout, stderr)
	case "migrate":
		if len(rest) != 1 {
			return usageErr(stderr, "migrate needs one <dir|file> to migrate")
		}
		return runMigrate(rest[0], o, stdout, stderr)
	case "manual":
		return runManual(o, stdout, stderr)
	case "selfupdate":
		return selfUpdate(stdout, stderr)
	case "selfinstall":
		return selfInstall(rest, o, os.Stdin, stdout, stderr)
	case "mindmap":
		return runMindmap(rest, o, stdout, stderr)
	case "diagram":
		return runDiagram(rest, o, stdout, stderr)
	case "publish":
		return runPublish(rest, o, stdout, stderr)
	case "skilljar":
		return runSkilljar(rest, o, stdout, stderr)
	case "qr":
		return runQR(rest, o, stdout, stderr)
	case "task", "tasks":
		return runTask(rest, o, stdout, stderr)
	case "flashcard", "flashcards", "cards":
		return runFlashcard(rest, o, stdout, stderr)
	case "view":
		if len(rest) != 1 {
			return usageErr(stderr, "view needs one file: si view <file.md|file.adoc|any file>")
		}
		return runView(rest[0], o, stdout, stderr)
	case "ca":
		return runCA(rest, stdout, stderr)
	case "mcp":
		return runMCP(rest, stdout, stderr)
	case "code":
		if len(rest) != 1 {
			return usageErr(stderr, "code needs one <file.md> with code windows (--png, --svg, --gif, --mp4)")
		}
		return runCode(rest[0], o, stdout, stderr)
	case "build":
		if len(rest) != 1 {
			return usageErr(stderr, "build needs one <dir|file.md>")
		}
		src, code := deckTarget(rest[0], o, stderr)
		if src == "" {
			return code
		}
		return buildAndVoice(src, o, stdout, stderr)
	case "health":
		return health(rest, stdout, stderr)
	case "lab":
		return runLab(rest, o, stdout, stderr)
	case "ops":
		return runOps(rest, o, stdout, stderr)
	case "dist":
		if len(rest) != 1 {
			return usageErr(stderr, "dist needs one <dir|file.md>")
		}
		src, code := deckTarget(rest[0], o, stderr)
		if src == "" {
			return code
		}
		return dist(src, o, stdout, stderr)
	}
	if len(o.args) != 1 {
		return usageErr(stderr, fmt.Sprintf("unknown command %q", cmd))
	}
	if _, err := os.Stat(cmd); err != nil {
		return usageErr(stderr, fmt.Sprintf("unknown command or missing path %q", cmd))
	}
	return buildAndVoice(cmd, o, stdout, stderr)
}

// usageErr says what was wrong and where help is, not the whole reference
// (si help all prints that).
func usageErr(stderr io.Writer, msg string) int {
	fmt.Fprintf(stderr, "si: %s\n", msg)
	if hint := usageHint(msg); hint != "" {
		fmt.Fprintf(stderr, "    %s\n", hint)
	}
	fmt.Fprintln(stderr, "    si help shows the topics, si help <topic> one of them (si help build, si help publish)")
	return exitUsage
}

func build(src string, o *options, stdout, stderr io.Writer) int {
	if o.audio {
		g, ok := guideAt(src)
		if !ok || !g.IsBook() {
			return usageErr(stderr, "--audio requires a book folder (type: book in _nav.md)")
		}
	}
	if len(o.chapters) > 0 || o.splitChapters {
		g, ok := guideAt(src)
		if !ok || !g.IsBook() || (!o.pdf && !o.audio) || (len(o.chapters) > 0 && o.splitChapters) {
			return usageErr(stderr, "--chapters and --split-chapters require a book with --pdf or --audio and cannot be combined")
		}
	}
	if videdit.Is(src) { // a video edit (type: video): the edited video, not a page
		return buildVideo(src, o, stdout, stderr)
	}
	render.MakePoster = ffmpegPoster // a video without a still gets its first frame
	if st := projectStructure(src, o); st != nil {
		return buildStructured(src, st, o, stdout, stderr)
	}
	if root := enclosingProject(src, o); root != "" { // a page or guide of a mapped project: the project, so every link holds
		fmt.Fprintf(stdout, "si: %s is part of the project %s (its si.conf has a structure: map): building the project\n", src, root)
		return buildStructured(root, projectStructure(root, o), o, stdout, stderr)
	}
	if g, ok := guideAt(src); ok {
		out := o.output
		if out == "" {
			out = "html"
		}
		css, err := render.LoadCSS(o.css)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitUsage
		}
		cfg := config.Load(o.conf, filepath.Join(src, "si.conf"))
		pr, t0 := printer(stdout, stderr), time.Now()
		if pr != nil {
			pr.Header("📦", "si build", shown(src)+" → "+shown(out))
		}
		_, ok := buildGuide(g, out, o, css, cfg, stdout, stderr)
		if pr != nil {
			size, n := treeSize(out)
			st := map[bool]ui.Status{true: ui.OK, false: ui.Fail}[ok]
			pr.Output(st, guideKindOf(g), fmt.Sprintf("%s/ %d pages", filepath.Base(out), n), size, time.Since(t0))
			pr.Break()
			summary(pr, ok, 1, size, time.Since(t0), filepath.Join(out, "index.html"))
		}
		if !ok {
			if pr == nil {
				fmt.Fprintln(stderr, "si: FAIL")
			}
			return exitProblems
		}
		return exitOK
	}
	if f, ok := stderr.(*os.File); ok && ui.Terminal(stderr) && o.bar == nil { // a progress bar on the terminal, wiped before any line
		o.bar = &buildBar{f: f}
		defer func() { o.bar.clear(); o.bar = nil }()
		stdout, stderr = o.bar.wrap(stdout), o.bar.wrap(stderr)
	}
	files, err := deck.List(src)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	guides := subGuides(src)
	for _, d := range o.srcDirs { // a project structure's other folders of sources
		more, _ := deck.List(d)
		files = append(files, more...)
		guides = append(guides, subGuides(d)...)
	}
	if len(files) == 0 && len(guides) == 0 {
		fmt.Fprintf(stderr, "si: no decks (*.md) in %s\n", src)
		return exitProblems
	}
	out := o.output
	if out == "" {
		out = "html"
	}
	css, err := render.LoadCSS(o.css)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitUsage
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	dir := src
	if fi, err := os.Stat(src); err == nil && !fi.IsDir() {
		dir = filepath.Dir(src)
	}
	cfg := config.Load(o.conf, filepath.Join(dir, "si.conf"))
	o.letter = cfg.BookPaper == "letter"
	for _, w := range cfg.Warnings {
		fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	rec := loadBuildRecord(out) // what the last build made from what: unchanged slow work is kept
	if o.force {
		rec.Units = map[string]unitRecord{}
	}
	defer rec.save(out)
	global := globalKey(o, []string{o.conf, filepath.Join(dir, "si.conf")}, css)
	failed, sharedDone := false, false
	pr, began, total := printer(stdout, stderr), time.Now(), int64(0) // pr nil: the plain lines
	if pr != nil {
		pr.Header("📦", "si build", shown(src)+" → "+shown(out))
	}
	chrome := ""
	if o.narration != "" {
		o.mp4 = true // a narration is for the video
	}
	if o.pdf || o.svg || o.png || o.mp4 || o.gif || o.handout != "" {
		if chrome = findChrome(); chrome == "" {
			fmt.Fprintf(stderr, "si: %s\n    (writing the HTML now)\n", tools.Need("chrome", "--pdf, --svg, --png, --mp4 and --handout"))
		}
	}
	var entries []render.IndexEntry
	indexTheme := o.theme // the index page follows --theme; else the first deck's theme
	decks := make([]*deck.Deck, len(files))
	var labs []int            // labs in name order, linked prev/next
	var forCards []*deck.Deck // --for: the cards made from a CSV file
	for i, f := range files {
		if videdit.Is(f) {
			if pr != nil {
				pr.Item(ui.Info, "skipped", filepath.Base(f), "a video edit: si build "+filepath.Base(f))
			} else {
				fmt.Fprintf(stdout, "  %-28s skipped (a video edit: si build %s)\n", filepath.Base(f), filepath.Base(f))
			}
			continue
		}
		d, err := deck.Parse(f)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			failed = true
			continue
		}
		if o.noInstructor && d.IsDemo() {
			if pr != nil {
				pr.Item(ui.Info, "skipped", d.Name+".html", "instructor demo; --no-instructor")
			} else {
				fmt.Fprintf(stdout, "  %-28s skipped (instructor demo; --no-instructor)\n", d.Name+".html")
			}
			continue
		}
		if o.forCSV != "" && d.IsGreeting() { // a card per row of the CSV file
			vs, err := greetingVariants(d, o.forCSV)
			if err != nil {
				fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
				failed = true
				continue
			}
			forCards = append(forCards, vs...)
			continue
		}
		decks[i] = d
		if d.IsLab() {
			labs = append(labs, i)
		}
	}
	if o.forCSV != "" && len(forCards) == 0 && !failed {
		fmt.Fprintf(stderr, "si: --for %s: no greeting card (type: greeting) to make\n", o.forCSV)
		failed = true
	}
	decks = append(decks, forCards...)
	// find (/) offers the other pages of this build, plus .html already in out
	pages := render.Pages(decks, true, chrome != "", out, cfg)
	units := len(guides)
	for _, d := range decks {
		if d != nil {
			units++
		}
	}
	unitN := 0
	for i, d := range decks {
		if d == nil {
			continue
		}
		unitN++
		o.bar.show(unitN, units, d.Name)
		t0 := time.Now()
		if indexTheme == "" && d.Meta.Theme != "" {
			indexTheme = indexThemeOf(d.Meta.Theme, d.Path)
		}
		mode := render.MediaInline
		if o.noInline {
			mode = render.MediaCopy
		}
		ro := render.Options{UserCSS: css, Media: mode, Theme: o.theme, Config: cfg, Pages: pages, SharedAssets: o.share || o.noInline}
		for k, j := range labs {
			if j == i {
				if k > 0 {
					ro.Prev = render.DocLink{Href: decks[labs[k-1]].Name + ".html", Title: decks[labs[k-1]].Title()}
				}
				if k < len(labs)-1 {
					ro.Next = render.DocLink{Href: decks[labs[k+1]].Name + ".html", Title: decks[labs[k+1]].Title()}
				}
			}
		}
		if o.autoplay != "" && !d.IsDoc() { // the voice of auto-play, beside the page or in it
			if ff := tools.Find("ffmpeg"); ff == "" {
				fmt.Fprintf(stderr, "  warning: %s: %s\n    (the page speaks with the browser's voice)\n", d.Name, tools.Need("ffmpeg", "--autoplay"))
			} else if audio, err := voiceForBuild(d, cfg, o.voice, &webdemo.Synth{FFmpeg: ff, Cache: webdemo.VoiceCache(), Log: stderr}, ff, out, o.autoplay == "inline", stdout, stderr); err != nil {
				fmt.Fprintf(stderr, "  warning: %s: --autoplay: %v\n    (the page speaks with the browser's voice)\n", d.Name, err)
			} else {
				ro.VoiceAudio = audio
			}
		}
		res := render.Deck(d, ro)
		failed = failed || len(res.Problems) > 0
		if pr != nil {
			problems(pr, ui.Fail, res.Problems)
			problems(pr, ui.Warn, res.Warnings)
		} else {
			for _, p := range res.Problems {
				fmt.Fprintf(stderr, "  error: %s\n", p)
			}
			for _, w := range res.Warnings {
				fmt.Fprintf(stderr, "  warning: %s\n", w)
			}
		}
		for _, m := range res.Media {
			if err := copyFile(m.Src, filepath.Join(out, filepath.FromSlash(m.Rel))); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				failed = true
			}
			o.collect.media(filepath.Join(out, filepath.FromSlash(m.Rel)))
		}
		o.collect.canvas(res.CanvasFiles)
		if render.UsesShared(res.HTML) && !sharedDone {
			if err := render.WriteShared(out); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				failed = true
			}
			sharedDone = true
		}
		dest := filepath.Join(out, d.Name+".html")
		if err := writeIfChanged(dest, res.HTML); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			failed = true
			continue
		}
		entry := render.Entry(d)
		if pr != nil {
			st := ui.OK
			if len(res.Problems) > 0 {
				st = ui.Fail
			}
			total += int64(len(res.HTML))
			pr.Output(st, kindOf(d), d.Name+".html", int64(len(res.HTML)), time.Since(t0))
		} else if d.IsDoc() {
			fmt.Fprintf(stdout, "  %-28s %s  %s  %4d KB\n", d.Name+".html", d.Meta.Type, entry.SizeLabel(), len(res.HTML)/1024)
		} else {
			fmt.Fprintf(stdout, "  %-28s %3d slides  %5s min  %3d steps  %2d canvases  %4d KB\n",
				d.Name+".html", len(d.Slides), strconv.FormatFloat(d.Minutes(), 'f', -1, 64), res.Steps, res.Canvases, len(res.HTML)/1024)
		}
		ekey := pageExportKey(global, d, out)
		if u, fresh := rec.fresh(out, d.Name, ekey); fresh && u.Entry != nil && chrome != "" {
			entry.PDF, entry.Handout = u.Entry.PDF, u.Entry.Handout // unchanged: its PDF, video and pictures are kept
			fmt.Fprintf(stdout, "  %-28s (unchanged: kept its exports; --force to make them again)\n", "")
		} else {
			if chrome != "" && d.IsMindmap() { // mind maps: every map as SVG / PNG, the PDF one page per map
				if d.Meta.MapView == "3d" { // the 3D view as a picture; SVG stays 2D (3D is raster only)
					if o.svg {
						if _, err := exportMindmap(chrome, dest, out, d.Name, true, false, false, o.scale, stdout); err != nil {
							fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
							failed = true
						}
						fmt.Fprintln(stdout, "  (no SVG of the 3D view: 3D is raster only; the .svg files draw the 2D map, --png and --pdf picture the 3D view)")
					}
					if o.png || o.pdf {
						if rel, err := exportMindmap3D(chrome, dest, out, d.Name, o.png, o.pdf, o.scale, stdout); err != nil {
							fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
							failed = true
						} else if rel != "" {
							entry.PDF = rel
						}
					}
				} else if rel, err := exportMindmap(chrome, dest, out, d.Name, o.svg, o.png, o.pdf, o.scale, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
					failed = true
				} else if rel != "" {
					entry.PDF = rel
				}
				if o.mp4 {
					mp4 := func() error { return exportMindmapMP4(chrome, dest, out, d.Name, o.scale, stdout) }
					if d.Meta.MapView == "3d" {
						mp4 = func() error { return exportMindmap3DMP4(chrome, dest, out, d.Name, stdout) }
						if !o.dissolve {
							mp4 = func() error {
								n, err := exportMindmap3DMotion(chrome, dest, out, d.Name)
								if err != nil {
									fmt.Fprintf(stderr, "si: %s: filming the motion failed (%v); falling back to --dissolve\n", d.Name, err)
									return exportMindmap3DMP4(chrome, dest, out, d.Name, stdout)
								}
								fmt.Fprintf(stdout, "  %-28s (mp4, 3D Play in motion, %d views, %d KB)\n", d.Name+".mp4", n, fileKB(filepath.Join(out, d.Name+".mp4")))
								return nil
							}
						}
					}
					if err := mp4(); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						failed = true
					}
				}
			}
			if chrome != "" && (o.png || o.svg) && !d.IsMindmap() && !d.IsTimeline() && !d.IsInfographic() && hasCharts(res.HTML) { // every ```chart as pictures
				if err := exportCharts(chrome, dest, out, d.Name, d.Meta.Fonts, o.png, o.svg, d.IsDoc(), o.scale, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: charts: %v\n", d.Name, err)
					failed = true
				}
			}
			if chrome != "" && (o.png || o.svg) && !d.IsMindmap() && !d.IsTimeline() && !d.IsInfographic() && hasScenes(res.HTML) { // every ```scene, a picture per step
				if err := exportPictures("scene", chrome, dest, out, d.Name, d.Meta.Fonts, o.png, o.svg, d.IsDoc(), o.scale, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: scenes: %v\n", d.Name, err)
					failed = true
				}
			}
			if chrome != "" && (o.png || o.svg) && !d.IsMindmap() && !d.IsTimeline() && !d.IsInfographic() && hasDiagrams(res.HTML) { // every delivery diagram, a picture per step
				if err := exportPictures("diagram", chrome, dest, out, d.Name, d.Meta.Fonts, o.png, o.svg, d.IsDoc(), o.scale, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: diagrams: %v\n", d.Name, err)
					failed = true
				}
			}
			if chrome != "" && d.IsDiagram() && (o.png || o.pdf || o.qrJPG || o.svg || o.gif || o.mp4) { // the page's frame: PNG, JPG, one-page PDF, SVG, GIF, MP4
				if rel, err := exportDiagramPage(chrome, d, dest, out, o, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
					failed = true
				} else if rel != "" {
					entry.PDF = rel
				}
			}
			if chrome != "" && o.svg && (d.IsTimeline() || d.IsInfographic()) { // the frame as a vector picture
				if err := exportFrameSVG(chrome, dest, out, d, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
					failed = true
				}
			}
			if chrome != "" && d.IsTimeline() { // a timeline as one picture; a poster's PDF is the printed page
				if o.png {
					if err := exportTimeline(chrome, dest, out, d, o.scale, stdout); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						failed = true
					}
				}
				if o.pdf && !d.IsDoc() { // landscape: paged PDF + the compact one-page PDF
					if rel, err := exportTimelinePDF(chrome, dest, out, d, stdout); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						failed = true
					} else {
						entry.PDF = rel
					}
				}
				if o.pdf && d.IsDoc() {
					rel := filepath.Join("pdfs", d.Name+".pdf")
					if err := os.MkdirAll(filepath.Join(out, "pdfs"), 0o755); err == nil && pagePDF(chrome, dest, filepath.Join(out, rel), "") == nil {
						entry.PDF = filepath.ToSlash(rel)
						fmt.Fprintf(stdout, "  %-28s (pdf)\n", rel)
					} else {
						fmt.Fprintf(stderr, "si: pdf %s failed\n", d.Name)
						failed = true
					}
				}
			}
			if chrome != "" && d.IsGreeting() && (o.png || o.gif || o.mp4) { // the card's front and inside as pictures; a film of it opening
				if err := exportGreeting(chrome, dest, out, d, o, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
					failed = true
				}
			}
			if chrome != "" && o.mp4 && d.Meta.Type == "flashcard" { // a reel: each card's front, its turn, its back
				if err := filmCards(chrome, d, out, o, stdout); err != nil {
					fmt.Fprintf(stderr, "si: %s: mp4: %v\n", d.Name, err)
					failed = true
				}
			}
			if chrome != "" && o.mp4 && !d.IsDoc() && !d.IsInfographic() { // the deck as a video: every slide and build step
				var nar *narration
				if o.narration != "" {
					if dir := findRecording(o.narration, d.Path); dir == "" {
						fmt.Fprintf(stderr, "si: %s: no recording for --narration %s (record one with the teleprompter's Record button in si play)\n", d.Name, o.narration)
					} else if nar, err = loadNarration(dir); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						nar = nil
					} else if nar.changed(d.Path) {
						fmt.Fprintf(stderr, "si: %s: the deck changed since %s was recorded; views it never showed get the usual time\n", d.Name, filepath.Base(dir))
					}
				} else if o.voice != "" { // the deck's own Notes:, voiced, pace and narrate it
					if nar, err = narrateFromNotes(d, dest, cfg, o.voice, o.dwell, stderr); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						failed = true
						nar = nil
					} else {
						defer os.Remove(nar.audio)
					}
				}
				err := fmt.Errorf("dissolve")
				if !o.dissolve {
					page, _ := os.ReadFile(dest)
					info := &deckInfo{name: d.Name, steps: slideSteps(string(page)), anim: igSlideSeconds(string(page)), minutes: func(i int) float64 {
						if i < len(d.Slides) {
							return d.Slides[i].Minutes
						}
						return 0
					}, morph: func(i int) float64 {
						if i >= len(d.Slides) || (d.Slides[i].Transition != "morph" && (d.Slides[i].Transition != "" || d.Meta.Transition != "morph")) {
							return 0
						}
						return morphSeconds(d.Slides[i].MorphDuration)
					}}
					info.slides = d.Slides
					info.w, info.h = filmSize(o, d.Meta.Aspect)
					var n int
					film, stop := dest, func() {}
					if hasActs(d) { // [TERM …] / [BROWSER …] in Notes: filmed on si play's own page
						var perr error
						if film, stop, perr = playForFilm(d.Path, o, stdout); perr != nil {
							film, stop = dest, func() {}
							fmt.Fprintf(stderr, "si: %s: %v; the [TERM …] / [BROWSER …] cues are not filmed\n", d.Name, perr)
						}
					}
					n, err = exportDeckMotion(chrome, film, out, info, o.dwell, nar)
					stop()
					if err == nil {
						fmt.Fprintf(stdout, "  %-28s (mp4, in motion, %d views, %d KB)\n", d.Name+".mp4", n, fileKB(filepath.Join(out, d.Name+".mp4")))
					} else {
						fmt.Fprintf(stderr, "si: %s: filming the motion failed (%v); falling back to --dissolve\n", d.Name, err)
					}
				}
				if err != nil {
					if hasActs(d) { // stills: no drawer, no window, nothing typed
						fmt.Fprintf(stderr, "si: %s: %s\n", d.Name, dissolveActsNote)
					}
					fw, fh := filmSize(o, d.Meta.Aspect)
					if err := exportDeckMP4(chrome, dest, out, d, fw, fh, o.dwell, nar, stdout); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						failed = true
						nar = nil
					}
				}
				if _, err := os.Stat(filepath.Join(out, d.Name+".mp4")); err == nil { // its still: the first slide
					fw, fh := filmSize(o, d.Meta.Aspect)
					if err := deckPoster(chrome, dest, filepath.Join(out, d.Name+".mp4"), filepath.Join(out, d.Name+".poster.jpg"), fw, fh); err != nil {
						fmt.Fprintf(stderr, "si: %s: poster: %v\n", d.Name, err)
					} else {
						fmt.Fprintf(stdout, "  %-28s (poster, the first slide)\n", d.Name+".poster.jpg")
					}
				}
				if nar != nil {
					if err := muxAudio(filepath.Join(out, d.Name+".mp4"), nar.audio, stderr); err != nil {
						fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
						failed = true
					} else {
						fmt.Fprintf(stdout, "  %-28s (narrated from %s)\n", d.Name+".mp4", filepath.Base(nar.dir))
						if len(nar.cues) > 0 { // captions from the same script and timing
							if err := os.WriteFile(filepath.Join(out, d.Name+".vtt"), []byte(webdemo.VTT(nar.cues)), 0o644); err != nil {
								fmt.Fprintf(stderr, "si: %v\n", err)
								failed = true
							} else {
								fmt.Fprintf(stdout, "  %-28s (captions)\n", d.Name+".vtt")
							}
							if capsOn, capsStyle, _ := strings.Cut(d.Meta.Captions, "·"); strings.TrimSpace(capsOn) == "words" {
								w, h := filmSize(o, d.Meta.Aspect)
								if err := reelCaptions(chrome, filepath.Join(out, d.Name+".mp4"), w, h, strings.TrimSpace(capsStyle) == "bar", nar.cues); err != nil {
									fmt.Fprintf(stderr, "si: %s: captions: %v\n", d.Name, err)
									failed = true
								} else {
									fmt.Fprintf(stdout, "  %-28s (captions on the picture, a word at a time)\n", d.Name+".mp4")
								}
							}
						}
						if d.Meta.Music != "" {
							if err := addDeckMusic(d, filepath.Join(out, d.Name+".mp4"), nar.seconds, stdout); err != nil {
								fmt.Fprintf(stderr, "si: %s: music: %v\n", d.Name, err)
								failed = true
							}
						}
					}
				}
			}
			if o.wantsExport() {
				if exportable(d) {
					if !exportDocs(bookexport.FromDeck(d, cfg), out, d.Name, d.Meta.Theme, o, stdout, stderr) {
						failed = true
					}
				} else if len(files) == 1 {
					fmt.Fprintf(stderr, "si: %s: --md, --docx, --rtf and --epub export books, guides and articles, and architecture pages (this is a %s)\n", d.Name, d.Meta.Type)
					failed = true
				}
			}
			if chrome != "" && d.IsInfographic() && (o.png || o.pdf || o.gif || o.mp4) { // the slide or the poster as a picture and a one-page PDF; animated: GIF, MP4
				if rel, err := exportInfographicAll(chrome, d, ro, dest, out, o, stdout, stderr); err != nil {
					fmt.Fprintf(stderr, "si: %s: %v\n", d.Name, err)
					failed = true
				} else if rel != "" {
					entry.PDF = rel
				}
			}
			if chrome != "" && o.pdf && printsAsSlides(d) { // decks and document kinds with their own print CSS
				rel := filepath.Join("pdfs", d.Name+".pdf") // a pdfs/ folder beside the decks; linked from the index tiles
				pdf := filepath.Join(out, rel)
				if err := os.MkdirAll(filepath.Dir(pdf), 0o755); err != nil {
					fmt.Fprintf(stderr, "si: %v\n", err)
					failed = true
				} else if err := pagePDF(chrome, dest, pdf, map[bool]string{true: "?si-fold"}[o.pdfFold && d.IsGreeting()]); err != nil {
					fmt.Fprintf(stderr, "si: pdf %s: %v\n", d.Name, err)
					failed = true
				} else {
					entry.PDF = filepath.ToSlash(rel)
					fmt.Fprintf(stdout, "  %-28s (pdf)\n", rel)
				}
			}
			if chrome != "" && o.pdf && (!o.staged || o.userPDF) && entry.PDF == "" && printsAsDoc(d) { // an article, a lab, a page: A4, as a book's chapters print (#48)
				rel := filepath.Join("pdfs", d.Name+".pdf")
				if err := os.MkdirAll(filepath.Join(out, "pdfs"), 0o755); err != nil {
					fmt.Fprintf(stderr, "si: %v\n", err)
					failed = true
				} else if err := docPDF(chrome, dest, filepath.Join(out, rel), o.letter); err != nil {
					fmt.Fprintf(stderr, "si: pdf %s: %v\n", d.Name, err)
					failed = true
				} else {
					entry.PDF = filepath.ToSlash(rel)
					fmt.Fprintf(stdout, "  %-28s (pdf)\n", rel)
				}
			} else if chrome != "" && o.pdf && !o.staged && entry.PDF == "" && !d.IsMindmap() && !d.IsDiagram() && !d.IsTimeline() && !d.IsInfographic() {
				fmt.Fprintf(stdout, "  %-28s skipped (pdf: a %s has no PDF)\n", d.Name, d.Meta.Type)
			}
			if chrome != "" && o.handout != "" && !d.IsDoc() {
				mode := string(o.handout)
				if mode == "deck" {
					mode = d.Meta.Handout
				}
				if m := handoutMode(mode); m != "" {
					mode = m
				} else {
					if mode != "" {
						fmt.Fprintf(stderr, "si: %s: handout: %q is not slides, lines, points or notes; using slides\n", d.Name, mode)
					}
					mode = "slides"
				}
				rel := filepath.Join("handouts", d.Name+".pdf")
				pdf := filepath.Join(out, rel)
				paper := "a4"
				if cfg != nil && cfg.HandoutPaper != "" {
					paper = cfg.HandoutPaper
				}
				if err := os.MkdirAll(filepath.Dir(pdf), 0o755); err != nil {
					fmt.Fprintf(stderr, "si: %v\n", err)
					failed = true
				} else if err := pagePDF(chrome, dest, pdf, "?si-handout="+mode+"&si-paper="+paper); err != nil {
					fmt.Fprintf(stderr, "si: handout %s: %v\n", d.Name, err)
					failed = true
				} else {
					entry.Handout = filepath.ToSlash(rel)
					fmt.Fprintf(stdout, "  %-28s (handout, %s)\n", rel, mode)
				}
			}
		}
		outs := []string{d.Name + ".html"}
		for _, f := range []string{entry.PDF, entry.Handout} {
			if f != "" {
				outs = append(outs, f)
			}
		}
		e := entry
		rec.Units[d.Name] = unitRecord{Key: ekey, Outputs: outs, Entry: &e}
		entries = append(entries, entry)
	}
	for _, g := range guides { // a guide folder becomes one tile, built into out/<folder>/
		sub := filepath.Base(g.Dir)
		unitN++
		o.bar.show(unitN, units, sub+"/")
		t0 := time.Now()
		gkey, home, ok := guideKey(global, g.Dir, out), "", true
		if u, fresh := rec.fresh(out, "guide:"+sub, gkey); fresh && u.Home != "" {
			home = u.Home // nothing in the folder changed: the last build stands
			if pr == nil {
				fmt.Fprintf(stdout, "  %-40s unchanged\n", sub+"/")
			}
		} else {
			home, ok = buildGuide(g, filepath.Join(out, sub), o, css, cfg, stdout, stderr)
			if ok && home != "" { // the key after the build: filming writes videos into the folder
				rec.Units["guide:"+sub] = unitRecord{Key: guideKey(global, g.Dir, out), Outputs: []string{sub + "/" + home}, Home: home}
			}
		}
		if !ok {
			failed = true
		}
		if pr != nil {
			size, n := treeSize(filepath.Join(out, sub))
			total += size
			pr.Output(map[bool]ui.Status{true: ui.OK, false: ui.Fail}[ok], guideKindOf(g), fmt.Sprintf("%s/ %d pages", sub, n), size, time.Since(t0))
		}
		if home == "" {
			continue
		}
		if indexTheme == "" && g.Meta.Theme != "" {
			indexTheme = indexThemeOf(g.Meta.Theme, filepath.Join(g.Dir, "_nav.md"))
		}
		entries = append(entries, render.IndexEntry{Href: sub + "/" + home, Title: g.Meta.Title, Subtitle: g.Meta.Description,
			Lab: true, Kind: guideKindOf(g), Sections: len(g.Pages), Version: firstOf(g.Meta.Edition, g.Meta.Version), Status: g.Meta.Status})
	}
	title := filepath.Base(filepath.Clean(src))
	if st, err := os.Stat(src); err == nil && !st.IsDir() {
		title = filepath.Base(filepath.Dir(src))
	}
	if o.title != "" {
		title = o.title // --title / --site overrides the index title + heading
	}
	if indexTheme == "" && cfg != nil {
		indexTheme = cfg.Theme
	}
	if st, err := os.Stat(src); err == nil && !st.IsDir() { // one file: the pages an earlier build listed stay in the index
		entries = mergeIndex(out, entries)
	}
	if err := os.WriteFile(filepath.Join(out, "index.html"), render.Index(title, entries, render.Options{UserCSS: css, Theme: indexTheme}), 0o644); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if o.zip && !failed { // the whole output folder, one file to hand on: <name>.zip beside it
		name := strings.TrimSuffix(filepath.Base(absOr(src)), ".md")
		if zp, err := zipDir(out, filepath.Join(filepath.Dir(filepath.Clean(out)), name+".zip")); err != nil {
			fmt.Fprintf(stderr, "si: --zip: %v\n", err)
			failed = true
		} else {
			fmt.Fprintf(stdout, "  %-40s (zip, %d KB)\n", filepath.ToSlash(zp), fileKB(zp))
		}
	}
	if pr != nil {
		pr.Break()
		summary(pr, !failed, len(entries), total, time.Since(began), filepath.Join(out, "index.html"))
		if failed {
			return exitProblems
		}
		return exitOK
	}
	fmt.Fprintf(stdout, "si: %d deck(s) from %s -> %s\n", len(entries), src, out)
	if failed {
		fmt.Fprintln(stderr, "si: FAIL")
		return exitProblems
	}
	return exitOK
}

// defaultBudget is si check --budget without budget.* in si.conf: 1 MB for a
// page, 1.5 MB for one that draws a 3D map (three.js inlined).
var defaultBudget = config.Budget{Page: 1024, ThreeD: 1536}

// overBudget is the problem of a page bigger than its budget, or "".
func overBudget(html []byte, b config.Budget) string {
	limit, key := b.Page, "budget.page"
	if bytes.Contains(html, []byte(`data-view="3d"`)) && b.ThreeD > 0 {
		limit, key = b.ThreeD, "budget.3d"
	}
	if kb := len(html) / 1024; limit > 0 && kb > limit {
		return fmt.Sprintf("the built page is %d KB, over its budget of %d KB (%s in si.conf; --no-inline-media or smaller pictures help)", kb, limit, key)
	}
	return ""
}

func check(src string, budget config.Budget, stdout, stderr io.Writer) int {
	pr := printer(stdout, stderr) // nil: the plain lines
	if pr != nil {
		pr.Begin("si check", shown(src))
	}
	if g, ok := guideAt(src); ok {
		return checkGuides([]*deck.Guide{g}, 0, 0, 0, nil, stdout, stderr)
	}
	files, err := deck.List(src)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	guides := subGuides(src)
	if len(guides) > 0 && len(files) == 0 {
		return checkGuides(guides, 0, 0, 0, nil, stdout, stderr)
	}
	if strings.EqualFold(filepath.Ext(src), ".json") { // a web demo script in its JSON form
		return checkWebDemo(src, stdout, stderr)
	}
	n, warned := 0, 0
	seen := map[string]bool{} // a project's si.conf warnings come with every page: once
	for _, f := range files {
		if videdit.Is(f) { // a video edit: its lines, files, times and places
			n += checkVideo(f, stdout, stderr)
			continue
		}
		d, err := deck.Parse(f)
		if err != nil {
			if pr != nil {
				pr.Problem(ui.Fail, shown(f), 0, err.Error())
			} else {
				fmt.Fprintf(stderr, "si: %v\n", err)
			}
			n++
			continue
		}
		if d.IsDemo() && d.Meta.App != "" {
			n += webDemoProblems(f, stderr)
		}
		for _, p := range stageProblems(f, d) { // a deck's setup:, start:, stop:, cleanup: and their pins
			if pr != nil {
				pr.Problem(ui.Fail, shown(p.File), p.Line, p.Msg)
			} else {
				fmt.Fprintln(stderr, p)
			}
			n++
		}
		res := render.Deck(d, render.Options{})
		res.Warnings = once(seen, res.Warnings)
		n += len(res.Problems)
		timelineCheck(f, d, stdout)
		msg := overBudget(res.HTML, budget)
		if msg != "" {
			n++
		}
		warned += len(res.Warnings)
		if pr != nil {
			problems(pr, ui.Fail, res.Problems)
			if msg != "" {
				pr.Problem(ui.Fail, shown(f), 0, msg)
			}
			problems(pr, ui.Warn, res.Warnings)
			continue
		}
		for _, p := range res.Problems {
			fmt.Fprintf(stderr, "%s\n", p)
		}
		if msg != "" {
			fmt.Fprintf(stderr, "%s: %s\n", f, msg)
		}
		for _, w := range res.Warnings {
			fmt.Fprintf(stderr, "warning: %s\n", w)
		}
	}
	if len(guides) > 0 {
		if pr == nil {
			fmt.Fprintf(stdout, "si check: %d deck(s), %d problem(s)\n", len(files), n)
		}
		return checkGuides(guides, n, warned, len(files), seen, stdout, stderr)
	}
	if pr != nil {
		return tally(pr, n, warned, plural(len(files), "deck"))
	}
	if n > 0 {
		fmt.Fprintf(stderr, "si check: %d problem(s) in %d deck(s)\n", n, len(files))
		return exitProblems
	}
	fmt.Fprintf(stdout, "si check: %d deck(s) OK\n", len(files))
	return exitOK
}

// once drops the warnings already in seen (and adds the rest to it).
func once(seen map[string]bool, ws []deck.Problem) []deck.Problem {
	out := ws[:0:0]
	for _, w := range ws {
		if k := w.String(); !seen[k] {
			seen[k] = true
			out = append(out, w)
		}
	}
	return out
}

// guideAt reports whether path is a guide folder (it holds a _nav.md).
func guideAt(path string) (*deck.Guide, bool) {
	switch filepath.Base(path) { // the guide's own file stands for its folder
	case deck.NavFile, deck.SiteFile, deck.CourseFile:
		path = filepath.Dir(path)
	}
	if !deck.IsGuideDir(path) {
		return nil, false
	}
	g, err := deck.LoadGuide(path)
	return g, err == nil
}

// subGuides are the guides in the immediate subfolders of dir.
func subGuides(dir string) []*deck.Guide {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []*deck.Guide
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(e.Name(), "_") {
			if g, ok := guideAt(filepath.Join(dir, e.Name())); ok {
				out = append(out, g)
			}
		}
	}
	return out
}

// checkGuides renders every page of each guide and reports problems
// (including broken links and anchors between pages) and warnings. prior is
// the number of problems already found (by the decks of the same check).
func checkGuides(guides []*deck.Guide, prior, warned, decks int, seen map[string]bool, stdout, stderr io.Writer) int {
	n, pages := prior, 0
	if seen == nil {
		seen = map[string]bool{}
	}
	pr := printer(stdout, stderr)      // nil: the plain lines
	for i := 0; i < len(guides); i++ { // a site's menu may link sub-guides and books: check those too
		guides = append(guides, subGuidesOf(guides[i].Items)...)
	}
	for _, g := range guides {
		ps, probs, warns := render.RenderGuide(g, render.Options{Instructor: true}) // a course: every lesson, the instructor demos too
		warns = once(seen, warns)
		pages += len(ps)
		if pr != nil {
			problems(pr, ui.Fail, probs)
			problems(pr, ui.Warn, warns)
			n, warned = n+len(probs), warned+len(warns)
			continue
		}
		for _, p := range probs {
			fmt.Fprintf(stderr, "%s\n", p)
		}
		for _, w := range warns {
			fmt.Fprintf(stderr, "warning: %s\n", w)
		}
		n += len(probs)
	}
	if pr != nil {
		what := plural(len(guides), "guide") + ", " + plural(pages, "page")
		if decks > 0 {
			what = plural(decks, "deck") + ", " + what
		}
		return tally(pr, n, warned, what)
	}
	if n > 0 {
		fmt.Fprintf(stderr, "si check: %d problem(s); %d guide(s), %d page(s)\n", n, len(guides), pages)
		return exitProblems
	}
	fmt.Fprintf(stdout, "si check: %d guide(s), %d page(s) OK\n", len(guides), pages)
	return exitOK
}

func play(src string, o *options, stdout, stderr io.Writer) int {
	if o.skilljar { // si play --skilljar course/ (skilljarplay.go)
		return playSkilljar(src, o, stdout, stderr)
	}
	if o.terminal && !o.class { // --terminal --class: the server, and the class view in the terminal
		return playTerminal(src, o, stdout, stderr)
	}
	readyOut := stdout
	if o.ready { // stdout carries the si-ready line alone, so it is the first; the rest goes to stderr
		stdout = stderr
	}
	if _, err := render.LoadCSS(o.css); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitUsage
	}
	srv, err := serve.New(src, o.css, o.theme, o.conf)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if o.bundle != "" {
		if o.serveMode {
			return usageErr(stderr, "--bundle is for si play")
		}
		b, err := filepath.Abs(o.bundle)
		if st, e := os.Stat(b); err != nil || e != nil || !st.IsDir() {
			return usageErr(stderr, "--bundle needs a folder: the preview bundle's dir")
		}
		srv.Bundle = b
		srv.ProjectConf = serve.BundleSettings(b) // a native preview's: drawn without the user's si.conf, so every render is
	}
	srv.Dev = o.dev
	srv.Transcribe = liveTranscriber()                       // Record's live transcript, when a local engine is installed
	srv.CleanPrompt = os.Getenv("SI_TERM_PROMPT") == "clean" // si demo's own si play (webdemo.playProgram)
	srv.Autoplay = o.autoplay != ""
	srv.Instructor = !o.serveMode || o.instructor // a course: si play is the instructor's, si serve the learner's
	srv.Title = o.title
	if o.tunnel {
		o.audience = true // the tunnel carries the audience side
	}
	srv.Remote = len(o.remote.roles) > 0 || o.audience
	if o.https != "" && len(o.remote.roles) == 0 && !o.audience && !o.review {
		return usageErr(stderr, "--https is for the --remote, --audience or --review listener: si play talk.md --remote --https")
	}
	// the talk's own setup: and start: (its sources fetched and trusted
	// before anything listens); stop:, the programs and cleanup: when it quits
	var client *pinned.Client
	stages, err := deckStages(src, func() *pinned.Client {
		if client == nil {
			client = newFetcher(o.trust, stderr)
		}
		return client
	})
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	ln, err := net.Listen("tcp", o.addr)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	var remote *http.Server
	if len(o.remote.roles) > 0 || o.audience {
		rs, code := startRemote(srv, ln.Addr(), o, stdout, stderr)
		if rs == nil {
			ln.Close()
			return code
		}
		remote = rs
	}
	if o.tunnel && remote != nil {
		pub, stopTunnel, err := startTunnel(srv, stderr)
		if err != nil {
			ln.Close()
			fmt.Fprintf(stderr, "si: --tunnel: %v\n", err)
			return exitProblems
		}
		defer stopTunnel()
		u := pub + "/a?k=" + srv.AudienceKey
		fmt.Fprintf(stdout, "  audience anywhere (a temporary public address, gone when si play stops; paste it in the call's chat):\n  %s\n", u)
		printQR(stdout, u)
		if c, err := qr.Encode([]byte(u), qr.Options{Level: qr.M}); err == nil && srv.RemoteQR != nil {
			srv.RemoteQR.Links = append(srv.RemoteQR.Links, render.RemoteLink{Name: "Audience, anywhere", URL: u, SVG: c.SVG(qr.Style{Quiet: 2, Label: "audience link, anywhere"}, "", "", "")})
			// the code on the slide is the one that works for everyone
			srv.RemoteQR.Audience = &render.RemoteLink{Name: "Audience", URL: u,
				SVG: c.SVG(qr.Style{Quiet: 2, BG: qr.Transparent, Class: "si-qr-code", Label: "QR code: follow the talk"}, "", "", "")}
		}
	}
	var review *http.Server
	if o.review {
		rs, code := startReview(srv, ln.Addr(), o, stdout, stderr)
		if rs == nil {
			ln.Close()
			return code
		}
		review = rs
	}
	url := "http://" + ln.Addr().String() + "/"
	cmdName := "si play"
	if o.serveMode {
		cmdName = "si serve"
	}
	pr := printer(stdout, stderr) // nil: the plain lines (not a terminal, NO_COLOR)
	if pr == nil {
		reload := "on"
		if o.noReload {
			reload = "off"
		}
		fmt.Fprintf(stdout, "%s: serving %s at %s (live reload %s; Ctrl+C stops)\n", cmdName, src, url, reload)
	}
	phone, port := "", 0
	srv.Relay = o.relay // course result events through /_si/relay: always on loopback, elsewhere only when asked
	if ta, ok := ln.Addr().(*net.TCPAddr); ok {
		port = ta.Port
		srv.Relay = srv.Relay || ta.IP.IsLoopback()
		if o.serveMode {
			// readers: decks, articles, guides and labs, no terminal drawer
		} else if ta.IP.IsLoopback() {
			srv.Terminal = true // play terminal: loopback only, never on a reachable address
			if pr == nil {
				fmt.Fprintf(stdout, "  terminal drawer: press ` (backtick) — runs local commands, loopback only\n")
				fmt.Fprintf(stdout, "  to open on a phone on your network: si play %s --addr 0.0.0.0:%d\n", src, ta.Port)
			}
		} else if ip := lanIP(); ip != "" {
			phone = fmt.Sprintf("http://%s:%d/", ip, ta.Port)
			if pr == nil {
				fmt.Fprintf(stdout, "  on your network: %s\n", phone)
				printQR(stdout, phone)
			}
		}
	}
	openURL := url
	if decks := srv.RemoteDecks(); len(decks) == 1 {
		openURL = url + strings.TrimPrefix(decks[0], "/")
	}
	keys := pr != nil && !o.serveMode && !o.terminal && ui.Terminal(os.Stdin) // the monitor's keys: si play on a terminal
	logs := &recent{out: log.Writer()}                                        // the reload and warning lines, for the monitors too
	log.SetOutput(logs)
	defer log.SetOutput(logs.out)
	srv.Mon = serve.MonitorInfo{Target: shown(src), Open: openURL, Phone: phone, Start: time.Now(), Log: logs.snapshot,
		Links: []render.RemoteLink{{Name: "This machine", URL: openURL}}}
	if phone != "" {
		if c, err := qr.Encode([]byte(phone), qr.Options{Level: qr.M}); err == nil {
			srv.Mon.Links = append(srv.Mon.Links, render.RemoteLink{Name: "On your network", URL: phone, SVG: c.SVG(qr.Style{Quiet: 2, Label: "network link"}, "", "", "")})
		}
	}
	if !o.serveMode && port > 0 { // the web monitor: this machine, the run's key
		var raw [16]byte
		rand.Read(raw[:])
		srv.Mon.Key = hex.EncodeToString(raw[:])
		srv.Mon.Web = fmt.Sprintf("http://127.0.0.1:%d/_si/monitor?k=%s", port, srv.Mon.Key)
		if pr == nil {
			fmt.Fprintf(stdout, "  monitor (this machine; the control room for polls and questions): %s\n", srv.Mon.Web)
		}
	}
	if pr != nil {
		playStart(pr, srv, src, cmdName, openURL, phone, port, keys, o, stdout)
	}
	if o.pdf { // each deck's pdfs/<name>.pdf, built in the background when missing or older than the deck
		go playPDFs(srv, src, o, logs)
	}
	if o.serveMode { // the operator API, on its own port (si ops)
		root := src
		if st, err := os.Stat(src); err == nil && !st.IsDir() {
			root = filepath.Dir(src)
		}
		if a, tok, stopOps := startOps(absOr(root), nil, o, ln.Addr().String(), stderr); a != "" {
			defer stopOps()
			fmt.Fprintf(stdout, "  operator     http://%s  (si ops; %s)\n", a, opsTokenNote(tok))
		}
	}
	var classLinks []string
	if o.class {
		if classLinks, err = startClass(srv, ln.Addr(), stdout); err != nil {
			ln.Close()
			fmt.Fprintf(stderr, "si: --class: %v\n", err)
			return exitProblems
		}
		defer func() {
			for _, p := range srv.ClassFiles() {
				fmt.Fprintf(stdout, "si: the class's events: %s\n", p)
			}
		}()
	}
	// the Mac app's menu-bar icon lists running sessions from these files
	sess := serve.Session{PID: os.Getpid(), Kind: strings.Fields(cmdName)[1], Src: absPath(src), URL: url, Started: time.Now()}
	if decks := srv.RemoteDecks(); len(decks) == 1 {
		sess.Deck = url + strings.TrimPrefix(decks[0], "/")
	}
	if srv.RemoteQR != nil {
		sess.QR = url + "_si/qr"
	}
	if unlist, err := serve.WriteSession(sess); err == nil {
		defer unlist()
	}
	stop := make(chan struct{})
	if !o.noReload {
		go srv.Watch(stop)
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if keys { // m: the live monitor, o: open, q: quit
		restore := monitor(srv, logs, cancel, ctx.Done(), stdout)
		defer func() { cancel(); restore() }()
	}
	var setupFailed atomic.Bool
	var box *labBox
	if srv.Terminal { // a lab's own Docker box: si play on loopback only (RULES §37)
		if box, err = findLabBox(src); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		if box != nil {
			srv.Sandbox = box.get
			srv.SandboxAll = box.course
			defer box.down(stdout)
		}
	}
	sayReady := func() {
		if o.ready {
			j, _ := json.Marshal(map[string]any{"url": openURL, "bundle": srv.Bundle != ""})
			fmt.Fprintf(readyOut, "si-ready %s\n", j)
		}
	}
	if len(stages) > 0 || box != nil {
		gate := newGate(srv.Handler(), stages)
		gate.onReady, sayReady = sayReady, func() {}
		var pre func() error
		if box != nil {
			gate.first("sandbox: " + box.spec.Image)
			pre = func() error { return box.up(o.trustedSandbox, stdout) }
		}
		hs.Handler = gate
		fmt.Fprintf(stdout, "  getting ready: %d step(s) of setup before the talk (the page shows them)\n", len(gate.steps))
		down := runStages(stages, gate, stdout, pre, func() { setupFailed.Store(true); cancel() })
		defer func() {
			fmt.Fprintln(stdout, "si play: stop:, the programs, cleanup:")
			down()
		}()
	}
	go func() {
		<-ctx.Done()
		close(stop)
		srv.CloseTerminals()
		sctx, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		if remote != nil {
			remote.Shutdown(sctx)
		}
		if review != nil {
			review.Shutdown(sctx)
		}
		hs.Shutdown(sctx)
	}()
	if o.open {
		if o.autoplay != "" {
			url += "#autoplay" // starts at once where the browser lets a page speak
		}
		openBrowser(url)
	}
	if o.audience { // the room's poll counts and questions, kept beside the talk when it ends
		defer func() {
			name := strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
			if p, err := srv.SaveAudience(name, time.Now()); err != nil {
				fmt.Fprintf(stderr, "si: saving the audience's polls and questions: %v\n", err)
			} else if p != "" {
				fmt.Fprintf(stdout, "si: the audience's polls and questions: %s\n", p)
			}
		}()
	}
	if o.terminal && o.class { // the class view in the terminal; quitting it stops the server
		served := make(chan error, 1)
		go func() { served <- hs.Serve(ln) }()
		port := ln.Addr().(*net.TCPAddr).Port
		data := fmt.Sprintf("http://127.0.0.1:%d/_si/class/data", port)
		err := tui.Class(func() ([]byte, error) {
			res, err := http.Get(data)
			if err != nil {
				return nil, err
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK {
				return nil, fmt.Errorf("%s", res.Status)
			}
			return io.ReadAll(res.Body)
		}, append([]string{"Course: " + url}, classLinks...), o.theme)
		cancel()
		<-served
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		return exitOK
	}
	sayReady() // the listener is open: requests wait in its queue until Serve takes them
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	if setupFailed.Load() {
		return exitProblems
	}
	return exitOK
}

// startClass turns the live class view on: course pages send their events
// to this server, and the dashboard opens on the loopback, or anywhere with
// the run's key (printed with its QR code when the server is reachable).
func startClass(srv *serve.Server, addr net.Addr, stdout io.Writer) ([]string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, err
	}
	srv.Class, srv.ClassKey = true, hex.EncodeToString(raw[:])
	ta, ok := addr.(*net.TCPAddr)
	if !ok {
		return nil, nil
	}
	port := strconv.Itoa(ta.Port)
	fmt.Fprintf(stdout, "  class view (this machine): http://%s/_si/class\n", net.JoinHostPort("127.0.0.1", port))
	if ta.IP.IsLoopback() {
		fmt.Fprintf(stdout, "  learners on your network and the class view on a tablet need --addr 0.0.0.0:%s\n", port)
		return []string{"This machine only: --addr 0.0.0.0:" + port + " for learners on your network"}, nil
	}
	host := ta.IP.String()
	if ta.IP.IsUnspecified() {
		if host = lanIP(); host == "" {
			host = "127.0.0.1"
		}
	}
	u := fmt.Sprintf("http://%s/_si/class?k=%s", net.JoinHostPort(host, port), srv.ClassKey)
	fmt.Fprintf(stdout, "  class view on another device (keyed link, keep it to yourself):\n  %s\n", u)
	printQR(stdout, u)
	return []string{"Learners: http://" + net.JoinHostPort(host, port) + "/", "Class view on a tablet (keyed, keep it private): " + u}, nil
}

// startRemote opens the --remote listener (default: every interface, the play
// port + 1), prints one URL + QR code per role and serves it in the
// background. It returns nil and an exit code on failure.
func startRemote(srv *serve.Server, main net.Addr, o *options, stdout, stderr io.Writer) (*http.Server, int) {
	addr := o.remoteAddr
	if addr == "" {
		port := 0
		if ta, ok := main.(*net.TCPAddr); ok && ta.Port > 0 {
			port = ta.Port + 1
		}
		addr = fmt.Sprintf("0.0.0.0:%d", port)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(stderr, "si: --remote: %v (pick another with --remote-addr)\n", err)
		return nil, exitProblems
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		fmt.Fprintf(stderr, "si: --remote: %v\n", err)
		return nil, exitProblems
	}
	key := hex.EncodeToString(raw[:])
	hosts := lanIPs()
	ta, _ := ln.Addr().(*net.TCPAddr)
	if ta != nil && !ta.IP.IsUnspecified() {
		hosts = []string{ta.IP.String()}
	}
	if len(hosts) == 0 {
		hosts = []string{"127.0.0.1"}
	}
	port := strconv.Itoa(ta.Port)
	scheme := "http"
	hosts, tlsCfg, ca, err := httpsFor(o, hosts)
	if err != nil {
		ln.Close()
		fmt.Fprintf(stderr, "si: %v\n", err)
		return nil, exitProblems
	}
	if tlsCfg != nil {
		scheme = "https"
	}
	base := fmt.Sprintf("%s://%s/", scheme, net.JoinHostPort(hosts[0], port))
	if tlsCfg != nil {
		fmt.Fprintf(stdout, "  remote (same network, keyed link over HTTPS; q on the deck shows these codes):\n")
	} else {
		fmt.Fprintf(stdout, "  remote (same network, keyed link; plain HTTP, so use a trusted network, or add --https; q on the deck shows these codes):\n")
	}
	rq := &render.RemoteQR{}
	link := func(name, u string) {
		fmt.Fprintf(stdout, "  %s: %s\n", name, u)
		printQR(stdout, u)
		if c, err := qr.Encode([]byte(u), qr.Options{Level: qr.M}); err == nil {
			rq.Links = append(rq.Links, render.RemoteLink{Name: name, URL: u, SVG: c.SVG(qr.Style{Quiet: 2, Label: name + " link"}, "", "", "")})
		}
	}
	if len(o.remote.roles) == 0 {
		// --audience alone: no presenter roles on the network
	} else if len(srv.RemoteDecks()) == 1 {
		for _, r := range o.remote.roles {
			// the short link (/clicker?k=…) redirects to the deck in that role; it
			// keeps the QR code small enough for any address and deck name
			if sp := srv.RemoteSpeakers(); r == "tp" && len(sp) > 0 {
				for _, n := range sp { // speakers: one teleprompter per speaker, their own script
					link(serve.RemoteRoleNames[r]+" · "+n, fmt.Sprintf("%s%s?k=%s&speaker=%s", base, r, key, url.QueryEscape(n)))
				}
				continue
			}
			link(serve.RemoteRoleNames[r], fmt.Sprintf("%s%s?k=%s", base, r, key))
		}
	} else {
		link("Pick a deck and a role ("+strings.Join(o.remote.roles, ", ")+")", base+"?k="+key)
	}
	if o.audience {
		// its own key: an audience phone can follow, never drive or read the notes
		var araw [16]byte
		if _, err := rand.Read(araw[:]); err != nil {
			ln.Close()
			fmt.Fprintf(stderr, "si: --audience: %v\n", err)
			return nil, exitProblems
		}
		srv.AudienceKey = hex.EncodeToString(araw[:])
		u := base + "a?k=" + srv.AudienceKey
		link("Audience (follow along)", u)
		if c, err := qr.Encode([]byte(u), qr.Options{Level: qr.M}); err == nil {
			rq.Audience = &render.RemoteLink{Name: "Audience", URL: u,
				SVG: c.SVG(qr.Style{Quiet: 2, BG: qr.Transparent, Class: "si-qr-code", Label: "QR code: follow the talk"}, "", "", "")}
		}
	}
	if len(hosts) > 1 { // Wi-Fi, Ethernet, a VPN: the phone may only reach one of them
		for _, h := range hosts[1:] {
			rq.Also = append(rq.Also, net.JoinHostPort(h, port))
		}
		fmt.Fprintf(stdout, "  the same links also work with %s in place of %s (if the phone is on that network)\n", strings.Join(rq.Also, ", "), net.JoinHostPort(hosts[0], port))
	}
	if ca != nil {
		// the one-time step on a phone: trust si's authority (plain HTTP, same port)
		setup := fmt.Sprintf("http://%s/ca", net.JoinHostPort(hosts[0], port))
		if ca.Created {
			fmt.Fprintf(stdout, "  made si's certificate authority in %s (only for local addresses; its key stays on this machine)\n", ca.Dir)
		}
		fmt.Fprintf(stdout, "  first time on a phone or tablet: open %s and follow the two steps\n  certificate fingerprint (SHA-256), compare on the phone: %s\n", setup, ca.Fingerprint())
		if c, err := qr.Encode([]byte(setup), qr.Options{Level: qr.M}); err == nil {
			rq.Links = append(rq.Links, render.RemoteLink{Name: "First time on this phone: trust si", URL: setup, SVG: c.SVG(qr.Style{Quiet: 2, Label: "certificate setup link"}, "", "", "")})
		}
		printQR(stdout, setup)
	}
	srv.RemoteQR = rq
	rs := &http.Server{Handler: srv.RemoteHandler(key, o.remote.roles), ReadHeaderTimeout: 10 * time.Second}
	serveSplit(rs, ln, tlsCfg, ca, "--remote", stderr)
	return rs, exitOK
}

// httpsFor is --https for a listener on hosts: si's own authority (a leaf for
// those addresses) or Tailscale (its name replaces hosts); no config without
// --https.
func httpsFor(o *options, hosts []string) ([]string, *tls.Config, *serve.LocalCA, error) {
	switch o.https {
	case "local":
		dir, err := serve.CADir()
		var ca *serve.LocalCA
		if err == nil {
			ca, err = serve.LoadCA(dir)
		}
		var leaf tls.Certificate
		if err == nil {
			leaf, err = ca.Leaf(append(append([]string{}, hosts...), "127.0.0.1"))
		}
		if err != nil {
			return nil, nil, nil, fmt.Errorf("--https: %v", err)
		}
		return hosts, &tls.Config{Certificates: []tls.Certificate{leaf}, MinVersion: tls.VersionTLS12}, ca, nil
	case "tailscale":
		name, cert, err := tailscaleCert()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("--https=tailscale: %v", err)
		}
		return []string{name}, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, nil, nil
	}
	return hosts, nil, nil, nil
}

// serveSplit serves hs on ln in the background; with tlsCfg, HTTPS, and the
// same port's plain HTTP gives si's certificate (the one-time setup) and a
// redirect to HTTPS.
func serveSplit(hs *http.Server, ln net.Listener, tlsCfg *tls.Config, ca *serve.LocalCA, what string, stderr io.Writer) {
	serveLn := ln
	if tlsCfg != nil {
		var plain net.Listener
		serveLn, plain = serve.SplitTLS(ln, tlsCfg)
		ps := &http.Server{Handler: serve.CAHandler(ca), ReadHeaderTimeout: 10 * time.Second}
		go ps.Serve(plain) // stops when the shared listener closes
	}
	go func() {
		if err := hs.Serve(serveLn); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			fmt.Fprintf(stderr, "si: %s: %v\n", what, err)
		}
	}()
}

// startReview opens the --review listener (default: every interface, the
// main port + 2): pages read-only with a comment box, behind a per-run key.
func startReview(srv *serve.Server, main net.Addr, o *options, stdout, stderr io.Writer) (*http.Server, int) {
	addr := o.reviewAddr
	if addr == "" {
		port := 0
		if ta, ok := main.(*net.TCPAddr); ok && ta.Port > 0 {
			port = ta.Port + 2
		}
		addr = fmt.Sprintf("0.0.0.0:%d", port)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(stderr, "si: --review: %v (pick another with --review-addr)\n", err)
		return nil, exitProblems
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		fmt.Fprintf(stderr, "si: --review: %v\n", err)
		return nil, exitProblems
	}
	key := hex.EncodeToString(raw[:])
	host := lanIP()
	ta, _ := ln.Addr().(*net.TCPAddr)
	if ta != nil && !ta.IP.IsUnspecified() {
		host = ta.IP.String()
	}
	if host == "" {
		host = "127.0.0.1"
	}
	hosts, tlsCfg, ca, err := httpsFor(o, []string{host})
	if err != nil {
		ln.Close()
		fmt.Fprintf(stderr, "si: --review: %v\n", err)
		return nil, exitProblems
	}
	scheme, how := "http", "plain HTTP, so share it on a trusted network, or add --https"
	if tlsCfg != nil {
		scheme, how = "https", "over HTTPS"
	}
	u := fmt.Sprintf("%s://%s/?k=%s", scheme, net.JoinHostPort(hosts[0], strconv.Itoa(ta.Port)), key)
	fmt.Fprintf(stdout, "  review link (same network, keyed; %s):\n  %s\n", how, u)
	printQR(stdout, u)
	if ca != nil {
		fmt.Fprintf(stdout, "  a reviewer's first time: open http://%s/ca to trust si's certificate on that device\n", net.JoinHostPort(hosts[0], strconv.Itoa(ta.Port)))
	}
	fmt.Fprintf(stdout, "  comments land in .si/review/ and in the Studio's Review panel\n")
	rs := &http.Server{Handler: srv.ReviewHandler(key), ReadHeaderTimeout: 10 * time.Second}
	serveSplit(rs, ln, tlsCfg, ca, "--review", stderr)
	return rs, exitOK
}

func web(dir string, o *options, stdout, stderr io.Writer) int {
	if _, err := render.LoadCSS(o.css); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitUsage
	}
	ln, err := net.Listen("tcp", o.addr)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	defer ln.Close()
	containerStudio := os.Getenv("SI_STUDIO_CONTAINER") == "1"
	if ta, ok := ln.Addr().(*net.TCPAddr); !ok || (!ta.IP.IsLoopback() && (!containerStudio || !ta.IP.IsUnspecified())) {
		fmt.Fprintln(stderr, "si: si --web is loopback-only in this version")
		return exitUsage
	}
	tok := studio.NewToken()
	// SI_STUDIO_TOKEN fixes the token for scripts (web demos, tests) that must
	// know the URL in advance; never a short one.
	if t := os.Getenv("SI_STUDIO_TOKEN"); t != "" {
		if len(t) < 32 {
			fmt.Fprintln(stderr, "si: SI_STUDIO_TOKEN must be at least 32 characters")
			return exitUsage
		}
		tok = t
	}
	recordings := ""
	if o.recordings != "" {
		if recordings, err = filepath.Abs(o.recordings); err != nil {
			fmt.Fprintf(stderr, "si: --recordings: %v\n", err)
			return exitUsage
		}
	}
	st, err := studio.New(dir, studio.Options{Recordings: recordings, Transcribe: liveTranscriber(), CSS: o.css, Theme: o.theme, Conf: o.conf, Title: o.title, Token: tok, Addr: ln.Addr().String(), Version: version, Container: containerStudio,
		Run: func(args []string, out io.Writer) int { return run(args, out, out) }})
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	url := "http://" + ln.Addr().String() + "/?token=" + tok
	if containerStudio {
		port := os.Getenv("SI_STUDIO_PUBLIC_PORT")
		if port == "" {
			port = strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			fmt.Fprintln(stderr, "si: SI_STUDIO_PUBLIC_PORT must be a port from 1 to 65535")
			return exitUsage
		}
		url = "http://" + net.JoinHostPort("127.0.0.1", port) + "/?token=" + tok
	}
	pr := printer(stdout, stderr)
	if pr == nil {
		pr = ui.New(stdout, uiView, false) // structured logs in docker without a TTY
	}
	pr.Header("🖥️", "si --web "+version, "Studio for "+shown(dir))
	pr.Item(ui.OK, "workspace", shown(dir), "files can be edited")
	pr.Item(ui.OK, "live", "live reload on", "changes appear in the preview")
	if recordings != "" {
		pr.Item(ui.OK, "meetings", shown(recordings), "Record meeting saves here")
	}
	pr.Break()
	pr.Item(ui.Info, "open", url, "")
	keys := printer(stdout, stderr) != nil && !containerStudio && ui.Terminal(os.Stdin) // si play's keys: m monitor, o open, q quit
	if keys {
		pr.Hint("m monitor · o open · q quit")
	} else {
		pr.Hint("Ctrl+C stops")
	}
	pr.End()
	stop := make(chan struct{})
	go st.Watch(stop)
	hs := &http.Server{Handler: st.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if keys {
		logs := &recent{out: log.Writer()} // the reload and warning lines, for the monitor too
		log.SetOutput(logs)
		defer log.SetOutput(logs.out)
		srv := st.Server()
		srv.Mon = serve.MonitorInfo{Target: shown(dir), Open: url, Start: time.Now(), Log: logs.snapshot,
			Links: []render.RemoteLink{{Name: "This machine", URL: url}}}
		restore := monitor(srv, logs, cancel, ctx.Done(), stdout)
		defer func() { cancel(); restore() }()
	}
	go func() {
		<-ctx.Done()
		close(stop)
		st.Close()
		sctx, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		hs.Shutdown(sctx)
	}()
	if !o.noOpen {
		openBrowser(url)
	}
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	return exitOK
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Start()
}

// lanIP returns the host's first private non-loopback IPv4, for opening the deck
// from another device on the same network. Empty if none is found.
func lanIP() string {
	if ips := lanIPs(); len(ips) > 0 {
		return ips[0]
	}
	return ""
}

// lanIPs are this machine's IPv4 addresses a phone could reach, in interface
// order (Wi-Fi or Ethernet first on a Mac): private ranges, then the shared
// 100.64/10 range Tailscale and carrier networks use.
func lanIPs() []string { return serve.LANIPs() }

// findChrome returns a path to a headless-capable Chromium browser, or "".
func findChrome() string { return tools.Find("chrome") }

// chromeWait bounds one headless Chrome run (a screenshot, a PDF, a
// --dump-dom) once it has its slot (cdp.Command): generous, since a busy
// machine slows Chrome down many times over, but never endless.
const chromeWait = 3 * time.Minute

// deckToPDF renders a built deck HTML to a self-contained PDF with headless
// Chrome. The deck is loaded at #print so deck.js shows every slide in its
// final state (all steps revealed, canvases at their last state).
func deckToPDF(chrome, htmlPath, pdfPath string) error { return pagePDF(chrome, htmlPath, pdfPath, "") }

// pagePDF prints a built page to PDF with headless Chrome, with a query
// (?si-handout=points) before the #print that puts every slide in its final state.
func pagePDF(chrome, htmlPath, pdfPath, query string) error {
	abs, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	url := fileURL(abs) + query + "#print"
	if p, err := filepath.Abs(pdfPath); err == nil { // Chrome writes a relative path from its own folder (Windows)
		pdfPath = p
	}
	if out, err := cdp.Run(chromeWait, chrome,
		"--headless=new", "--use-mock-keychain", "--password-store=basic", "--disable-gpu", "--no-pdf-header-footer", atRest,
		"--virtual-time-budget=2000",
		"--print-to-pdf="+pdfPath, url); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	if fi, err := os.Stat(pdfPath); err != nil || fi.Size() == 0 {
		return fmt.Errorf("no PDF produced")
	}
	return nil
}

func export(o *options, stdout, stderr io.Writer) int {
	write := func(text string) int {
		if o.output == "" {
			fmt.Fprint(stdout, text)
			return exitOK
		}
		if err := os.WriteFile(o.output, []byte(text), 0o644); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: wrote %s\n", o.output)
		return exitOK
	}
	switch o.export {
	case "css-rules":
		return write(assets.StarterCSS())
	case "rules":
		return write(docs.Rules)
	case "docs-site":
		out := o.output
		if out == "" {
			out = "si-docs-site"
		}
		docsite.Version = version
		n, err := docsite.Generate(out)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: wrote the docs site to %s (%d rules pages); build it with: si build %s --output <dir>\n", out, n, out)
		return exitOK
	case "conf":
		return write(config.Default)
	case "example":
		out := o.output
		if out == "" {
			out = "si-example"
		}
		kind, ok := exampleKinds[strings.ToLower(o.kind)]
		if !ok {
			return usageErr(stderr, fmt.Sprintf("unknown --type %q (deck, article, guide, lab, book, course, demo, site, mindmap, timeline, infographic, video, architecture, design, status, all)", o.kind))
		}
		if err := writeExampleKind(out, kind); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		cmd := "si play"
		if kind != "deck" {
			cmd = "si serve"
		}
		fmt.Fprintf(stdout, "si: wrote the %s example to %s; try: %s %s\n", kind, out, cmd, out)
		return exitOK
	case "agent-rules":
		if o.output == "-" {
			fmt.Fprint(stdout, agentRules())
			return exitOK
		}
		dir := o.output
		if dir == "" {
			dir = "."
		}
		wrote, err := writeAgentRules(dir)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: wrote %s (for Claude Code and other coding agents)\n", strings.Join(wrote, " and "))
		return exitOK
	case "skill":
		dir := o.output
		if dir == "" {
			dir = filepath.Join(".claude", "skills", "si")
		}
		for p, c := range skill.Files() {
			f := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				return exitProblems
			}
			if err := os.WriteFile(f, []byte(c), 0o644); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				return exitProblems
			}
		}
		fmt.Fprintf(stdout, "si: wrote the si skill to %s (SKILL.md and references/; run it again after updating si)\n", dir)
		return exitOK
	case "player":
		dir := o.output
		if dir == "" && len(o.args) > 0 {
			dir = o.args[0]
		}
		if dir == "" {
			dir = "si-player"
		}
		wrote, err := writePlayer(dir)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: wrote the video player to %s (%d files); on any page, elements with data-video=\"clip.mp4\" become players\n", dir, len(wrote))
		return exitOK
	case "themes":
		out := o.output
		if out == "" {
			out = "si-themes"
		}
		if err := writeThemeGallery(out); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: wrote %d theme sample decks to %s; try: si play %s\n", len(assets.ThemeNames()), out, out)
		return exitOK
	}
	return usageErr(stderr, fmt.Sprintf("unknown --export %q (css-rules, rules, conf, example, themes, agent-rules, skill, player)", o.export))
}

// agentRules is the agent guide, stamped with the si version that wrote it.
func agentRules() string {
	return "<!-- written by si " + version + " (si --export agent-rules); regenerate after upgrading si -->\n\n" + docs.AgentRules
}

// writeAgentRules writes CLAUDE.md (Claude Code) and AGENTS.md (Codex, Cursor
// and other agents) into dir. It refuses to overwrite either: a project's
// existing agent file is the author's, so they merge by hand (or use -o -).
func writeAgentRules(dir string) ([]string, error) {
	names := []string{"CLAUDE.md", "AGENTS.md"}
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			return nil, fmt.Errorf("%s already exists; merge by hand from `si --export agent-rules -o -`, or pick another --output dir", filepath.Join(dir, n))
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var wrote []string
	for _, n := range names {
		p := filepath.Join(dir, n)
		if err := os.WriteFile(p, []byte(agentRules()), 0o644); err != nil {
			return wrote, err
		}
		wrote = append(wrote, p)
	}
	return wrote, nil
}

// buildGuide writes every page of g into out (mirroring its folders) and an
// index.html (the first page, or a redirect to it). It returns the first
// page's path inside out, and false when a page or link had a problem.
func buildGuide(g *deck.Guide, out string, o *options, css []render.Stylesheet, cfg *config.Config, stdout, stderr io.Writer) (string, bool) {
	o.letter = o.letter || cfg.BookPaper == "letter"
	mode := render.MediaInline
	if o.noInline {
		mode = render.MediaCopy
	}
	if g.IsCourse() && o.scorm != "" && o.instructor {
		fmt.Fprintln(stderr, "si: --scorm packs the learner build for an LMS; drop --instructor")
		return "", false
	}
	ro := render.Options{UserCSS: css, Media: mode, Theme: o.theme, Config: cfg, SharedAssets: o.share || o.noInline || g.IsCourse(), Instructor: o.instructor}
	if g.IsCourse() {
		filmStale(g, !o.noFilm, o.voice, filmFlags(o), cfg, stdout, stderr)
		if fresh, err := deck.LoadGuide(g.Dir); err == nil {
			g = fresh // the new videos' lengths
		}
	}
	chrome := ""
	if o.pdf && g.IsBook() {
		if chrome = findChrome(); chrome == "" {
			fmt.Fprintf(stderr, "si: %s\n    (writing the HTML now)\n", tools.Need("chrome", "--pdf"))
		} else if len(o.chapters) == 0 && !o.splitChapters {
			ro.BookPDF = "book.pdf"
		}
	}
	pages, probs, warns := render.RenderGuide(g, ro)
	pr := printer(stdout, stderr) // nil: the plain lines
	if pr != nil {
		problems(pr, ui.Warn, warns)
		problems(pr, ui.Fail, probs)
	} else {
		for _, w := range warns {
			fmt.Fprintf(stderr, "  warning: %s\n", w)
		}
		for _, p := range probs {
			fmt.Fprintf(stderr, "  error: %s\n", p)
		}
	}
	ok := len(probs) == 0
	for _, p := range pages {
		dest := filepath.Join(out, filepath.FromSlash(p.Rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return "", false
		}
		for _, m := range p.Result.Media {
			if err := copyFile(m.Src, filepath.Join(filepath.Dir(dest), filepath.FromSlash(m.Rel))); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				ok = false
			}
			o.collect.media(filepath.Join(filepath.Dir(dest), filepath.FromSlash(m.Rel)))
		}
		o.collect.canvas(p.Result.CanvasFiles)
		if render.UsesShared(p.Result.HTML) {
			if err := render.WriteShared(out); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				ok = false
			}
		}
		if err := os.WriteFile(dest, p.Result.HTML, 0o644); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return "", false
		}
		what := p.Deck.Meta.Type
		if it := g.Item(p.File); g.IsCourse() && it != nil {
			what = it.Kind
		} else if g.IsCourse() && strings.HasSuffix(p.Rel, ".slides.html") {
			what = "slides" // a video lesson's interactive slides (· slides)
		} else if g.IsCourse() {
			what = strings.TrimSuffix(p.Rel, ".html") // home, complete
		}
		if pr == nil { // a terminal: one line for the whole guide (build)
			fmt.Fprintf(stdout, "  %-40s %s  %4d KB\n", filepath.ToSlash(filepath.Join(filepath.Base(out), p.Rel)), what, len(p.Result.HTML)/1024)
		}
	}
	if len(pages) == 0 {
		return "", false
	}
	if o.pdf && (!o.staged || o.userPDF) && !g.IsBook() && !g.IsCourse() { // a guide or site: every page on A4, as an article prints (#48)
		if chrome = findChrome(); chrome == "" {
			fmt.Fprintf(stderr, "si: %s\n", tools.Need("chrome", "--pdf"))
		}
		for _, p := range pages {
			if chrome == "" {
				break
			}
			if !printsAsDoc(p.Deck) {
				fmt.Fprintf(stdout, "  %-40s skipped (pdf: a %s page has no A4 PDF)\n", p.Rel, p.Deck.Meta.Type)
				continue
			}
			rel := filepath.Join("pdfs", strings.TrimSuffix(filepath.FromSlash(p.Rel), ".html")+".pdf")
			pdf := filepath.Join(out, rel)
			if err := os.MkdirAll(filepath.Dir(pdf), 0o755); err != nil {
				fmt.Fprintf(stderr, "si: %v\n", err)
				ok = false
			} else if err := docPDF(chrome, filepath.Join(out, filepath.FromSlash(p.Rel)), pdf, o.letter); err != nil {
				fmt.Fprintf(stderr, "si: pdf %s: %v\n", p.Rel, err)
				ok = false
			} else {
				fmt.Fprintf(stdout, "  %-40s (pdf)\n", filepath.ToSlash(filepath.Join(filepath.Base(out), rel)))
			}
		}
		chrome = ""
	}
	if chrome != "" { // a book: the one-file edition printed to PDF
		err := fmt.Errorf("no book")
		if b, berr := bookexport.FromGuide(g, cfg); berr != nil {
			err = berr
		} else {
			if o.splitChapters || len(o.chapters) > 0 {
				selected, selectErr := selectBookChapters(g, o.chapters, o.splitChapters)
				if selectErr != nil {
					err = selectErr
				} else {
					pdfDir := filepath.Join(out, "pdfs")
					if err = os.MkdirAll(pdfDir, 0o755); err == nil {
						if o.splitChapters {
							for _, ch := range selected {
								if err = bookPDFChapters(chrome, filepath.Join(out, "book.html"), filepath.Join(pdfDir, ch.slug+".pdf"), b, []string{ch.anchor}, o.letter); err != nil {
									break
								}
							}
						} else {
							anchors := make([]string, len(selected))
							for i, ch := range selected {
								anchors[i] = ch.anchor
							}
							name := "chapters.pdf"
							if len(selected) == 1 {
								name = selected[0].slug + ".pdf"
							}
							err = bookPDFChapters(chrome, filepath.Join(out, "book.html"), filepath.Join(pdfDir, name), b, anchors, o.letter)
						}
					}
				}
			} else {
				err = bookPDF(chrome, filepath.Join(out, "book.html"), filepath.Join(out, "book.pdf"), b, o.letter)
			}
		}
		if err != nil {
			fmt.Fprintf(stderr, "si: book pdf: %v\n", err)
			ok = false
		} else {
			fmt.Fprintf(stdout, "  %-40s (pdf)\n", filepath.ToSlash(filepath.Join(filepath.Base(out), map[bool]string{true: "pdfs/", false: "book.pdf"}[o.splitChapters || len(o.chapters) > 0])))
		}
	}
	if o.wantsExport() && !exportGuide(g, out, o, stdout, stderr) {
		ok = false
	}
	home := pages[0].Rel
	if g.IsBook() {
		home = "index.html" // the cover
	}
	if _, err := os.Stat(filepath.Join(out, "index.html")); err != nil {
		redirect := fmt.Sprintf("<!doctype html><meta charset=\"utf-8\"><meta http-equiv=\"refresh\" content=\"0; url=%s\"><title>%s</title><a href=\"%s\">%s</a>\n",
			home, htmlEscape(g.Meta.Title), home, htmlEscape(g.Meta.Title))
		if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(redirect), 0o644); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return "", false
		}
	}
	for _, sub := range subGuidesOf(g.Items) { // the guides, books and sites its menu links to
		rel, _ := filepath.Rel(g.Dir, sub.Dir)
		if _, subOK := buildGuide(sub, filepath.Join(out, rel), o, css, cfg, stdout, stderr); !subOK {
			ok = false
		}
	}
	kind := "guide"
	if g.IsBook() {
		kind = "book"
	} else if g.IsSite() {
		kind = "site"
	} else if g.IsCourse() {
		kind = "course"
		if o.instructor {
			kind = "course (instructor)"
		}
		home = "index.html"
		if o.pdf {
			if err := coursePDF(g, out, ro, stdout); err != nil {
				fmt.Fprintf(stderr, "si: --pdf: %v\n", err)
				ok = false
			}
		}
		if o.zip {
			if zp, err := zipDir(out, filepath.Join(filepath.Dir(filepath.Clean(out)), filepath.Base(g.Dir)+".zip")); err != nil {
				fmt.Fprintf(stderr, "si: --zip: %v\n", err)
				ok = false
			} else {
				fmt.Fprintf(stdout, "  %-40s (zip, %d KB)\n", filepath.ToSlash(zp), fileKB(zp))
			}
		}
		if o.scorm != "" {
			if zp, err := scormPackage(g, out, o.scorm == "single"); err != nil {
				fmt.Fprintf(stderr, "si: --scorm: %v\n", err)
				ok = false
			} else {
				fmt.Fprintf(stdout, "  %-40s (SCORM 1.2, %d KB)\n", filepath.ToSlash(zp), fileKB(zp))
			}
		}
	}
	if pr == nil {
		fmt.Fprintf(stdout, "si: %s %q, %d page(s) -> %s\n", kind, g.Meta.Title, len(pages), out)
	}
	return home, ok
}

// subGuidesOf loads the sub-guides (books, sites) a menu links to.
func subGuidesOf(items []*deck.NavItem) []*deck.Guide {
	var out []*deck.Guide
	var walk func([]*deck.NavItem)
	walk = func(its []*deck.NavItem) {
		for _, it := range its {
			if it.Sub != "" {
				if g, err := deck.LoadGuide(it.Sub); err == nil {
					out = append(out, g)
				}
			}
			walk(it.Children)
		}
	}
	walk(items)
	return out
}

func htmlEscape(s string) string { return html.EscapeString(s) }

func scaffold(name string, stdout, stderr io.Writer) int {
	base := filepath.Base(name)
	if err := writeExamples(name, base+".md"); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "si: created %s/%s.md (every rule in use)\n  si play %s --open\n", name, base, name)
	return exitOK
}

// writeExamples copies the embedded examples into dir; mainName renames the
// showcase deck. dir must not exist or be empty.
// exampleKinds maps --type (and its aliases) to an example set.
var exampleKinds = map[string]string{"": "deck", "deck": "deck", "slides": "deck", "article": "article", "screenplay": "screenplay", "playscript": "playscript", "play": "playscript", "reel": "reel", "reels": "reel", "short": "reel", "shorts": "reel",
	"guide": "guide", "guides": "guide", "tutorial": "guide", "tutorials": "guide", "lab": "lab",
	"book": "book", "reference": "book", "demo": "demo", "site": "site", "website": "site", "all": "all", "mindmap": "deck", "mindmaps": "deck", "course": "course", "courses": "course", "timeline": "timeline", "timelines": "timeline", "infographic": "infographic", "infographics": "infographic", "video": "video", "videos": "video", "architecture": "architecture", "status": "status", "status-board": "status", "sandbox": "sandbox", "sandbox-lab": "sandbox", "diagram": "diagram", "diagrams": "diagram", "kanban": "diagram", "gantt": "diagram", "sequence": "diagram", "task": "task", "tasks": "task", "flashcard": "flashcard", "flashcards": "flashcard", "cards": "flashcard", "design": "design", "designs": "design", "spec": "design", "greeting": "greeting", "greetings": "greeting", "greeting-card": "greeting"}

// writeExampleKind writes one example set into dir (which must not exist or
// be empty): deck = the showcase decks (today's export), article = the article
// alone, guide = the guide folder's contents, lab = the lab and its figure,
// all = the decks with the article beside them and the guide in guide/.
func writeExampleKind(dir, kind string) error {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s exists and is not empty", dir)
	}
	keep := func(p string) (string, bool) { // embedded path -> output path
		top, _, _ := strings.Cut(p, "/")
		switch kind {
		case "deck":
			return p, top != "article" && top != "guide" && top != "book" && top != "site" && top != "course" && top != "timeline" && top != "infographic" && top != "video" && top != "architecture" && top != "status" && top != "sandbox" && top != "diagram" && top != "task" && top != "flashcard" && top != "design" && top != "greeting" && top != "screenplay" && top != "playscript" && top != "reel"
		case "book":
			r, ok := strings.CutPrefix(p, "book/")
			return r, ok
		case "demo":
			r, ok := strings.CutPrefix(p, "demos/")
			return r, ok
		case "article":
			r, ok := strings.CutPrefix(p, "article/")
			return r, ok
		case "guide":
			r, ok := strings.CutPrefix(p, "guide/")
			return r, ok
		case "site":
			r, ok := strings.CutPrefix(p, "site/")
			return r, ok
		case "course":
			r, ok := strings.CutPrefix(p, "course/")
			return r, ok
		case "timeline":
			r, ok := strings.CutPrefix(p, "timeline/")
			return r, ok
		case "infographic":
			r, ok := strings.CutPrefix(p, "infographic/")
			return r, ok
		case "video":
			r, ok := strings.CutPrefix(p, "video/")
			return r, ok
		case "architecture", "status", "sandbox", "diagram", "task", "flashcard", "design", "greeting", "screenplay", "playscript", "reel":
			r, ok := strings.CutPrefix(p, kind+"/")
			return r, ok
		case "lab":
			return p, p == "order-lab.md" || p == "assets/floor.svg"
		default: // all
			if r, ok := strings.CutPrefix(p, "article/"); ok {
				return r, true
			}
			return p, true
		}
	}
	return fs.WalkDir(examples.FS, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || p == "embed.go" { // the package's own source, not an example file
			return err
		}
		out, ok := keep(p)
		if !ok {
			return nil
		}
		dest := filepath.Join(dir, filepath.FromSlash(out))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		raw, err := examples.FS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, raw, 0o644)
	})
}

func writeExamples(dir, mainName string) error {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s exists and is not empty", dir)
	}
	return fs.WalkDir(examples.FS, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(p, ".go") {
			return nil
		}
		if top, _, _ := strings.Cut(p, "/"); top == "article" || top == "guide" || top == "book" || top == "course" || top == "timeline" || top == "infographic" || top == "video" || top == "architecture" || top == "status" || top == "task" || top == "flashcard" || top == "design" || top == "greeting" || top == "screenplay" || top == "playscript" || top == "reel" {
			if e.IsDir() {
				return fs.SkipDir // si new scaffolds a deck; the document examples are --export example --type
			}
			return nil
		}
		dest := filepath.Join(dir, filepath.FromSlash(p))
		if p == examples.Main && mainName != "" {
			dest = filepath.Join(dir, mainName)
		}
		if e.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		raw, err := examples.FS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, raw, 0o644)
	})
}

// listThemes prints the built-in themes: the name to pass to --theme or
// theme:, its display name (also accepted, quoted), aliases and a summary.
// indexThemeOf is a deck's theme for the index page: a .css path becomes
// one the index can read (it is relative to the deck).
func indexThemeOf(theme, deckPath string) string {
	if strings.HasSuffix(strings.ToLower(theme), ".css") {
		return render.ThemePath(theme, filepath.Dir(deckPath))
	}
	return theme
}

func listThemes(w io.Writer) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tLABEL\tALIASES\tABOUT")
	for _, n := range assets.ThemeNames() {
		if assets.UnlistedThemes[n] { // client work: still works by name, never listed
			continue
		}
		th := assets.Themes[n]
		al := strings.Join(assets.ThemeAliases(n), ", ")
		if al == "" {
			al = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", n, th.Label, al, th.About)
	}
	tw.Flush()
	fmt.Fprintln(w, "\nUse: si build --theme twilight decks/   (or theme: in front matter)")
	fmt.Fprintln(w, "A path to a .css file or an https:// URL also works as a theme.")
}

// writeThemeGallery writes one sample deck per built-in theme into dir, so that
// `si play dir` (or `si build dir`) shows a gallery: the same content rendered in
// every theme, linked from index.html. dir must not exist or be empty.
func writeThemeGallery(dir string) error {
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s exists and is not empty", dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, name := range assets.ThemeNames() {
		if assets.PrivateThemeOn(name) { // a private company theme: never in the gallery
			continue
		}
		md := assets.ThemeSample(name)
		if md == "" {
			md = strings.ReplaceAll(themeSample, "THEME", name)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(md), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// themeSample is one deck's worth of content exercising a theme's tokens and
// looks (headings, body, accent, code, a flow). THEME is the theme name.
const themeSample = "---\ntitle: THEME theme\ntheme: THEME\n---\n\n" + `# The THEME theme

The same sample deck, rendered in every built-in theme.

---

## Headings, text, and accent

- A bullet, and a [link](https://example.com)
- **Bold**, *italic*, and ` + "`inline code`" + `
- The accent colours bullets, links and the rule under headings

Points: Try it
- Press d to flip light/dark and see both palettes

---

## A flow, themed

` + "```stage\ndir: LR\nDraft --> Review --> Ship\ndot Draft..Ship 2s\n```" + `

- Boxes, arrows and the moving dot pick up the theme tokens

---

## Code

` + "```go\nfunc main() {\n\tfmt.Println(\"the THEME theme\")\n}\n```" + `

---

<!-- layout: big-number -->

**THEME**

one of the built-in themes.
`

func copyFile(src, dest string) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, raw, 0o644)
}

func firstOf(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

func guideKindOf(g *deck.Guide) string {
	switch {
	case g.IsBook():
		return "book"
	case g.IsSite():
		return "site"
	case g.IsCourse():
		return "course"
	}
	return "guide"
}

// newStarter writes a small starter of one type (si new <name> --type <kind>).
func newStarter(name, kind string, stdout, stderr io.Writer) int {
	kind = strings.ToLower(kind)
	if kind == "timeline" || kind == "timelines" {
		return newTimeline(name, stdout, stderr)
	}
	if kind == "course" || kind == "courses" { // the example course: every kind of lesson, a video included
		dir := strings.TrimSuffix(name, "/")
		if _, err := os.Lstat(dir); err == nil {
			fmt.Fprintf(stderr, "si: %s already exists; si new never overwrites\n", dir)
			return exitProblems
		}
		if err := writeExampleKind(dir, "course"); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: created %s/ (a course: _course.md, a reading, slides, a video, a lab, an instructor demo, quizzes)\n  si serve %s --open\n  si build %s -o %s-html\n", dir, dir, dir, dir)
		return exitOK
	}
	if kind == "sandbox" || kind == "sandbox-lab" { // a lab with its own Docker box: the lab, its files, a Dockerfile
		dir := strings.TrimSuffix(name, "/")
		if _, err := os.Lstat(dir); err == nil {
			fmt.Fprintf(stderr, "si: %s already exists; si new never overwrites\n", dir)
			return exitProblems
		}
		if err := writeExampleKind(dir, "sandbox"); err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si: created %s/ (lab.md with sandbox:, env/ copied into the box, a Dockerfile for your own image)\n  si sandbox host init   (once: the Colima VM the boxes run in)\n  si play %s/lab.md --open\n", dir, dir)
		return exitOK
	}
	if alias, ok := map[string]string{"slides": "deck", "tutorial": "guide", "reference": "book", "mindmap-3d": "mindmap3d", "code": "codeshow", "website": "site", "status-board": "status", "flashcards": "flashcard", "cards": "flashcard", "greetings": "greeting", "greeting-card": "greeting", "play": "playscript"}[kind]; ok {
		kind = alias
	}
	folder := studio.StarterFolder(kind)
	path := strings.TrimSuffix(name, "/")
	if !folder && !strings.HasSuffix(strings.ToLower(path), ".md") {
		path += ".md"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	cwd, _ := os.Getwd()
	created, open, linked, err := studio.WriteStarter(kind, abs, "", cwd)
	if err != nil {
		if errors.Is(err, studio.ErrStarterExists) {
			fmt.Fprintf(stderr, "si: %s already exists; si new never overwrites\n", path)
			return exitProblems
		}
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitUsage
	}
	rel := func(p string) string {
		if r, err := filepath.Rel(cwd, p); err == nil {
			return r
		}
		return p
	}
	for _, c := range created {
		fmt.Fprintf(stdout, "si: created %s\n", rel(c))
	}
	if linked != "" {
		fmt.Fprintf(stdout, "si: added it to %s\n", rel(linked))
	}
	cmd := "si serve"
	if kind == "deck" || kind == "infographic" || strings.HasPrefix(kind, "template:") {
		cmd = "si play"
	}
	fmt.Fprintf(stdout, "  edit %s, then: %s %s\n", rel(open), cmd, rel(filepath.Dir(open)))
	return exitOK
}

// fixComponents runs deck.FixComponents over every markdown file under the
// paths (folders starting with _ or . are skipped: backups, partial builds).
func fixComponents(paths []string, write bool, stdout, stderr io.Writer) int {
	total := 0
	for _, root := range paths {
		err := filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				if p != root && (strings.HasPrefix(e.Name(), "_") || strings.HasPrefix(e.Name(), ".") || e.Name() == "node_modules") {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(strings.ToLower(p), ".md") {
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out, n := deck.FixComponents(string(raw))
			if out == string(raw) {
				return nil
			}
			var parts []string
			for _, k := range []string{"highlight", "badge", "logo", "cards"} {
				if n[k] > 0 {
					parts = append(parts, fmt.Sprintf("%d %s", n[k], k))
					total += n[k]
				}
			}
			fmt.Fprintf(stdout, "%s: %s\n", p, strings.Join(parts, ", "))
			if write {
				return os.WriteFile(p, []byte(out), 0o644)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
	}
	switch {
	case total == 0:
		fmt.Fprintln(stdout, "si fix: nothing to change")
	case write:
		fmt.Fprintf(stdout, "si fix: %d change(s) written\n", total)
	default:
		fmt.Fprintf(stdout, "si fix: %d change(s); run again with --write to apply them\n", total)
	}
	return exitOK
}

// playTerminal presents a deck in the terminal (si play deck.md --terminal),
// runs its teleprompter (--notes), or prints one slide (--dump N --size WxH).
func playTerminal(src string, o *options, stdout, stderr io.Writer) int {
	if fi, err := os.Stat(src); err == nil && fi.IsDir() {
		return usageErr(stderr, "play --terminal needs a deck file (talk.md), not a folder")
	}
	opt := tui.Options{Theme: o.theme, Notes: o.notes, Addr: o.addr, Speaker: o.speaker}
	if o.dump > 0 {
		var w, h int
		if _, err := fmt.Sscanf(o.size, "%dx%d", &w, &h); err != nil || w < 20 || h < 8 {
			return usageErr(stderr, "--size wants WIDTHxHEIGHT, at least 20x8 (e.g. 100x30)")
		}
		out, err := tui.Dump(src, o.dump, w, h, opt)
		if err != nil {
			fmt.Fprintf(stderr, "si: %v\n", err)
			return exitProblems
		}
		fmt.Fprintln(stdout, out)
		return exitOK
	}
	if err := tui.Play(src, opt); err != nil {
		fmt.Fprintf(stderr, "si: %v\n", err)
		return exitProblems
	}
	return exitOK
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// printVersion is `si --version`; verbose adds the build, the links and the
// open-source parts si is built with (the About of the CLI).
func printVersion(w io.Writer, verbose bool) {
	fmt.Fprintln(w, "si", version)
	if !verbose {
		return
	}
	commit, date := brand.Build()
	fmt.Fprintf(w, "%s\n%s\n\n%s\n\n", brand.Name, brand.Tagline, brand.About)
	if commit != "" {
		fmt.Fprintf(w, "build      %s %s\n", commit, date)
	}
	fmt.Fprintf(w, "website    %s\ngithub     %s\nreport     si report\nreleases   %s\n\nbuilt with\n", brand.Site, brand.Repo, brand.Pages["releases"])
	for _, c := range brand.Credits {
		fmt.Fprintf(w, "  %-11s %-8s %s\n", c.Name, c.License, c.Note)
	}
	for _, n := range assets.PrivateThemes() { // only where a private theme is switched on
		if notice := brand.ThemeNotices[n]; notice != "" {
			fmt.Fprintf(w, "\ntheme %s: %s\n", n, notice)
		}
	}
	fmt.Fprintf(w, "\n%s · %s\n", brand.Copyright, brand.License)
}

// loadPrivateThemes reads si.conf (the user's, then the project's beside the
// last argument) before any theme name resolves, so its private-themes: key
// switches those themes on for this run. SI_PRIVATE_THEMES needs nothing here.
func loadPrivateThemes(o *options) {
	dir := "."
	if len(o.args) > 0 {
		dir = o.args[len(o.args)-1]
		if st, err := os.Stat(dir); err == nil && !st.IsDir() {
			dir = filepath.Dir(dir)
		}
	}
	config.Load(o.conf, filepath.Join(dir, "si.conf"))
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// handoutMode names a handout layout ("grid" is an older name of "slides"),
// or "" for none.
func handoutMode(v string) string {
	switch v {
	case "slides", "grid":
		return "slides"
	case "lines", "points", "notes":
		return v
	}
	return ""
}

// fileURL is a file:// URL for a local path: file:///Users/… on a Mac and
// file:///C:/… on Windows (file://C:/… names a host "C:", and Chrome loads nothing).
func fileURL(path string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + p
}

// mergeIndex keeps the entries of out/index.html (an earlier build) whose
// page is still there, then this build's: building two files one after the
// other into one folder lists both.
func mergeIndex(out string, entries []render.IndexEntry) []render.IndexEntry {
	old, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		return entries
	}
	now := map[string]bool{}
	for _, e := range entries {
		now[e.Href] = true
	}
	var kept []render.IndexEntry
	for _, e := range render.IndexEntries(old) {
		if now[e.Href] || strings.Contains(e.Href, "://") {
			continue
		}
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(e.Href))); err == nil {
			kept = append(kept, e)
		}
	}
	return append(kept, entries...)
}

// absOr is p made absolute, or p when that fails.
func absOr(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// dist is si dist <src>: the build to hand out. si build into dist/ (or -o)
// with every deck voiced for auto-play (--voice picks the engine; else the
// deck's voice: or si.conf's), and with --zip the folder as
// dist-zip/<name>.zip beside it.
func dist(src string, o *options, stdout, stderr io.Writer) int {
	if o.output == "" {
		o.output = "dist"
	}
	if o.autoplay == "" {
		o.autoplay = "files"
	}
	zipIt := o.zip
	o.zip = false
	if o.container && o.serveAs != "site" && o.serveAs != "live" {
		return usageErr(stderr, fmt.Sprintf("--serve %q: use site (the built pages) or live (the sources)", o.serveAs))
	}
	if code := buildAndVoice(src, o, stdout, stderr); code != exitOK {
		return code
	}
	if o.container {
		if code := containerize(src, o, stdout, stderr); code != exitOK {
			return code
		}
	}
	if !zipIt {
		return exitOK
	}
	dir := filepath.Join(filepath.Dir(filepath.Clean(o.output)), "dist-zip")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(stderr, "si: --zip: %v\n", err)
		return exitProblems
	}
	zp, err := zipDir(o.output, filepath.Join(dir, strings.TrimSuffix(filepath.Base(absOr(src)), ".md")+".zip"))
	if err != nil {
		fmt.Fprintf(stderr, "si: --zip: %v\n", err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "  %-40s (zip, %d KB)\n", filepath.ToSlash(zp), fileKB(zp))
	return exitOK
}
