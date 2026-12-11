# Early Codex releases

Keep the default remote catalogs and set one optional absolute path in the gateway configuration.

```yaml
models:
  early-codex: /path/to/early-codex.json
```

Start with an empty JSON array. Each addition has a single `model` field containing the complete matching entry from OpenAI's [Codex models](https://github.com/openai/codex/blob/main/codex-rs/models-manager/models.json). Pin it when adding the model. The gateway fills a missing legacy instruction field from the full instruction template.

Replace the file atomically. Both catalog readers reapply the additions at startup, every three hours and on demand. Use the authenticated `POST /v8/management/models/refresh` endpoint. On Unix, the foreground server also accepts `SIGUSR1` when started with this setting. Check the log for completion or failure. Neither refresh method restarts the server. The two catalogs publish independently. If a refresh fails, restore the previous file and refresh both again.

The gateway selects the highest lower numeric GPT version with the same family suffix across upstream Team, Plus and Pro routes. For example, `gpt-6.3-astra` inherits from `gpt-6.2-astra` when that is the latest earlier Astra. No match means the addition fails. Early routes respect both the inherited model's paid plans and the new model's listed plans. As soon as any Codex plan contains the ID upstream, upstream controls all routes for that ID. Client metadata follows its own upstream entry independently. Once both arrive, the local entry has no effect while they remain listed. Remove obsolete entries to prevent reintroducing discontinued models.

Codex 0.177.1 and newer receive the instruction template alone when both fields match. Older clients keep both. Verify the actual response to `/v1/models?client_version=...` stays within 1 MiB and check model visibility, reasoning options and the advertised service tiers. The server validates metadata, but only a real request verifies account access.
