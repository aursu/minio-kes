# Release texts

One file per release tag, `<tag>.md`, e.g. `2025-03-12T09-35-18Z.aursu.1.md`.
`github-release.yml` makes the GitHub Release from it:

- **line 1**: the summary; the Release title is `<tag> — <summary>`;
- **the rest**: the text, written for the people who run KES. It says what
  changed for them and what an upgrade from the previous release does, and it
  names the pull requests.

The workflow appends the image with its digest, the binaries and a link to
`fork/notes/`.

The file goes into `fork` in the release pull request, before the tag:
"Release image" refuses a tag without it before it publishes anything. A text
corrected later is published by running "GitHub Release" by hand with
`update: true`.
