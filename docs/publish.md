# si publish

`si publish` mails a page to people (its text in the mail, Markdown and PDF attached, or links from an
S3, Cloud Storage or Azure bucket), sends a deck or an article to LinkedIn, dev.to, Hashnode, Ghost or
WordPress, a course to Skilljar, and a filmed video to YouTube or Instagram. It is
always a **dry run** (it prints the exact requests, secrets masked) unless you
add `--yes`. Logins live in your own si.conf, `~/.si/si.conf`, as
`publish.<service>.<field>:` lines beside your other settings (the file mode
0600, never in the repo; a project si.conf with one is ignored with a
warning). `si publish login` writes them, `si publish logout` removes them.
A `publish.json` from si 6.4.0 or earlier is read once and moved into si.conf.
Stdlib only, no SDKs.

```
# ~/.si/si.conf
theme: slate
publish.instagram.token: EAA…
publish.instagram.user_id: 1784…
publish.youtube.refresh_token: 1//…
```

```bash
si publish talk.md --to linkedin                  # dry run: a document post with the deck's PDF
si publish talk.md --to linkedin --yes            # send it (renders the PDF with headless Chrome first)
si publish article.md --to linkedin --url https://me.dev/retry --yes   # a link post
si publish article.md --to linkedin --copy        # the article as rich text on the clipboard (macOS)
si publish article.md --to linkedin --assist      # post assist: a window with the article editor filled in
si publish article.md --to medium                 # Medium is always post assist (no API for new accounts)
si publish article.md --to devto --base-url https://me.dev/retry      # dry run; a draft unless --public
si publish article.md --to hashnode --canonical https://me.dev/retry --yes
si publish article.md --to ghost --yes             # a draft on your Ghost site; --public publishes
si publish article.md --to wordpress --yes         # a draft on your WordPress site
si publish web-course --to skilljar   # a course; see below
si publish videos/flash-cards                      # a video folder's post.md: every platform in its to:
si publish videos/flash-cards --to instagram --yes # only Instagram (a post, or an older instagram.txt / youtube.txt)
si publish talk.md --to email --mail-to ben@acme.test --pdf --yes   # HTML + PDF by mail; see Email
si publish login email|linkedin|devto|hashnode|ghost|wordpress|skilljar|youtube|instagram …   # see below
si publish logout [email|s3|gcs|azure|linkedin|devto|hashnode|ghost|wordpress|skilljar|youtube|instagram]
```

## What is sent

| Source | `--to linkedin` | `--to devto` | `--to hashnode` | `--to ghost` | `--to wordpress` |
|---|---|---|---|---|---|
| deck | document post: the deck as PDF (a swipeable carousel in the feed), text from `linkedin:` / `description:` / the title | — | — | — | — |
| article, guide page, page | link post to `--url` (or `canonical:`); `--copy` for LinkedIn's article editor | article (draft unless `--public`), tags from `tags:` (first 4), `canonical_url` | post, tags from `tags:`, `originalArticleURL`, subtitle from `description:` | post as HTML (draft unless `--public`), tags, excerpt, `canonical_url` | post as HTML (draft unless `--public`), excerpt |

The article body is the Markdown with its includes expanded and the title
heading dropped. Relative links and images become absolute against
`--base-url` (where the article's files are online, e.g. the `si build`
output you deployed); without it si warns about every relative image.

Front matter keys: `linkedin:` (the post text), `tags:` (comma-separated),
`canonical:` (the original URL), `cover:` (the picture of a LinkedIn link
post; default: the article's first local PNG, JPEG or GIF). The picture goes
up through the Images API (`POST /rest/images?action=initializeUpload`, then
a `PUT` of the bytes) and the post's `content.article.thumbnail` is its
`urn:li:image:…`.

## Email (SMTP, plain or XOAUTH2; 6.12.0)

Step by step for Gmail, Outlook and Microsoft 365, iCloud, Yahoo, Fastmail,
any SMTP server, and the S3, Cloud Storage and Azure buckets:
[Send by email](site/features/email.md) (on the docs site under Greeting
cards › Send by email).

`--to email` puts the page's text in the mail itself (plain mail HTML: a
card's front, inside, back, To and From; a deck's slide headings and bodies,
never `Notes:` or `Points:`; no pictures, no scripts, which mail apps drop)
and attaches `<title>.md` (a card of a `--for` list gets its own `to:` and
`from:`) and, with `--pdf`, `<title>.pdf`; one mail per person, through your
own mail server. The animated page itself goes only as a link
(`--upload`), since mail apps run no scripts. A greeting card with `--gif`
moves in the mail anyway: si films it opening (as `si build card.md --gif`)
and shows the looping GIF above the text (an inline `cid:` picture, about
1 MB; needs Chrome and ffmpeg). Stdlib `net/smtp`: port 465 is TLS from the first byte, any other
port must offer STARTTLS before si sends a login (only localhost may skip
it).

```bash
si publish talk.md --to email --mail-to ben@acme.test            # dry run: server, login, headers, files, body
si publish talk.md --to email --mail-to ben@acme.test,cy@acme.test --pdf --yes
si publish card.md --to email --for people.csv --subject "For {name}" --message "Hi {name}!" --gif --yes
si publish talk.md --to email --mail-to ben@acme.test --upload gcs --link-days 3 --yes
```

`people.csv` has an `email` column; `name` makes the address `Name <email>`;
every column fills `{column}` in `--subject` and `--message`. For a greeting
card the same CSV makes each person's own card (the `si build --for`
columns).

**Logins.** Plain (an app password):

```bash
si publish login email --url smtp.fastmail.com:587 --user me@acme.test --token "<app password>" [--from "Me <me@acme.test>"]
si publish login email --url smtps://smtp.mail.me.com --user me@icloud.com --token "<app-specific password>"
```

XOAUTH2, through the provider's consent page on a loopback redirect
(`--port`, default 8723), with PKCE; si keeps the refresh token and gets a
fresh access token on every run:

- **Gmail**: a Google Cloud *Desktop app* OAuth client (the YouTube one works
  too), the scope `https://mail.google.com/` on its consent screen; its JSON
  in `~/.si/google-client.json` (or `--client-file`).
  `si publish login email --provider gmail --user me@gmail.com`.
- **Microsoft 365 / Outlook**: an Entra app registration with a *Mobile and
  desktop* redirect `http://localhost` and the delegated permission
  `SMTP.Send`; SMTP AUTH turned on for the mailbox.
  `si publish login email --provider outlook --user me@acme.test --client-id <app id>`
  (`--client-secret` only for a confidential client). Microsoft hands out a
  new refresh token each time; si keeps it.

**Settings** (`~/.si/si.conf`, written by the login, or by hand):

```
publish.email.host: smtp.fastmail.com
publish.email.port: 587
publish.email.user: me@acme.test
publish.email.password: abcd efgh ijkl mnop
publish.email.from: Me <me@acme.test>
# or, for XOAUTH2:
publish.email.provider: gmail          # gmail | outlook: sets host and port
publish.email.client_id: …
publish.email.client_secret: …
publish.email.refresh_token: …
```

Gmail with an app password, by hand (no host or port needed; a password and
no refresh token means a plain login on the provider's server):

```
publish.email.provider: gmail
publish.email.user: me@gmail.com
publish.email.password: abcd efgh ijkl mnop
```

Environment variables win over them: `SI_EMAIL_HOST`, `SI_EMAIL_PORT`,
`SI_EMAIL_USER`, `SI_EMAIL_PASSWORD`, `SI_EMAIL_FROM`, `SI_EMAIL_PROVIDER`,
`SI_EMAIL_CLIENT_ID`, `SI_EMAIL_CLIENT_SECRET`, `SI_EMAIL_REFRESH_TOKEN`, and
`SI_EMAIL_TOKEN` (a ready access token, for CI; never stored).

**Limits.** A mail over 25 MB is refused (`--force` to try anyway); at most
100 mails a run (`--force`), one a second. Some company gateways hold `.html`
attachments: send `--pdf` too, or a link.

### Big files: links from a bucket (`--upload s3|gcs|azure`)

The files go to `si/<random>/<name>` in the bucket and the mail carries a
signed read link that lasts `--link-days` (1–7; 7 is SigV4's limit), so the
bucket stays private. Each file is uploaded once, whoever it goes to.

| `--upload` | Settings (si.conf) | Environment | Signing |
|---|---|---|---|
| `s3` | `publish.s3.bucket`, `region` (us-east-1), `key`, `secret`, `endpoint` (R2, MinIO; path style) | `SI_S3_BUCKET`, `AWS_REGION` / `AWS_DEFAULT_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `SI_S3_ENDPOINT` | SigV4 PUT, presigned GET |
| `gcs` | `publish.gcs.bucket`, `key`, `secret`: an HMAC key (Cloud Storage › Settings › Interoperability) | `SI_GCS_BUCKET`, `SI_GCS_KEY`, `SI_GCS_SECRET` | SigV4 on `storage.googleapis.com` (region `auto`) |
| `azure` | `publish.azure.account`, `key` (an access key), `container` | `AZURE_STORAGE_ACCOUNT`, `AZURE_STORAGE_KEY`, `SI_AZURE_CONTAINER` | Shared Key PUT (Block Blob), a read-only service SAS (`sp=r`, `spr=https`) |

The key needs only write access to the bucket; the link reads one object.
A single PUT takes up to 5 GB (S3, GCS) or 5000 MiB (Azure).
`si publish logout email s3 gcs azure` removes the lines.

## LinkedIn (checked 2026-11-07)

- **App**: create one at linkedin.com/developers, add the products *Share on
  LinkedIn* (scope `w_member_social`) and *Sign In with LinkedIn using
  OpenID Connect* (scopes `openid profile`, to learn your member id).
- **Login**: `si publish login linkedin --client-id ID --client-secret SECRET`
  (or `SI_LINKEDIN_CLIENT_ID` / `SI_LINKEDIN_CLIENT_SECRET`) runs the
  3-legged OAuth flow: si opens
  `https://www.linkedin.com/oauth/v2/authorization` and waits on
  `http://localhost:8723/callback` (`--port` changes it; the app must list
  that exact redirect URL), checks `state`, exchanges the code at
  `/oauth/v2/accessToken`, then reads your id from `GET /v2/userinfo` (`sub`
  → `urn:li:person:<sub>`). Access tokens last **60 days**; refresh tokens are
  only for approved partners, so log in again when si says it expired.
  Alternatively `--token <token>` stores a token from the developer portal's
  token generator (with the same three scopes).
- **Headers** on every REST call: `Authorization: Bearer …`,
  `Linkedin-Version: 202610` (YYYYMM; `SI_LINKEDIN_VERSION` overrides; LinkedIn
  sunsets a version about a year after release), `X-Restli-Protocol-Version: 2.0.0`.
- **Document post** (the deck): `POST /rest/documents?action=initializeUpload`
  with `{"initializeUploadRequest":{"owner":"urn:li:person:…"}}` → `uploadUrl`
  and `urn:li:document:…`; `PUT` the PDF to `uploadUrl` (PDF, PPT(X), DOC(X);
  at most 100 MB and 300 pages); then `POST /rest/posts` with
  `content.media {title, id}`. Organic "carousel" posts are not in the API
  (carousels are sponsored only); a document post shows as the swipeable
  carousel in the feed.
- **Link post** (an article): `POST /rest/posts` with
  `content.article {source, title, description}`. The API does not scrape the
  page, so the title and description come from the front matter; there is no
  thumbnail unless one is uploaded (not done).
- The post id comes back in the `x-restli-id` header; si prints
  `https://www.linkedin.com/feed/update/<id>/`.
- `commentary` uses LinkedIn's "little" text format: si escapes
  `| { } @ [ ] ( ) < > * _ ~ \` so the text shows as written (hashtags stay).
- There is no API for LinkedIn articles (newsletters); `--assist` fills the
  editor for you (below), `--copy` puts the article on the clipboard as rich
  text to paste into it yourself.

## Post assist (`--assist`: LinkedIn articles, Medium)

For editors with no API for standard members, si does the typing and you do
the publishing:

1. si opens a Chrome window on its own profile, `~/.si/assist/<site>`, and
   the editor (linkedin.com/article/new, medium.com/new-story).
2. You log in there if it asks: only the first time, the window keeps its
   login. si never sees, asks for or stores your password.
3. si types the title and pastes the article as rich text (headings, bold,
   lists, links, code; a real paste, so the editor takes it as yours).
   Pictures online (or made absolute with `--base-url`) go in with it; local
   ones are listed for you to add.
4. You read it, add a cover or tags, and press **Publish**. si never does,
   and stops when you close the window.

Logging in by script, with a stored password, is what gets accounts
restricted (both sites' terms forbid automated use), breaks on two-factor
checks and keeps a secret si should not hold; assist avoids all three. The
paste replaces what your clipboard held. If an editor changes and refuses
the paste, si says so and the article is on the clipboard to paste by hand.

## dev.to (Forem API)

`POST https://dev.to/api/articles`, header `api-key: <key>` (create it at
dev.to/settings/extensions; `si publish login devto --token KEY`), body
`{"article":{"title","body_markdown","published","tags","canonical_url","description"}}`.
`tags` is a comma-separated string of at most 4. `published: false` keeps a
draft (si's default; `--public` publishes). There is no image upload
endpoint: images must be absolute URLs (`--base-url`). 201 returns the
article with its `url`.

## Hashnode (GraphQL)

`POST https://gql.hashnode.com`, header `Authorization: <personal access
token>` (hashnode.com/settings/developer). Since 2026 **every API request
needs a Pro plan on the publication** (free API access was retired). Login:
`si publish login hashnode --token PAT --url https://yourblog.hashnode.dev`
looks the blog up once with `publication(host:) { id }`. Publishing runs the
`publishPost(input: PublishPostInput!)` mutation with `title`,
`contentMarkdown`, `publicationId`, `tags [{slug,name}]`, `subtitle`,
`originalArticleURL` and returns `post { id url }`. `publishPost` publishes
immediately (there is no draft flag on it).

## Ghost (Admin API)

`POST <site>/ghost/api/admin/posts/?source=html` with `Accept-Version: v5.0`
and `Authorization: Ghost <token>`. The token is a JWT si makes for each
request from the Admin API key (`id:secret`, Settings › Integrations › Add
custom integration): HS256 with the hex-decoded secret, header `kid` = the
id, payload `iat`, `exp` five minutes later and `aud: /admin/`. The body is
`{"posts":[{title, html, status, custom_excerpt, canonical_url, tags}]}`;
`source=html` has Ghost convert the HTML. A draft unless `--public`
(`status: published`). Login: `si publish login ghost --url https://site
--token <Admin API key>` (si checks the key's shape; it is not sent until you
publish).

## WordPress (REST API)

`POST <site>/wp-json/wp/v2/posts` with basic auth: your user name and an
**application password** (Users › Profile › Application Passwords; WordPress
5.6+, over HTTPS). The body is `{title, content, status, excerpt}`: `content`
is the article as HTML, `status` `draft` unless `--public` (`publish`). Tags
are not sent: the API wants tag ids; si notes it. Login: `si publish login
wordpress --url https://site --user you --token "abcd efgh ijkl …"`.

## Skilljar (REST API, checked 2026-11-14)

A course folder (`_course.md`) goes to Skilljar:

```bash
si publish login skilljar --token <API key>      # Skilljar dashboard: Organization settings, API Credentials
si publish web-course --to skilljar           # dry run
si publish web-course --to skilljar --yes     # uploads the videos and packages
si publish web-course --to skilljar --base-url https://files.example.com/web-course/ --yes   # or: Skilljar fetches them
```

Built from Skilljar's public OpenAPI description
(<https://api.skilljar.com/docs/>, spec at
<https://api.skilljar.com/docs/schema.yml>) and its getting-started article
(<https://support.gainsight.com/Skilljar/Develop_and_Customize/API/Getting_started_with_the_Skilljar_API>):

- Base URL `https://api.skilljar.com/v1`; HTTP Basic with the API key as the
  user name and an empty password; JSON in and out.
- `POST /courses` (`title`, `short_description`,
  `enforce_sequential_navigation: false`, `manual_course_time` from
  `duration:`, 15 characters at most), then `PATCH /courses/{id}` on the next
  publish. Skilljar has no course level field, so `level:` is not sent.
- Lessons are one ordered list per course: `POST /lessons` with `course_id`,
  `title`, `order`, `type`, `time_seconds`; `PATCH /lessons/{id}` on the next
  publish; `DELETE /lessons/{id}` for a lesson no longer in the course.
- A module is a `SECTION` lesson; a reading is an `HTML` lesson
  (`content_html`: the page's text, pictures inlined); a video is an `ASSET`
  lesson (`POST /assets` with `content_url`, then `content_asset_id`); a
  slides, lab or quiz lesson, and a reading with a quiz in it, is a
  `WEB_PACKAGE` lesson (`POST /web-packages` with `content_url` and
  `web_package: {title, redirect_on_completion, sync_completion}`, then
  `content_web_package_id`): a SCORM 1.2 zip of that one page.
- **A temporary tunnel (6.9.4, the default with `cloudflared`).** Skilljar's
  upload endpoint sits behind an nginx body limit that refuses real videos
  (413, issue #51), and the dashboard's signed S3 upload is a private API
  that needs a browser session. So si serves `<course>/.si/publish/skilljar/`
  on a loopback port behind a Cloudflare quick tunnel, under a random
  128-bit path (files only, no listing, GET and HEAD), creates each asset and
  web package from that `content_url`, polls `GET /assets/{id}` or
  `GET /web-packages/{id}` until its `download_url` is set (Skilljar has the
  file), and only then closes the tunnel.
- **Files first, then the course.** Every video and package is sent before
  `POST /courses`, so a failed file leaves no empty course; the ids of those
  already made are saved and reused on the next run.
- **Uploads (6.9.3, without `cloudflared`).** si writes each video and package into
  `<course>/.si/publish/skilljar/` (in a dry run too) and uploads it: `POST
  /assets` as `multipart/form-data` with `file` and `asset.name`,
  `asset.sync_completion`, `asset.aspect_ratio` (the spec: "Accepts a file
  or remote file URL"). `POST /web-packages` takes only a URL, so a package
  is uploaded as an asset first; si waits for `GET /assets/{id}` to give its
  signed `download_url` (valid one hour) and makes the web package from it.
  Nothing has to be online. The multipart field names follow the spec's
  Django REST framework conventions and are not yet checked on a real
  account.
- **`--base-url`**: Skilljar fetches each video and package from
  `content_url` instead; put that folder online at that address first.
- **`--file-urls urls.txt`** (#57): one `<file> <https://url>` line per
  file in `.si/publish/skilljar/` (blank lines and `#` comments skipped);
  each becomes that file's `content_url`, so it can be a signed URL of a
  private bucket (`gcloud storage sign-url`, `aws s3 presign`). A file
  without a line takes its `--base-url` address or is refused before
  anything is sent. Neither option starts a tunnel. Recommended behind a
  company proxy (a shared egress address hits Cloudflare's per-address
  quick-tunnel limit: `429`, or a tunnel whose name never resolves) and in
  CI; the full GCS example is in RULES.md, "Publish to SkillJar".
- **When the tunnel fails** si says so and names `--base-url` and
  `--file-urls`. A direct upload of large files is not possible: Skilljar's
  upload endpoint refuses them (413, #51).
- Ids are kept in `<course>/.si/publish/skilljar.json` (the course, each
  lesson, each asset or package with its file's SHA-256), so a re-publish
  updates in place and fetches only the files that changed. Instructor demos
  are never published. A re-run recovers when the ids no longer match
  Skilljar (6.9.5): a course deleted in the dashboard (404) is created again
  with its lessons, a lesson deleted there is created again, and a lesson
  whose kind changed (Skilljar fixes a lesson's type once it exists) is
  deleted and created again. Removing `skilljar.json` by hand is never
  needed.
- **A domain (6.9.6, #53).** `--domain academy.example.com` also publishes
  the course to that domain once it is sent (`POST
  /domains/{name}/published-courses`), or updates the publication already
  there; `--slug web-101` sets its URL path (Skilljar takes lowercase
  words joined by `-`, at least two; si refuses any other before sending)
  and `--catalog` shows it in the catalog (`hidden: false`). The course goes
  as `{"course": {"id": …}}` (6.9.8). Without `--domain`, publish it in the dashboard
  or with `si skilljar publish`.

### Into an existing course: `--course-id` (6.10.0, #56)

To replace a course that is already in Skilljar (its URL, its domains, the
learning paths that list it, its enrolments and certificates all keep
pointing at it), publish into it by its id instead of making a new one:

```bash
si skilljar get 1abc23def --json > before.json     # a backup of what it holds
si publish web-course/ --to skilljar --course-id 1abc23def --domain academy.example.com   # dry run: the plan
si publish web-course/ --to skilljar --course-id 1abc23def --domain academy.example.com --yes
```

si first says what it will change: the course, every domain it is live on
(learners there see the new curriculum at once), the lessons it keeps and the
ones it removes. A lesson already there with the same title and kind as a
built one is kept and updated, so its id and the learners' progress stay;
the others there are deleted once the new lessons are in. Running it again
updates the same lessons, with or without `.si/publish/skilljar.json` (a
fresh CI checkout matches by title and kind again). A course id that is not
there is an error: si never makes a new course in its place. The course's
title and descriptions become the ones in `_course.md`.

### Managing courses from CI: `si skilljar` (6.9.6, #53)

With only si and the API key a CI job can see what is in Skilljar, publish
a course to a domain, and retire one. A `<course>` is a course folder (its
id read from `.si/publish/skilljar.json`) or a Skilljar course id.

```bash
si skilljar list [--json]                       # every course: id, last change, title
si skilljar get web-course/ [--json]            # its lessons, and each domain it is on: slug, address
si skilljar publish web-course/ --domain academy.example.com [--slug web-101] [--catalog] --yes
si skilljar unpublish web-course/ --domain academy.example.com --yes   # off that domain; the course stays
si skilljar rm web-course/ --yes                # deletes the course and its drafts; cannot be undone
```

`list` and `get` only read (`GET /courses`, `/lessons?course_id=`,
`/domains`, `/domains/{name}/published-courses?course__id=`). `publish`,
`unpublish` and `rm` are dry runs that print their requests unless `--yes`.
`rm` on a folder clears the course and lesson ids in `skilljar.json` but
keeps the sent files' ids, so the next `si publish` makes a new course
without sending the videos again. A pipeline should gate `unpublish` and
`rm` behind a person's approval; si never removes a course because a source
file disappeared.

**Needs a check against a real account.** The client follows the published
spec and is tested against fakes only. The spec does not list the values of
a web package's or asset's processing `state`, so si does not wait for
processing; it does not say whether a `SECTION` must come first or whether
`order` must be contiguous (si sends 1, 2, 3 … with each section before its
lessons). Old assets and packages are left in Skilljar after a changed file
is fetched again (the API refuses to delete one still in use).

Preview before publishing: `si play --skilljar web-course/` serves the same
build as Skilljar's learner view (course page, curriculum, HTML, video and
SCORM lessons, progress, previous and next), from a temporary folder: the
course is never written to and nothing is sent.

## Posts (`type: post`)

A video folder's `post.md` (or `post.adoc`, RULES §27, Publish a video)
says where the video goes (`to: youtube, instagram`) and what each platform
shows. `si publish <folder>` sends it to every platform in `to:`, one after
the other; `--to` picks platforms for one run. Each platform gets the shared
text plus its own `## YouTube` / `## Instagram` section. si checks the post
first (the same checks as `si check`) and sends nothing when it has a
problem. A platform that fails does not stop the next. Instagram cannot
schedule, so a `publish:` date still ahead skips it with a reminder.

After a platform takes the video, si writes its link into the post
(`youtube:`, `instagram:`, and `youtube-thumbnail:`, the first 12 letters of
the picture's SHA-256). A later run sends a posted platform only what is new:
a thumbnail added or changed goes to `thumbnails/set` for the recorded video;
nothing else is sent. `--again` uploads the video once more.

## YouTube (Data API v3, checked 2026-12-03)

`si publish <folder> --to youtube` reads the folder's `youtube.txt` (RULES
§27, Publish to YouTube) and makes three requests:

1. `POST /upload/youtube/v3/videos?uploadType=resumable&part=snippet,status`:
   title, description, tags, category 28 (Science & Technology), language
   `en`, and the status: `private` with `publishAt` when PUBLISH has a date,
   else `public` (`--private` forces private).
2. `PUT` the file to the upload address YouTube answers with (one request,
   with a progress bar in a terminal).
3. `POST /upload/youtube/v3/captions?uploadType=multipart&part=snippet`: the
   `.srt` from `Subtitles:`, language `en`.
4. `POST /upload/youtube/v3/thumbnails/set?videoId=…`: a post's `thumbnail:`
   picture (PNG or JPEG, at most 2 MB). YouTube refuses custom thumbnails
   until the channel is verified (youtube.com/verify).

The login (`si publish login youtube`) is the OAuth flow for installed apps:
Google's consent page, the answer on `http://127.0.0.1:8723/callback`
(`--port`), PKCE, `access_type=offline` and `prompt=consent` so a refresh
token comes back. si stores the client id, secret and refresh token in
si.conf (`publish.youtube.client_id:`, `client_secret:`, `refresh_token:`) and gets a fresh access token before each upload.

Set up once, in the Google Cloud console, with the account that owns the
channel:

1. A project; APIs & Services › Library › **YouTube Data API v3** › Enable.
2. Google Auth Platform: app name, support email, audience **External**;
   Data access: the scopes `…/auth/youtube.upload` and
   `…/auth/youtube.force-ssl`; Audience: **Publish app** (in "Testing" the
   refresh token dies after 7 days). Google shows "unverified app" at the
   login: Advanced › Go to the app.
3. Clients › Create client › **Desktop app** › Download JSON to
   `~/.si/youtube-client.json` (`chmod 600`).

**Private until the audit.** YouTube locks every video uploaded through a
project that has not passed its API audit as private. Ask for the audit with
the YouTube API Services Audit and Quota Extension Form. Until it passes, a
video si uploads cannot be made public, not even in YouTube Studio, so upload
public videos by hand in Studio. The default quota
(10,000 units a day) covers about six uploads a day.

## Instagram (Graph API v27.0, checked 2026-12-19)

`si publish <folder> --to instagram` reads the folder's `instagram.txt`, or
its `youtube.txt` (RULES §27, Publish to Instagram), and posts the video as a
Reel in four steps:

1. `POST /{account id}/media` with `media_type: REELS`, `upload_type:
   resumable`, the caption and `share_to_feed: true`. Instagram answers with a
   container id and an upload address on `rupload.facebook.com`. si refuses
   any other host, so the token never goes anywhere else.
2. `POST` the file to that address in one request, with the headers
   `Authorization: OAuth <token>`, `offset: 0` and `file_size` (a progress bar
   in a terminal). Meta's upload server often refuses the first upload into a
   new container (`400 ProcessingFailedError`, marked not retriable) and takes
   the same bytes on the next try, so si sends them up to 3 times, 3 s apart.
   It refuses for good a video outside the Reels spec: si films with AAC
   audio at 128 kbps, 48 kHz and a keyframe every 2 seconds.
3. `GET /{container id}?fields=status_code,status` every 5 seconds until
   `FINISHED` (`ERROR` or `EXPIRED` stop with Instagram's reason).
4. `POST /{account id}/media_publish` with `creation_id`, then the post's
   `permalink`.

The login (`si publish login instagram --user-id ID --token TOKEN`) checks
the pair with `GET /{account id}/content_publishing_limit` (it prints how many
of the day's API posts are used) and only then saves it in `~/.si/si.conf` as
`publish.instagram.token:` and `publish.instagram.user_id:`. Never put the
token in a project's si.conf or a repository.

Set up once, with the Facebook account that manages the Instagram account:

1. The Instagram account is a professional account (Business or Creator)
   linked to a Facebook Page.
2. A Meta app (developers.facebook.com) with the Instagram API and **Facebook
   Login for Business**; you are an admin of the app, so posting to your own
   account needs no App Review.
3. In the Graph API Explorer, a user token with `instagram_basic`,
   `instagram_content_publish` and `pages_show_list` (plus
   `pages_read_engagement`); `GET /me/accounts?fields=instagram_business_account`
   gives the account id (`1784…`).
4. Check the token's life with `GET /debug_token?input_token=…`:
   `expires_at: 0` never expires (a Page token made from a long-lived user
   token). A short-lived token stops after an hour or two; swap it for a
   long-lived one before `si publish login instagram`.

A token from **Instagram Login** (`IGAA…`, `graph.instagram.com`) cannot send
a local file: Instagram fetches the video from a public URL instead. si does
not support that kind yet.

## Tests

`internal/publish` tests every provider against `httptest` fake servers
(headers, payload shapes, the upload chain, errors, OAuth state, dry runs that
send nothing and mask secrets, the 0600 credentials file). Nothing in the test
suite talks to a real service.
