---
name: LocalPass
description: An account book with marbled paper that keeps passwords
colors:
  cloth: "#0c4a4e"
  cloth-deep: "#083639"
  cloth-light: "#1c5c60"
  paper: "#fcfdfc"
  paper-dim: "#edf3f1"
  line: "#cddbd8"
  ink: "#0b2729"
  ink-soft: "#4a6466"
  mint: "#bfe0d6"
  butter: "#f4be5e"
  coral: "#b5391f"
  ochre: "#865700"
  danger: "#a8201a"
  danger-deep: "#83140f"
typography:
  headline:
    fontFamily: "Atkinson Hyperlegible Next Variable, Segoe UI, sans-serif"
    fontSize: "2rem"
    fontWeight: 700
    lineHeight: "2.375rem"
  title:
    fontFamily: "Atkinson Hyperlegible Next Variable, Segoe UI, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    lineHeight: "1.625rem"
  body:
    fontFamily: "Atkinson Hyperlegible Next Variable, Segoe UI, sans-serif"
    fontSize: "0.9375rem"
    fontWeight: 400
    lineHeight: "1.375rem"
  label:
    fontFamily: "Atkinson Hyperlegible Next Variable, Segoe UI, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: "1.125rem"
  secret:
    fontFamily: "Atkinson Hyperlegible Mono Variable, Consolas, monospace"
    fontSize: "1.25rem"
    fontWeight: 400
    lineHeight: "1.625rem"
rounded:
  md: "6px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
components:
  button-primary:
    backgroundColor: "{colors.cloth}"
    textColor: "{colors.paper}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 14px"
  button-primary-hover:
    backgroundColor: "{colors.cloth-deep}"
  button-plain:
    backgroundColor: "{colors.paper-dim}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 14px"
  button-plain-hover:
    backgroundColor: "{colors.line}"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.paper}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 14px"
  button-danger-hover:
    backgroundColor: "{colors.danger-deep}"
  field:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "6px 12px"
  nav-item:
    textColor: "{colors.mint}"
    height: "36px"
    padding: "0 12px"
  nav-item-open:
    backgroundColor: "{colors.cloth}"
    textColor: "{colors.paper}"
  list-row:
    backgroundColor: "{colors.cloth}"
    textColor: "{colors.paper}"
    height: "56px"
  list-row-open:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.ink}"
  note:
    backgroundColor: "{colors.butter}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "10px 14px"
---

# Design System: LocalPass

## Overview

**Creative North Star: "The Marbled Ledger"**

The edges of old account books were often marbled. The pattern ran across all
the pages, so a page torn out left a visible break. LocalPass borrows the whole
object: petrol book cloth for the frame, white paper for the open page, and one
sheet of marbled paper that always means the same thing: this is sealed.

The locked program is a closed book. The master password goes on the label, and
the cover swings open on its spine. Inside, the window reads from left to right
like the book itself: spine with the sections, edge with the entries, page with
one entry. A password on the page is covered by the same paper until it is asked for.

The interface is a tool that is opened for a few seconds next to a browser. The
marbled paper is loud, so everything else is quiet: two typefaces of one family,
four text sizes, flat surfaces.

**Key Characteristics:**
- Marbled paper only where something is sealed
- Three columns whose colours join: whatever is open takes the colour of what it opens
- Lengths that shrink are exact remaining times, never decoration
- Everything can be done with the keyboard

## Colors

The palette is the ink of the marbled paper: petrol, white, coral, butter and mint.

### Primary
- **Book Cloth** (cloth): the frame of the window, the list, the main button, the focus ring on paper.
- **Spine** (cloth-deep): the column of sections, the search field, the pressed main button.
- **Worn Cloth** (cloth-light): a row or button on cloth under the pointer.

### Secondary
- **Butter** (butter): remaining time, favourites, the focus ring on cloth, and the note that asks the user to act.

### Tertiary
- **Coral** (coral) and **Ochre** (ochre): digits and symbols in a shown password. Both are darker than the inks in the marbled paper so that they can be read as text.
- **Danger** (danger, danger-deep): final deletion, errors, damaged entries.

### Neutral
- **Paper** (paper) and **Shaded Paper** (paper-dim): the page, and the controls that lie on it.
- **Rule** (line): lines between fields, a control under the pointer.
- **Ink** (ink) and **Thin Ink** (ink-soft): text, and labels of fields.
- **Mint** (mint): secondary text on cloth.

### Named Rules
**The One Job Rule.** Each colour has one meaning. Red never marks a digit, and butter never decorates.

**The Words Too Rule.** Colour never carries a message alone. A damaged entry also has a gap in its marbled edge, a symbol and a sentence.

## Typography

**Text Font:** Atkinson Hyperlegible Next (with Segoe UI)
**Password Font:** Atkinson Hyperlegible Mono (with Consolas)

**Character:** Drawn by the Braille Institute to keep similar characters apart. In a password manager, telling 0 from O and 1 from l and I is the main task of a typeface.

### Hierarchy
- **Headline** (700, 2rem): the name of the open entry or page. One per page.
- **Title** (700, 1.25rem): parts of the settings.
- **Body** (400, 0.9375rem; 600 for names and buttons): everything else.
- **Label** (400, 0.8125rem): names of fields, second lines in the list, hints.
- **Secret** (400, 1.25rem, mono): shown passwords and one-time codes. Digits are coral and symbols ochre.

## Layout

Three columns fill the window without gaps: the spine (200px), the list (304px,
264px in a window under 1024px) and the page. The content of the page is at most
576px wide and centred. The window starts at 1180 by 760 and can shrink to 920 by 640.

Controls are 36px high and rows in the list 56px. Each column scrolls on its own;
the search field, the footer of the list, the settings and the lock stay in place.
While an entry is edited, the first two columns fade to 60% and cannot be clicked,
so that a stray click does not lose the changes.

## Elevation & Depth

There are no shadows. Depth comes from colour: the spine is darkest, the list is
the cloth, the page is paper. The open section has the colour of the list, and
the open entry has the colour of the page, so the path to what is open reads as
one continuous shape.

## Shapes

Controls have gently rounded corners (6px). Items that join the next column are
rounded on one side only. The label on the cover has cut corners and a printed
frame, like the labels on old notebooks; nothing else has them.

## Components

### Buttons
- **Primary:** book cloth with paper text. One per page: the action that Enter does.
- **Plain:** shaded paper with ink text and a 16px icon before the words.
- **Danger:** red, and only as the answer to the question "Delete it for good?".
- **Focus:** a 2px ring, cloth on paper and butter on cloth, 2px away from the control.

### Fields
- White with a thin border. The focused one has a 2px cloth ring. The label is above, the hint below.

### Navigation
- Icon, name, number of entries. The open section is cloth, rounded on the left, and touches the list.

### Marbled edge
- Each row of the list starts with a slice of one marbled sheet (28px, 40px for the open row), and neighbouring slices join. A damaged entry has a white gap with a warning sign there instead.

### Seal
- A piece of the same paper covers a secret and draws aside to the right in 260ms.

### Countdown
- A 4px butter line whose length is the time left: 20 seconds for the clipboard, 30 seconds for a one-time code. It keeps moving when animations are turned off, because it is information.

### Cover
- The whole window in marbled paper. It turns by 93 degrees around the left side in 480ms. Without animations it just disappears.

## Do's and Don'ts

### Do:
- **Do** cover every secret with the marbled paper, and nothing that is not secret.
- **Do** say how strong a password is in words.
- **Do** name what a button copies, opens or deletes, in the notice as well.
- **Do** keep text at a contrast of 4.5:1 or more; the lowest pair in use is mint on worn cloth, 5.40:1.

### Don't:
- **Don't** use shields, padlocks or dark blue as decoration.
- **Don't** load website icons. That would tell others where the user has accounts.
- **Don't** draw a bar for anything but remaining time.
- **Don't** add a second accent for a new function. Add words.
