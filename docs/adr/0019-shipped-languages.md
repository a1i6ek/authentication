# 0019 Russian and Kyrgyz ship with the sign-in pages

- **Status:** Accepted (2026-12-02)

## Context

Only English shipped. Every other language was added and translated in the
panel, by each installation on its own. The people this server is run for
read Russian and Kyrgyz, so every installation would translate the same
six hundred sentences, and none of them would be reviewed with the code that
uses them.

## Decision

The sign-in pages and the emails ship in English, Russian (`ru`) and Kyrgyz
(`ky`, its ISO 639-1 code: `kg` is Kongo), as `i18n/id/*.<code>.json`. The
panel and the admin API stay English only.

- A test holds every shipped language to English's keys and, in each
  sentence, to the same placeholders. A new key is written in all three.
- Migration 6 installs Russian and Kyrgyz, turned on. A shipped language can
  be turned off, never removed.
- The panel may still change a shipped language's text. Only what differs
  from the shipped text is stored, so an improved shipped sentence reaches
  every key nobody changed. A key a language lacks falls back to English, as
  before.
- There are no plural forms: a sentence with a number is written to read
  right with any number.

## Consequences

Three files to change for every new sentence. Kyrgyz and Russian are as good
as their review: the shipped translations want a native speaker's reading.
