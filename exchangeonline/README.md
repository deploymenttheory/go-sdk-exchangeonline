# Exchange Online Go client

Use `NewClient` for explicit configuration or `NewClientFromEnv` for an environment-supplied identity binding. Both constructors validate locally. At this stage, supply a caller-owned `auth.Provider` through `AuthConfig`, `WithProvider` or `WithTokenProvider`. See the runnable [construction example](example_test.go).

| Environment variable | Purpose |
|---|---|
| `EXO_TENANT_ID` | Home tenant |
| `EXO_CLOUD` | Cloud profile name |
| `EXO_IDENTITY_ID` | User or application identity |
| `EXO_AUTH_MODE` | `delegated` or `application` |
| `EXO_DELEGATED_ORGANIZATION` | Optional customer organization |

`NewClient` uses the supplied configuration. `NewClientFromEnv` reads the table above. Options are applied in order. `WithProvider` preserves the current binding, and `WithTokenProvider` supplies both parts. `SessionInfo` returns a copy of the local binding. Close the client when finished. The caller continues to own an injected provider and HTTP transport.
