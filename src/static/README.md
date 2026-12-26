# Sidequest visual prototype

`index.html` is a static quest-board preview with example quests and an admin
account. Its forms and navigation require the live app. Live templates are in
`src/templates/`. Preview the design by serving this directory locally; its
stylesheet uses relative asset paths. The runtime embeds the stylesheet, selected
assets and local HTMX, excluding this README and the prototype HTML.

HTMX 4.0.2 is vendored in `vendor/htmx.min.js`, with its original license in
`vendor/LICENSE-HTMX.txt`. No CDN or frontend build step is needed at runtime.

Grenze Gotisch (headings), Alegreya (text), and Alegreya Sans (labels and buttons)
are bundled in `fonts/` as Latin subsets from Fontsource, with their SIL Open Font
License files. They are embedded in the application.

The parchment is drawn with CSS and the SVG filters in `src/templates/art.html`,
which also holds the die. The sword cursors in `cursors/` are original artwork, with
PNG copies for browsers that do not accept SVG cursors.
