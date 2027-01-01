# Project site

[GitHub Pages](https://nasticmc.github.io/apex-hunter/) serves the root of the `gh-pages` branch. Download links follow the latest public release. The gallery uses curated demo screenshots from this repository. No private telemetry or external services are needed.

From the project root run `sh site/build.sh` and preview with `python -m http.server --bind 127.0.0.1 --directory dist/site`. For publication, check out the existing `gh-pages` branch in a separate worktree, copy the built files (including `.nojekyll`) to its root and review the diff before committing and pushing that branch. Keep the site branch free of executables, private lap data and source checkout metadata.
