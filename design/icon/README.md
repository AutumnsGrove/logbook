`logbook.svg` is the master icon: two past entries in a log, faded, and the newest one ticked off and
taking off as an arrow. `logbook-maskable.svg` is the same file with a smaller `scale(...)`, so the art
stays inside the central 80% circle. A test holds the two equal apart from that.

The files in `web/static/` are rendered from them. After changing the art, run on a Mac:

    ../homelab/scripts/make_icons.sh design/icon/logbook.svg web/static design/icon/logbook-maskable.svg

The other directions that were considered are in `mockups/icon/`.
