# Snorql brand reference

Snorql is a play on *snorkel* + *SQL*: a Go developer tool for exploring and querying data safely. The identity is minimal and geometric, with a subtle underwater theme. It must stay professional enough for open-source docs.

**Personality:** curious, clear, reliable, approachable, minimal. **Voice:** friendly, concise, technical. Subtle humor at most; no excess marketing language or underwater metaphors. Documentation favors accuracy over branding.

## Naming

- Prose: **Snorql**. Logo wordmark: lowercase `snorql`.
- Code: package `snorql`, adapters `snorqlgorm` and `snorqlmongo`, error prefix `snorql:`.

## Color

| Name | Hex | Use |
| --- | --- | --- |
| Ocean Deep | `#102C38` | Primary dark |
| Reef Teal | `#176B69` | Primary accent, interactive elements |
| Seafoam | `#75D6C0` | Highlights, used sparingly |
| Sea Mist | `#E9F3EF` | Light surfaces |
| Pearl | `#F5F2E9` | Page background |
| Abyss | `#26343B` | Text and dark surfaces |

Use Ocean Deep and Pearl as the foundation. Avoid gradients, heavy shadows and saturated colors. The docs site maps these to CSS variables in `site/.vitepress/theme/style.css` (`--snorql-*`). Error states use a muted brick red (`--snorql-danger`), the one color outside the palette.

## Typography

| Purpose | Typeface |
| --- | --- |
| Logo and headlines | Plus Jakarta Sans (semibold or bold) |
| Body | Inter (regular) |
| Code | JetBrains Mono |

## Logo

`site/public/logo.svg` is the symbol: a lowercase **q** built from a mask ring and a snorkel tube with a mouthpiece hook, plus two bubbles. It is geometric, readable at 16 px and works without the wordmark (`favicon.svg` is the same file). Do not add fish, waves or scenery, and do not recolor outside the palette.
