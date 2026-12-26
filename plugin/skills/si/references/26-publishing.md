# 26. Publishing

`si publish` mails a page to people (below), posts a deck to LinkedIn as a document post (the deck as PDF,
which the feed shows as a swipeable carousel) and an article to LinkedIn as a
link post, or to dev.to, Hashnode, Ghost or WordPress. It is a **dry run** that prints the exact
requests unless you add `--yes`.

```markdown
---
title: The Thursday Promise
description: How one order crosses five hand-offs and still arrives on Thursday.
linkedin: Our checkout keeps a promise across five hand-offs. Here is how, in 22 slides. #logistics #retries
tags: go, reliability, payments
canonical: https://northwind.dev/talks/thursday
---
```

```bash
si publish talk.md --to linkedin                 # dry run
si publish talk.md --to linkedin --yes           # renders the PDF, uploads, posts
si publish article.md --to devto --base-url https://northwind.dev/retry --yes   # a draft; --public publishes
si publish article.md --to linkedin --url https://northwind.dev/retry --yes
si publish article.md --to ghost --yes           # a draft on your Ghost site; --public publishes
si publish article.md --to wordpress --public --yes
si publish article.md --to linkedin --copy       # rich text for LinkedIn's article editor
si publish login linkedin --client-id ID --client-secret SECRET   # or --token
si publish logout
```

- The post text is `linkedin:`, else `description:`, else the title.
- An article's body is its Markdown with includes expanded and the title
  heading dropped; relative links and images become absolute against
  `--base-url` (si warns about each relative image without it).
- Ghost and WordPress get the article as HTML (si renders the Markdown).
- `tags:` go to dev.to (the first four), Hashnode and Ghost (WordPress wants
  tag ids, so add them there); `canonical:` (or
  `--canonical`) becomes `canonical_url` / `originalArticleURL`, and is the
  link of a LinkedIn link post when `--url` is not given.
- A LinkedIn link post carries a picture: `cover:` (a PNG, JPEG or GIF next
  to the article, e.g. `cover: ../assets/dusk.jpg`), else the article's first
  local picture. si uploads it through LinkedIn's Images API first; the dry
  run shows that request and the `thumbnail` it attaches.
- Logins are stored in your config dir with mode 0600, never in the repo.
  LinkedIn logins last 60 days; the Hashnode API needs a Pro plan. Ghost:
  `si publish login ghost --url https://site --token <Admin API key>`;
  WordPress: `si publish login wordpress --url https://site --user you
  --token "<application password>"`.

### Send by email

`si publish <page> --to email` puts the page's text in the mail itself (a
card's front, inside and back; a deck's slide headings and bodies, never its
`Notes:` or `Points:`) and attaches its Markdown; `--pdf` attaches its PDF
too. Mail apps run no scripts and no CSS motion, so a card moves in the mail
as a picture: `--gif` films it opening and shows that looping GIF at the top
of the mail (about 1 MB; needs Chrome and ffmpeg). The animated page itself
travels only as a link (`--upload`). A deck, an article, a flash card or a greeting card all go
the same way.

```bash
si publish talk.md --to email --mail-to ben@northwind.dev,cy@northwind.dev   # dry run
si publish talk.md --to email --mail-to ben@northwind.dev --pdf --yes        # text in the mail, .md + .pdf attached
si publish card.md --to email --for people.csv --subject "For {name}" --yes  # a card per person
si publish card.md --to email --mail-to ben@northwind.dev --gif --yes         # the card opening, moving in the mail
si publish talk.md --to email --mail-to ben@northwind.dev --upload s3 --yes   # links to the page and PDF
si publish login email --url smtp.fastmail.com:587 --user ben@northwind.dev --token "<app password>"
si publish login email --provider gmail --user ben@northwind.dev             # OAuth (XOAUTH2)
si publish login email --provider outlook --user ben@northwind.dev --client-id APP
```

Setting up each account (a Gmail app password or OAuth client, Outlook and
Microsoft 365, iCloud, Yahoo, Fastmail, any SMTP server, and the S3, Cloud
Storage and Azure buckets) is a page of its own on the docs site: Features ›
Greeting cards › Send by email.

- One mail per person: `--mail-to` takes a comma-separated list; `--for
  people.csv` takes a CSV with an `email` column (and `name`). Its columns
  fill `{column}` places in `--subject` and `--message`, and a greeting card
  (§44) is made for each line from the same columns (`to`, `from`, `photo`…).
- The subject is `--subject`, else the title; the body `--message`, else
  `description:`, as Markdown (a text and an HTML part).
- Logins: a plain one (an app password: Gmail, iCloud, Fastmail, a company
  relay) or XOAUTH2 for Gmail and Microsoft 365 / Outlook. si logs in before
  it stores the login, sends a password only over TLS (465, or STARTTLS on
  587), and refreshes the OAuth token before each run.
- Settings are `publish.email.*` lines in `~/.si/si.conf` (`host`, `port`,
  `user`, `password`, `from`, `provider`, `client_id`, `client_secret`,
  `refresh_token`); `SI_EMAIL_HOST`, `SI_EMAIL_PORT`, `SI_EMAIL_USER`,
  `SI_EMAIL_PASSWORD`, `SI_EMAIL_FROM`, `SI_EMAIL_PROVIDER`,
  `SI_EMAIL_CLIENT_ID`, `SI_EMAIL_CLIENT_SECRET`, `SI_EMAIL_REFRESH_TOKEN`
  win over them, and `SI_EMAIL_TOKEN` is a ready access token (CI).
- Over 25 MB (most servers' limit) si refuses: `--upload s3|gcs|azure` puts
  the files in a bucket and the mail carries signed links that last
  `--link-days` (1–7, default 7). Buckets are `publish.s3.*` (`bucket`,
  `region`, `key`, `secret`, `endpoint` for R2 or MinIO), `publish.gcs.*`
  (`bucket` and an HMAC `key` / `secret`), `publish.azure.*` (`account`,
  `key`, `container`), or `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`,
  `AWS_REGION`, `SI_S3_BUCKET`, `SI_GCS_BUCKET`, `SI_GCS_KEY`,
  `SI_GCS_SECRET`, `AZURE_STORAGE_ACCOUNT`, `AZURE_STORAGE_KEY`,
  `SI_AZURE_CONTAINER`.
- At most 100 mails a run and one a second (`--force` goes past the count).

Details, scopes and the exact requests: `docs/publish.md`.
