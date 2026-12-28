## v0.11 — hardened fork

- Updates come only from `trevore/whyawake`, and the updater rejects archives
  that try to write outside their own folder (menuet v2.20.0).
- The prebuilt app is no longer kept in the repository. Build it with `make`.
- The menu shows the real process behind each blocker. "Kill" names the process,
  checks that it is still the same one, and reports failures.
- Reading power assertions can no longer hang the app or race with itself.
- Built with Go 1.27.5, which fixes five standard library vulnerabilities.
- Requires macOS 13 or later.
