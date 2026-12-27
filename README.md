# Codex Notify

## Design notes

These choices keep the code simple, readable, and easy to maintain.

- The app is designed to run only in a container. Running it directly on the host may pollute your local environment.
- The app is hardcoded to monitor only the 5-hour and weekly usage periods. If OpenAI changes these periods, the code must be updated.
