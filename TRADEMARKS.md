# Trademarks

si (simple-ideas) is an independent open-source project. It is not
affiliated with, sponsored by or endorsed by any company named below.

## Brand themes in the source code

The source code carries four optional, unlisted themes, `crdb`, `acemq`,
`acemq-pro` and `osstend`, made for the author's own work with those
companies. They stay in the code only so existing decks keep building; they
are not part of si's documented themes and never appear in its docs, site,
examples or help. A fifth, `osseva`, is a private company theme (below).

| Theme | Names and marks | Owner |
|---|---|---|
| `crdb` | CockroachDB, Cockroach Labs, CockroachDB University | Cockroach Labs, Inc. |
| `acemq`, `acemq-pro` | AceMQ, AceMQ Pro, AceMQ Broker, AceMQ Solutions, the AceMQ logo (`internal/assets/web/themes/acemq/acemq-logo.png`) | their respective owner |
| `osstend` | OSStend, the Tended Loop mark and lockups (`internal/assets/web/themes/osstend/*.svg`) | the author's own company |
| `osseva` | OSSeva, the OSSeva logo, its brand palette and gradient (`internal/assets/web/themes/osseva*`) | OSSeva |

### OSSeva

The `osseva` theme is a private company theme: it is unlisted, and it works
only when switched on (`SI_PRIVATE_THEMES=osseva` or `private-themes: osseva`
in si.conf); otherwise `theme: osseva` falls back to `studio` with a warning.

> OSSeva and the OSSeva logo are trademarks of OSSeva. They are used in the
> `osseva` theme with permission, only for OSSeva's own documents. The theme
> grants no right to use the OSSeva name or logo; any other use requires
> OSSeva's written permission. Inter Tight and JetBrains Mono are licensed
> under the SIL Open Font License 1.1.

The files `internal/assets/web/themes/osseva*` (and anything under
`internal/assets/web/themes/osseva/`) are proprietary to OSSeva and excluded
from the Apache 2.0 license of this repository (see the note at the end of
the [LICENSE](LICENSE)).

These names, logos, colour schemes and brand looks belong to their owners.
They are **not** covered by the Apache 2.0 license of this repository, which
grants no rights to use trade names, trademarks, service marks or product
names (section 6 of the [LICENSE](LICENSE)). Do not use them to make
material that looks as if it came from, or is endorsed by, their owners.

The fonts these themes embed (Geist, Mona Sans, Urbanist, Inter Tight,
JetBrains Mono) are published by their authors under the SIL Open Font
License 1.1 and remain theirs.

## Everything else

Other product and company names mentioned in this repository are trademarks
of their respective owners and are used only to describe compatibility or
facts.
