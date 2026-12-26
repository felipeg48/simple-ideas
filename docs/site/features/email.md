---
title: Send by email
description: Mail a deck, an article, a flash card or a greeting card from si, through your own Gmail, Outlook, iCloud, Yahoo, Fastmail or any SMTP server; a card moves in the mail. How to set up each account, and S3, Cloud Storage or Azure for big files.
---

# Send by email

`si publish --to email` puts the page's text in the mail itself, attaches its
Markdown (and its PDF with `--pdf`), and sends one mail per person through
your own mail account. A greeting card with `--gif` moves in the mail: si
films it opening and shows it as a looping picture, which every mail app
plays.

```bash
si publish card.md --to email --mail-to ben@acme.test --gif            # a dry run: what would be sent
si publish card.md --to email --mail-to ben@acme.test --gif --pdf --yes
si publish card.md --to email --for people.csv --subject "For {name}" --gif --yes   # a card each
si publish talk.md --to email --mail-to ben@acme.test,cy@acme.test --pdf --yes
si publish talk.md --to email --mail-to ben@acme.test --upload s3 --yes             # links, for big decks
```

It is always a dry run until you add `--yes`: si prints the server, the login
(the secret masked), the headers, the files and the text it would send.

`people.csv` has an `email` column; a `name` column makes the address
`Ben <ben@acme.test>`, and every column fills `{column}` in `--subject` and
`--message`. For a greeting card, `to`, `from`, `occasion`, `photo` and
`message` columns make each person's own card.

| Option | What it does |
|---|---|
| `--mail-to a@x,b@y` | who gets it, one mail each |
| `--for people.csv` | everyone on a list (an `email` column) |
| `--subject S`, `--message M` | the subject (default: the title) and a line above the page |
| `--from "Me <me@x>"` | the sender (default: your login) |
| `--pdf` | attach the PDF too (needs Chrome) |
| `--gif` | a greeting card opening, moving in the mail (needs Chrome and ffmpeg) |
| `--upload s3\|gcs\|azure` | the page and its PDF in your bucket; the mail carries links |
| `--link-days N` | how long those links work, 1 to 7 days (default 7) |
| `--force` | past the 25 MB and 100-mails-a-run limits |

## Your login, once

Every login is a few lines in your own `~/.si/si.conf` (0600, never in a
project), written by `si publish login email` or by hand. Environment
variables win over them, for CI: `SI_EMAIL_HOST`, `SI_EMAIL_PORT`,
`SI_EMAIL_USER`, `SI_EMAIL_PASSWORD`, `SI_EMAIL_FROM`, `SI_EMAIL_PROVIDER`,
`SI_EMAIL_CLIENT_ID`, `SI_EMAIL_CLIENT_SECRET`, `SI_EMAIL_REFRESH_TOKEN` and
`SI_EMAIL_TOKEN` (an access token you already have). si only sends a password
over TLS: port 465 is TLS from the first byte, any other port must offer
STARTTLS.

Most providers no longer take your normal password from an app. They give
you an **app password** instead: a separate one for si, that you can revoke
at any time without changing your own.

### Gmail (and Google Workspace)

**With an app password** (the quickest):

1. Turn on 2-Step Verification in your Google Account, under Security.
2. Open [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords),
   make one named `si`, and copy its 16 letters.
3. Add three lines to `~/.si/si.conf`:

   ```
   publish.email.provider: gmail
   publish.email.user: you@gmail.com
   publish.email.password: abcd efgh ijkl mnop
   ```

   or let si check it first and write them:
   `si publish login email --url smtp.gmail.com:587 --user you@gmail.com --token "abcd efgh ijkl mnop"`

In Google Workspace your admin may have turned app passwords off; use the
OAuth login then.

**With OAuth (XOAUTH2, no password kept):**

1. In the [Google Cloud console](https://console.cloud.google.com/), make a
   project (or use one you have), open **Google Auth Platform**, and set up
   the consent screen (External, your address as the contact).
2. Under **Data Access**, add the scope `https://mail.google.com/`.
3. Under **Audience**, while the app is in Testing, add your own address as a
   test user.
4. Under **Clients**, create a client of type **Desktop app** and download its
   JSON to `~/.si/google-client.json`.
5. Run `si publish login email --provider gmail --user you@gmail.com`. Your
   browser opens; Google says it has not verified the app (it is your own):
   Continue, Allow. si keeps the refresh token and checks it against Gmail
   before saving.

While the app is in Testing, Google ends its refresh tokens after 7 days:
log in again then. Publishing the app for everyone means Google's review,
because `mail.google.com` is a restricted scope. For yourself, the app
password is simpler.

### Outlook.com and Microsoft 365

Microsoft has retired plain passwords for sending mail from apps, so this is
an OAuth login:

1. In the [Microsoft Entra admin center](https://entra.microsoft.com/)
   (any Microsoft account can sign in), open **App registrations** ›
   **New registration**. Name it `si`; for who can use it, pick **Accounts in
   any organizational directory and personal Microsoft accounts**.
2. Under **Authentication**, add a platform **Mobile and desktop
   applications** with the redirect URI `http://localhost`, and turn on
   **Allow public client flows**.
3. Under **API permissions**, add **APIs my organization uses** › **Office
   365 Exchange Online** › **Delegated** › `SMTP.Send` (and Microsoft Graph's
   `offline_access`).
4. Copy the **Application (client) ID** from the Overview and run
   `si publish login email --provider outlook --user you@outlook.com --client-id <that id>`.

si sends through `smtp.office365.com:587`. Microsoft hands out a new refresh
token each time si gets an access token; si keeps the newest. On Microsoft
365, an admin may have to allow **Authenticated SMTP** for your mailbox
(Microsoft 365 admin center › Users › your user › Mail › Manage email apps).

### iCloud Mail

1. At [account.apple.com](https://account.apple.com/), under Sign-In and
   Security, open **App-Specific Passwords** and make one named `si`.
2. In `~/.si/si.conf`:

   ```
   publish.email.host: smtp.mail.me.com
   publish.email.port: 587
   publish.email.user: you@icloud.com
   publish.email.password: abcd-efgh-ijkl-mnop
   ```

The sender must be your iCloud address (or one of its aliases).

### Yahoo Mail

1. In Yahoo's **Account Security**, choose **Generate app password**, name it
   `si`.
2. `si publish login email --url smtps://smtp.mail.yahoo.com --user you@yahoo.com --token "<app password>"`
   (`smtps://` is port 465).

### Fastmail

1. Under **Settings › Privacy & Security › Manage app passwords**, make a new
   one with access to SMTP.
2. `si publish login email --url smtps://smtp.fastmail.com --user you@fastmail.com --token "<app password>"`

### Any other mail server

Your provider's help names its "SMTP server" or "outgoing server": a host and
a port (587 with STARTTLS, or 465 with TLS). Then:

```bash
si publish login email --url smtp.example.com:587 --user you@example.com --token "<password>"
```

si logs in once to check it, then saves it. For many people at once, a
sending service is kinder to your own account and to spam filters: SendGrid
(`smtp.sendgrid.net:587`, user `apikey`, its API key as the password),
Amazon SES (`email-smtp.<region>.amazonaws.com:587` with its SMTP
credentials) or Mailgun (`smtp.mailgun.org:587`) all work the same way.

## Big files: links from your bucket

Most mail servers refuse a mail over 25 MB. With `--upload`, the built page
and its PDF go to your own bucket, private, and each mail carries signed
links that work for `--link-days` (at most 7). Nothing in the bucket is public;
the links are the only way in.

### Amazon S3

1. Create a bucket; keep **Block all public access** on.
2. In IAM, create a user for si with this policy, then an access key for it:

   ```json
   {"Version": "2012-10-17", "Statement": [{"Effect": "Allow",
     "Action": ["s3:PutObject", "s3:GetObject"],
     "Resource": "arn:aws:s3:::my-decks/si/*"}]}
   ```

3. In `~/.si/si.conf` (or the usual `AWS_ACCESS_KEY_ID`,
   `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` and `SI_S3_BUCKET`):

   ```
   publish.s3.bucket: my-decks
   publish.s3.region: eu-west-1
   publish.s3.key: AKIA…
   publish.s3.secret: …
   ```

Another S3-compatible store (Cloudflare R2, MinIO) works too: add
`publish.s3.endpoint: https://…`. A lifecycle rule that deletes `si/` after
8 days keeps the bucket tidy once the links have run out.

### Google Cloud Storage

1. Create a bucket with uniform access and public access prevention on.
2. Give a service account **Storage Object User** on that bucket.
3. Under **Cloud Storage › Settings › Interoperability**, create an HMAC key
   for that service account.
4. In `~/.si/si.conf` (or `SI_GCS_BUCKET`, `SI_GCS_KEY`, `SI_GCS_SECRET`):

   ```
   publish.gcs.bucket: my-decks
   publish.gcs.key: GOOG1E…
   publish.gcs.secret: …
   ```

### Azure Blob Storage

1. Create a storage account and a container in it, with private access.
2. Copy a key from the account's **Security + networking › Access keys**.
3. In `~/.si/si.conf` (or `AZURE_STORAGE_ACCOUNT`, `AZURE_STORAGE_KEY`,
   `SI_AZURE_CONTAINER`):

   ```
   publish.azure.account: mydecks
   publish.azure.key: …
   publish.azure.container: si
   ```

The links are read-only SAS links to that one file, HTTPS only.

## Good to know

- `si publish logout email` (or `s3`, `gcs`, `azure`) removes a login.
- At most 100 mails a run, one a second (`--force` goes past it); your
  provider has its own daily limit (Gmail: about 500).
- Mail apps run no scripts, so the interactive page never goes inside the
  mail: its text does, the card as a moving picture with `--gif`, and the
  page itself as a link with `--upload`.
- Gmail may ask before it shows pictures: **Display images** shows the card.
- Every option and the dry run: [Publishing](../rules/26-publishing.md).
