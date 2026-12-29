Follow the design decisions documented in [Design trade-offs](README.md#design-trade-offs).

Prefer sequential execution unless the benefits of concurrency justify the added complexity.

Use a single transaction for SQL statements that must succeed or fail together.

When the design or implementation depends on a specific behavior of an external system:

- Consult the system's official documentation or source code to verify that behavior.
- Investigate known edge cases and exceptional conditions relevant to the scenario.

Write `README.md` for users, not developers.

When implementation details need explanation, prefer code comments over separate documentation.
