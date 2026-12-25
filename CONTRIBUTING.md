# Contributing to FreeCursor

Bug reports and suggestions are welcome through GitHub Issues.

Before reporting an issue, read the [troubleshooting guide](docs/troubleshooting.md). Include the plugin version, Windows version, Stream Deck version and a reproducible sequence of steps. For hardware or startup failures, mention whether physical buttons and keyboard shortcuts are affected separately.

## Working on the code

- Keep Windows API calls in the desktop adapter where possible. The controller should remain testable without a real desktop.
- Keep controller mutations on the Windows message-loop thread.
- Prefer event-driven keyboard handling; do not introduce a periodic keyboard scan. Document the purpose of any timer.
- Preserve the settings acknowledgement protocol when modifying the property inspector.
- Use standard Go formatting for new and edited Go code.
- Add a regression test for changes to controller behaviour or settings handling.
- Run the automated tests and report which manual checks have actually been performed.

See [architecture](docs/architecture.md) and [testing](docs/testing.md).

A software license has not yet been selected. Do not assume that public source availability grants reuse or redistribution rights. Discuss code contributions with the maintainer until the licensing terms are settled.
