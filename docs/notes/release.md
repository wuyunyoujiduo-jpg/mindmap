# Releases, updates and the icon

Code: `mygo.json`, `.github/`, `tools/`, `plugin.go`.

- The app's icon is drawn by `tools/icon/`; `resources/icon.png` is the
  desk (`tools/icon/desk.py`: a white note on the app's violet-blue, three lines
  each led by a dot of a map's color, the last ticked, the AI's spark), and
  `appicons/` the icons to choose in the settings (the desk, the vivid note
  of `vivid.py` in three colors, the knowledge cards of `bold.py`, the
  orbit), with their menu bar icons (`tray.py`).
- The semantic search model is a plugin downloaded from the public
  `mindmap-models` repository (`plugin.go`).
- Auto-updates: `mygo.json`'s `updates` and MyGo's updater plugin. Releases
  sign the update files and publish them (`.github/publish-updates.sh`) to
  `mindmap-models`' release `desktop-latest`, which apps read from
  github.com with no API call (`updates.url`); no `desktop-v<version>` is
  made any more (0.105.2: apps before 0.30.1 go by the last one, whose
  files the pruning keeps). After the manifests, the archives and deltas no
  manifest names are removed, fifty a release (`.github/prune-updates.sh`;
  the workflow Prune updates lists them, and deletes when asked). The secrets `MYGO_UPDATER_PRIVATE_KEY` and
  `RELEASES_TOKEN` are the GitHub environment `mymind`'s.
- macOS builds are per chip, `darwin/arm64` and `darwin/amd64`, a disk
  image each; each updates from its own manifest. A release builds
  Apple silicon alone unless the workflow is run with `all: true`, which
  builds Intel's and Windows' too: without it now and then, those stay
  at an old version (Intel's and Windows' stood at 0.33.1 until 0.111, the user's "全部做"; the user asked for the Mac's alone, 2026-11). The Windows installer is named by MyGo, its case changed since: the workflow takes it in any case.
