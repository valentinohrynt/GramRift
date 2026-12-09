# GramRift Doctor

Doctor is an optional administrator-only dashboard tool. Open Doctor directly from the top navigation (or Operations → Open Doctor).

Local checks do not contact OpenRouter or Instagram, send messages, or mutate gateway configuration. They report selected profile state, saved session metadata, a SQLite connection check (not a full integrity check), last-day webhook delivery statistics, recent in-process media failure category/code and platform resource metrics. Unsupported platform metrics are marked unknown.

To use AI, save your own OpenRouter API key, choose openrouter/free or a :free model, enable AI and give explicit consent for each analysis. Test key verifies account access, not model inference. No automatic retry, auto-reply, paid fallback, tools, or server commands. Free models and quotas are subject to provider availability. The local rolling 24-hour limit (default 50, maximum 1000) and 10/minute cap are process-local and reset on restart; OpenRouter enforces its own limits. Model catalog refresh is an explicit public network request.

AI receives a fresh, allowlisted diagnostic report and the optional user-entered question. Do not include private messages, credentials, or personal information in questions. Provider routing requests data_collection=deny; some free models may not support that policy. The API key is sent as HTTPS authorization to OpenRouter. AI responses are plain text, not commands; verify recommendations. No chat history is transmitted automatically.

The key is stored encrypted with AES-GCM in doctor.enc, using doctor.key in the same local data directory (restrict OS permissions; a full copy of both files can decrypt the settings). The secret is not returned by the settings endpoint. Removing the key disables AI. Doctor configuration corruption does not stop the gateway. No provider calls happen during startup.
