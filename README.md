# Soma — web front-end preview

Soma is the rebrand of Kuvo: **"the sum of what campus knows."**

This `web/` folder is a front-end-only preview of the Soma web app. It is
not wired to the backend yet.

## What's in here

- `study/index.html` — Soma Study: KSP 203 MCQs, quiz mode (Practice and
  Timed Sprint), score and a shareable result card.
- `messenger/index.html` — Soma Messenger: chat list and conversations,
  with Study reachable from Gist and Groups.

Both files are self-contained (assets inlined); open them in a browser.

## Design

- Colours: forest green `#145C38`, dark `#0B3D26`, gold `#E3A857`.
- Type: Inter for UI, Fraunces for headings.
- Navigation: four tabs — Chats, Gist, Groups, Calls. There is no Study
  tab; Study lives inside Gist (the campus feed) and Groups, matching the
  app's real design.

## Status

Front end only. Slide-upload question generation, accounts, saved scores
and sharing into real Kuvo/Soma chats wait on the backend.

`app/` (Expo) and `server/` (Go API) are untouched by this folder.
