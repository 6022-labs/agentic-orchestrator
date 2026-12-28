# channel_slack_http_slack clients

| File | What it is |
|---|---|
| `slack_web_openapi_v2_without_examples.json` | Slack's official spec, unmodified. Reference only: nothing is generated from it |
| `slack_web_openapi_v2.LICENSE` | MIT license of the official spec |
| `slack_web_api.v3.yaml` | Our spec, written by hand. The client is generated from it |
| `oapi_client.gen.go` | The generated client. Do not edit it |
| `generate_client.sh` | Generates the client with `oapi-codegen` (pinned `v2.5.1`) |

## Regenerate the client

Needs the Go toolchain, `mockgen` and `deepsearch-mockgen-cli` (v1.0.9 or later). From the repository root:

```sh
sh src/channel_slack_http_slack/clients/generate_client.sh
make mocks
go build ./... && go test ./tests/channel_slack_http_slack_unit_tests/...
```

## Add a call or a field

1. Find the method in the official spec, for example:
   `jq '.paths["/conversations.info"]' src/channel_slack_http_slack/clients/slack_web_openapi_v2_without_examples.json`
2. Check it against the method's page on https://docs.slack.dev/reference/methods: the official spec stopped in 2021.
3. Add only what the code reads or sends to `slack_web_api.v3.yaml`, with the changes listed below.
4. Regenerate the client and its mock.

## Why not generate from the official spec

Slack archived it in 2021, and `oapi-codegen` can't use it: it is Swagger 2.0, and it describes the variants of
an object with a list under `items` (see `objs_conversation`, `objs_user`), which is not valid in either format.

## What our spec changes

| | Official | Ours |
|---|---|---|
| Format | Swagger 2.0 | OpenAPI 3.0.3 |
| Methods | 174 | 5: `chat.postMessage`, `conversations.join`, `conversations.info`, `conversations.members`, `users.info` |
| Paths | `/chat.postMessage` under the base path `/api` | `/api/chat.postMessage`, because `slack.api_base_url` holds the host only |
| Operation names | `chat_postMessage`, `conversations_join`, `conversations_info`, `conversations_members`, `users_info` | `postMessage`, `joinConversation`, `getConversationInfo`, `getConversationMembers`, `getUserInfo` |
| Token | A `token` header or query parameter on each call | Left out: `helpers.WithBotToken` sends it as `Authorization: Bearer` |
| POST body | Form fields, form or JSON encoded | JSON only |
| `chat.postMessage` request | No `metadata` | `metadata` added, a JSON object as a string. Only the fields we send are kept |
| `channel`, `user`, `text` in requests | Mostly optional | Required: we always send them |
| Failures | A separate `default` response | Same response as a success with `ok: false`, because Slack answers failures with status 200 |
| Responses | Every field | `ok`, and the fields we read: `channel.name`, `channel.is_member`, `channel.purpose.value`, `members`, `user.name`, `user.real_name` |
| Optional response fields | - | Marked `x-go-type-skip-optional-pointer`, so a missing field reads as its zero value instead of `nil` |

`conversations.members` is paginated, but `limit` and `cursor` are left out: only the first page is read.

## Where the official spec comes from

https://github.com/slackapi/slack-api-specs, commit `bc08db49625630e3585bf2f1322128ea04f2a7f3` (2021-09-07), the last one.
To download it again:

```sh
gh api -H "Accept: application/vnd.github.raw" \
  "repos/slackapi/slack-api-specs/contents/web-api/slack_web_openapi_v2_without_examples.json?ref=bc08db49625630e3585bf2f1322128ea04f2a7f3" \
  > src/channel_slack_http_slack/clients/slack_web_openapi_v2_without_examples.json
```

Its SHA-256 is `8b92da26a3c5b11d20042a9f36d81f1fa6fc9382c5ddc471babb68b91936bc3a`.
