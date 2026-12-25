# Release note voice

Adapted from OpenRiot's `Specs/Release-Style-Guide.md`, trimmed to the parts
that transfer. OpenRiot's procedure is its own (rofi, polybar, X11, its VERSION
and README TOC steps); what is worth copying is the discipline around voice.

The release procedure itself lives in `AGENTS.md`, under "Releasing".

## 1. The problem this exists to solve

Notes collapse into one voice. OpenRiot's guide says it plainly: the last
stretch of its releases all sounded the same, and the section exists to stop
that happening again. NixRiot has the same failure: "the flock" appeared in
seven releases, three of them consecutive, until it was a tic rather than a
voice.

Variety is the job. Accuracy comes first, but a release nobody wants to read is
a release nobody reads.

## 2. Read before you write

- Read the last ten epigraphs in `CHANGELOG.md`.
- Read this file's ledger, at the bottom.
- Pick a motif from a source the last ten notes did not use.

## 3. Eras

Pick a lane that fits the release instead of defaulting to the one you used
last.

| Era | Voice |
|---|---|
| playful, referential | a joke that lands, references the reader will catch |
| manifesto, cypherpunk | privacy as a feature, defiance as the register |
| hacker and noir | deadpan, low light, the machine as a place |
| episodic | "The One Where ...", a small story per release |
| genre pastiche | western, heist, field report, technical memo |
| epic | reserved for releases that genuinely are |

## 4. Creative palette

Rotate across domains. Draw from at least one source the last ten notes did not.

- **Cyberpunk literature:** Gibson (Neuromancer, Chiba, ICE, the Sprawl),
  Stephenson (Snow Crash, Diamond Age), P.K. Dick, Blade Runner, Sterling.
- **Film and TV:** Ghost in the Shell, The Matrix, Tron, Mr. Robot, Sneakers,
  WarGames, Akira, Max Headroom.
- **Video games:** Shadowrun, Deus Ex, System Shock, Portal, Dark Souls
  (YOU DIED), Cyberpunk 2077, synthwave racers.
- **Music:** punk and post-punk, hip-hop, synthwave, audiophile and vinyl,
  industrial, chiptune.
- **Hacker and cypherpunk history:** Phrack, 2600, DEF CON, BBS and phreaking,
  the cypherpunk list, PGP, Tor, Monero, Bitcoin.
- **Comics and anime:** Transmetropolitan, Akira, Watchmen.
- **Lit and misc:** Hitchhiker's Guide, Godel Escher Bach, Asimov, Dune,
  internet folklore.
- **Domestic and physical:** VHS and rental shops, cassettes, liner notes,
  record sleeves, service manuals, office memos.

## 5. Anti-repetition

This is the core discipline.

- Do not reuse a title formula or epigraph shape from the last ten releases.
- Do not reuse a motif that appears in the last ten.
- Keep the ledger current. One line per release: motif, then source.

**Retired.** Do not use these again until the ledger says otherwise:

- "the flock" in any form.

**Current direction (user, 2026-12-23):** have fun every time. Sci-fi, the
Matrix, the Turing police, cyberpunk, hackers, noir and other genre motifs are
welcome and should appear generously, rotating sources and shapes so they do
not become wallpaper. Flamingos are now seasoning, not a staple: use them
sparsely (at most one line occasionally, not every bullet or every release).
The same tone applies to the README: story, sci-fi, Matrix, Turing police and
other playful references, with sparse flamingos and no em dashes.

## 6. Structure, for this repo

NixRiot's shape is fixed by the Update view, so variety comes from the motif and
the register, not the layout.

- `>` epigraph, one or two lines. It reaches GitHub and is skipped by the pill.
- Bullets only, no prose paragraphs in the section, no `**`, no `###`.
- The first bullet is the update subject, so it must be plain and descriptive.
- No leading `- ` inside the first bullet's text, and no em dashes anywhere.
- One dot per line in the Update view, so a line that needs a diagram is a line
  that needs rewriting.

## 7. Register

Name the register before writing, and match it to scope. A bug fix gets a
deadpan line, not epic framing. Epic is for releases that earned it.

## 8. Tone

Defiant, irreverent, warm about the machine and the people using it. Romantic
about owning the desktop rather than renting it.

## 9. Anti-patterns

- No "improved performance and fixed bugs" energy.
- No bullet-point changelog voice: every change gets a sentence a person would
  say out loud.
- Technical detail appears in service of the story, not as an inventory.
- No repeating the previous note's shape or motif.

## 10. The defiance beat

Every release lands one earned jab at surveillance, centralisation, or corporate
nonsense. The register rotates: cypherpunk, punk, deadpan, absurd, noir. It must
be earned, never bolted on. If nothing in the release supports it, skip it.

## 11. Motif ledger

Append one line per release so the next writer can rotate.

```
3.5   demoted mouse         deadpan office memo
3.6   records and singles   vinyl, 7 inch vs 12 inch
3.7   be kind, rewind       VHS, and the updater refusing to go backwards
4.20  words, finally polite settings subtitles, plain English
4.21  operator threshold    passphrase policy, own the key
4.23  rounder sun           weather glyphs and titles
4.24  first-class finger    fingerprint, Security tab
4.25  TV sleeps, pill wakes monitor placeholder and restart
4.29  title scrolls         media marquee, LED meter, mpv tone curve
4.30  hand-written conf     managed mpv.conf migration
4.31  LED columns           cava block meter
4.33  browser tab ghost     paused MPRIS filter, empty deck
4.34  matrix reloaded       audio sink survives shell restart
5.0   one binary, evicted scripts   Matrix / Turing police audit, cyberpunk
5.01  idle daemon, paused record    deadpan satellite dispatch
```

New notes should add their line here, and mention the register used in the
epigraph.
