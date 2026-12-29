# Codex Notify

Codex Notify is a self-hosted Telegram bot that monitors your Codex usage and sends you notifications and reminders. It never invokes models, runs Codex tasks, or uses your banked resets.

## Design trade-offs

The following trade-offs keep the code simple and readable.

- The app assumes it runs in a container. Running it directly on the host may pollute your local environment.
- The app is hardcoded to monitor only the 5-hour and weekly usage periods. If these periods change, the code must be updated.
- The app infers a reset when the remaining percentage increases between consecutive complete readings for the same usage period. This approach may miss a reset or detect one that never occurred.
- If a poll returns an incomplete reading for a usage period or an incomplete list of available banked resets, the app skips the affected checks and leaves the corresponding stored data unchanged. As a result, related notifications or reminders may be delayed or missed.
