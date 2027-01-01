# Usage

Getting started in _upda_ is easy after it has been [deployed](./Deployment.md) successfully and is reachable through
your browser.

![img](./img/updates.png)

## Login

Head over to the deployed _upda_ instance in your browser and login with your credentials.

![img](./img/login.png)

## Getting updates in via Webhooks

To get your first updates into _upda_, create a new Webhook. Webhooks are the central piece of how _upda_ gets notified
about updates.

![img](./img/webhooks.png)

After you've created a new Webhook, you should see

* a unique _upda_ `URL` which serves as entrypoint of other 3rd party applications,
  e.g., `/api/v1/webhooks/<a unique identifier>` and
* a corresponding `token` (write it down somewhere, you won't see it again after initial creation) for the URL which
  must be sent as `X-Webhook-Token` header when calling _upda_'s URL.

The token authenticates the webhook it was issued for, but it does not restrict which tracked updates that webhook may
write. Read the `provider` attribute in [Concepts](./Concepts.md) before handing a token to a party you do not fully
trust.

Next step is to make your 3rd party application use this webhook and bring in new updates into _upda_.

A good example is [diun](https://crazymax.dev/diun/), which is able to watch docker images for changes and updates. It
can be configured with a config file
and [diun's "notif" plugin supports calling external webhooks once a change is observed](https://crazymax.dev/diun/notif/webhook/).
We just need to configure _upda_ as the receiving application in diun's configuration file.

```yaml
notif:
    webhook:
        endpoint: https://upda.domain.tld/api/v1/webhooks/ee03cd9e-04d0-4c7f-9866-efe219c2501e
        method: POST
        headers:
            content-type: application/json
            x-webhook-token: <the token from webhook creation in upda>
        timeout: 10s
```

The expected payload depends on the _type_ of the webhook which has been created in _upda_. The _diun_ type works out
of the box with diun's notif feature. The _generic_ type takes a JSON body for anything else:

```json
{
    "application": "myservice",
    "host": "node-02",
    "version": "2.3.4",
    "provider": "my-scripts",
    "metadata": {"changelog": "https://example.com/changelog"}
}
```

| Field         | Required | Description                                                               |
|:--------------|:---------|:--------------------------------------------------------------------------|
| `application` | yes      | What is updated, e.g., an image or package name                           |
| `host`        | yes      | Where the update applies                                                  |
| `version`     | yes      | The new version, or any label which changes with each update              |
| `provider`    | no       | Groups updates, the webhook's label is used when blank                    |
| `metadata`    | no       | Any JSON value, stored with the update and shown in its details           |

Send it with `Content-Type: application/json` and the `X-Webhook-Token` header, e.g., with curl:

```shell
curl -X POST https://upda.domain.tld/api/v1/webhooks/<id> \
    -H 'Content-Type: application/json' \
    -H 'X-Webhook-Token: <token>' \
    -d '{"application": "myservice", "host": "node-02", "version": "2.3.4"}'
```

A wrong token and an unknown webhook both answer `403`. A body larger than `WEBHOOKS_MAX_BODY_SIZE` (1 MiB by
default) answers `413`.

Furthermore, a webhook in _upda_ can be set to ignore the host. Please read more on that in
the [Concepts](./Concepts.md) section.

## CLI

The `upda` binary also sends updates to a _generic_ webhook, which is handy in scripts and cron jobs.

```shell
upda webhook send --url https://upda.domain.tld --webhook-id <id> --webhook-token <token> \
    --host node-02 --application myservice --application-version 2.3.4 \
    --provider my-scripts --metadata changelog=https://example.com/changelog
```

| Flag                    | Env var              | Description                                                   |
|:------------------------|:---------------------|:--------------------------------------------------------------|
| `--url`, `-s`           | `UPDA_SERVER_URL`    | Server URL, including `SERVER_BASE_PATH` when it is set       |
| `--webhook-id`, `-i`    | `UPDA_WEBHOOK_ID`    | ID of the webhook                                             |
| `--webhook-token`, `-t` | `UPDA_WEBHOOK_TOKEN` | Token of the webhook                                          |
| `--application`         | -                    | Application of the update                                     |
| `--host`                | -                    | Host of the update                                            |
| `--application-version` | -                    | Version of the update                                         |
| `--provider`            | -                    | Optional provider, the webhook's label is used when blank     |
| `--metadata`            | -                    | Optional `key=value` metadata, repeat the flag for more pairs |
| `--timeout`, `--to`     | -                    | Request timeout, `10s` by default                             |

Set the env vars instead of the flags to keep the token out of the shell history. Without all of `--application`,
`--host` and `--application-version`, the first argument is sent as JSON body instead, see the
[generic payload](#getting-updates-in-via-webhooks):

```shell
upda webhook send '{"application": "myservice", "host": "node-02", "version": "2.3.4"}'
```

## Actions

Actions can be used to invoke arbitrary third party tools when an _event_ occurs, e.g., an update has been created or
modified. An action is triggered when its conditions are met, which means that the action's definition (event name,
host, application, provider) fits the change which happened in _upda_.

Actions have types. Different types require different payload to set them up. [shoutrrr](#shoutrrr) is supported as
action type, which can send notifications to a variety of services like Gotify, Ntfy, Teams, OpsGenie and many more.
It also supports invoking calls to an external URL. This means that you can have a stream of events being triggered
when an update arrives in _upda_. [yafe](#yafe) enqueues jobs in the yafe workflow engine, e.g., to deploy an update.

To create an Action, go to the Actions tab and click on _Create new action_. Enter the necessary information and
consult the Action's type documentation if necessary.

![img](./img/actions.png)

Supported events for Actions are the following:

| Event name               | Description                                                         |
|:-------------------------|:--------------------------------------------------------------------|
| `update_created`         | An update has been created                                          |
| `update_updated`         | An update has been updated (not necessarily its version attribute!) |
| `update_updated_state`   | An update's state changed                                           |
| `update_updated_version` | An update's version changed                                         |
| `update_deleted`         | An update has been removed                                          |
| `comment_created`        | A comment has been added to an update                               |

All actions support the usage of `<TAG_NAME>KEY</TAG_NAME>` in their action specific payload. In general, `<CONST>` tags
are evaluated first, meaning that they can contain other tags as shortcuts.

Available tags are:

* `<CONST>CONST_KEY</CONST>` which can be configured on the _Constants_ page,
* `<SECRET>SECRET_KEY</SECRET>` which can be configured on the _Secrets_ page, and
* `<VAR>VAR_KEY</VAR>` which are pre-defined variables regarding incoming or changed updates.

As an example, create a new secret, go to the _Secrets_ tab and click on _Create new secret_.

![img](./img/secrets.png)

The same works for _Constants_.

![img](./img/constants.png)

Available **variables** which can be used with the `<VAR>VARIABLE_NAME</VAR>` syntax are:

| Variable name                | Description                                                         |
|:-----------------------------|:--------------------------------------------------------------------|
| `<VAR>APPLICATION</VAR>`     | The update's application name invoking the action                   |
| `<VAR>PROVIDER</VAR>`        | The update's provider name invoking the action                      |
| `<VAR>HOST</VAR>`            | The update's host invoking the action                               |
| `<VAR>VERSION</VAR>`         | The update's version (latest) invoking the action                   |
| `<VAR>STATE</VAR>`           | The update's state invoking the action                              |
| `<VAR>COMMENT_AUTHOR</VAR>`  | The comment's author (only available for `comment_created` events)  |
| `<VAR>COMMENT_CONTENT</VAR>` | The comment's content (only available for `comment_created` events) |

#### shoutrrr

[shoutrrr](https://shoutrrr.nickfedor.com/) supports multiple services directly
which can be provided as simple URL, e.g., `gotify://gotify.example.com:443/<token>`, where `<token>`
can also be provided as secret: `gotify://gotify.example.com:443/<SECRET>GOTIFY_TOKEN</SECRET>`.
Variables used in a URL are percent-encoded, so a value from an event cannot change the URL beyond the place it
is inserted at.

##### shoutrrr: example for sending mails

Before starting, add the following _Secrets_:

```
MAIL_USER
MAIL_PASS
MAIL_HOST
MAIL_PORT
MAIL_FROM
MAIL_TO
```

For each event, now create a new _Action_ with different payload:

_New updates_

| Field | Content                                                                                                                                                                                                     |
|:------|:------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| URL 1 | `smtp://<SECRET>MAIL_USER</SECRET>:<SECRET>MAIL_PASS</SECRET>@<SECRET>MAIL_HOST</SECRET>:<SECRET>MAIL_PORT</SECRET>/?from=<SECRET>MAIL_FROM</SECRET>&to=<SECRET>MAIL_TO</SECRET>&Subject=[upda]+New+Update` |
| Body  | `New update '<VAR>APPLICATION</VAR>' (<VAR>VERSION</VAR>) arrived on <VAR>HOST</VAR> for provider <VAR>PROVIDER</VAR>.`                                                                                     |

_Update changed_

| Field | Content                                                                                                                                                                                                         |
|:------|:----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| URL 1 | `smtp://<SECRET>MAIL_USER</SECRET>:<SECRET>MAIL_PASS</SECRET>@<SECRET>MAIL_HOST</SECRET>:<SECRET>MAIL_PORT</SECRET>/?from=<SECRET>MAIL_FROM</SECRET>&to=<SECRET>MAIL_TO</SECRET>&Subject=[upda]+Update+changed` |
| Body  | `Update '<VAR>APPLICATION</VAR>' (<VAR>VERSION</VAR>) changed on <VAR>HOST</VAR> for provider <VAR>PROVIDER</VAR>.`                                                                                             |

_Version changed_

| Field | Content                                                                                                                                                                                                                 |
|:------|:------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| URL 1 | `smtp://<SECRET>MAIL_USER</SECRET>:<SECRET>MAIL_PASS</SECRET>@<SECRET>MAIL_HOST</SECRET>:<SECRET>MAIL_PORT</SECRET>/?from=<SECRET>MAIL_FROM</SECRET>&to=<SECRET>MAIL_TO</SECRET>&Subject=[upda]+Update+version+changed` |
| Body  | `Update's version changed to '<VAR>VERSION</VAR>' for '<VAR>APPLICATION</VAR>' on <VAR>HOST</VAR> and provider <VAR>PROVIDER</VAR>.`                                                                                    |

_State changed_

| Field | Content                                                                                                                                                                                                               |
|:------|:----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| URL 1 | `smtp://<SECRET>MAIL_USER</SECRET>:<SECRET>MAIL_PASS</SECRET>@<SECRET>MAIL_HOST</SECRET>:<SECRET>MAIL_PORT</SECRET>/?from=<SECRET>MAIL_FROM</SECRET>&to=<SECRET>MAIL_TO</SECRET>&Subject=[upda]+Update+state+changed` |
| Body  | `Update's state changed to '<VAR>STATE</VAR>' for '<VAR>APPLICATION</VAR>' (<VAR>VERSION</VAR>) on <VAR>HOST</VAR> and provider <VAR>PROVIDER</VAR>.`                                                                 |

In addition, you can have multiple URL fields, e.g., for sending a mail and a push notification.

#### yafe

[yafe](https://git.myservermanager.com/varakh/yafe) is a workflow engine. A _yafe_ action enqueues a job for a registered
flow through yafe's REST API. The action succeeds once yafe accepted the job, it does not wait for the job to finish.
Check the job's outcome in yafe itself.

| Field   | Content                                                                                       |
|:--------|:----------------------------------------------------------------------------------------------|
| URL     | Base URL of the yafe daemon, e.g., `https://yafe.example.com`                                 |
| API key | Optional, only needed when yafe uses authentication, e.g., `<SECRET>YAFE_API_KEY</SECRET>`    |
| Flow    | Name of the registered flow, e.g., `deploy`                                                   |
| Inputs  | Key/value pairs, each reaching the flow as `YAFE_INPUT_<KEY>` environment variable            |

The API key needs the `jobs:write` role in yafe.

`<VAR>` tags are only replaced in input values. URL, API key and flow accept `<CONST>` and `<SECRET>` tags only, so that
event data can never choose which flow runs or where it is sent to. Event data arrives through webhooks, so anyone with a
webhook token controls the variables: quote `YAFE_INPUT_*` variables in your flow's shell steps and never evaluate them
as commands.

### History of actions

Whenever new updates come in, are changed or an update's state changes, _upda_ enqueues all
matching [Actions](#actions).

If you head over to the Action History tab, you see pending, currently running, successful or error invocations of
actions.

![img](./img/actions_history.png)

## Manage updates

Once updates are in _upda_, you can filter them by state, application or other properties to only see pending Updates
for example.

Furthermore, you can change their state to be ignored (see [Concepts](./Concepts.md)) or delete them.

![img](./img/updates.png)

In addition, you can view an Update's details by clicking on the small info icon for an Update.

![img](./img/updates_detail.png)

In this page, you can also add comments, e.g., something you like to document for further updates of this application.

![img](./img/updates_detail_comment.png)

When a host is retired or an application removed, delete all its updates at once with the delete button next to the
host, application or provider on this page, or with `DELETE /api/v1/updates?host=<host>`. The API also takes
`application` and `provider`, combined if needed. Each must match exactly, and every deleted update creates an event.
To delete updates that stopped reporting automatically, enable `TASK_UPDATE_CLEAN_STALE_ENABLED`, see
[Configuration](./Configuration.md#task). Enable it only if every reporter sends on a schedule, e.g., `upda webhook send`
from a cron job. diun reports an image only when it finds a new version, so the task would delete its updates while
they are still valid.

## Manage states and transitions

Admins define the states an update can be in on the _States_ page. _upda_ starts with three:

| State      | Initial | Skip on new version | Meaning                                         |
|:-----------|:--------|:--------------------|:------------------------------------------------|
| `pending`  | yes     | no                  | Update is awaiting action                       |
| `approved` | no      | no                  | Update has been handled                         |
| `ignored`  | no      | yes                 | Future changes to this update are being ignored |

A state has a name, which updates store and which `<VAR>STATE</VAR>` and the API use, plus a label, color, icon and
description for the web interface.

* **Initial**: exactly one state is initial. A new update gets it, and a webhook call for an existing update resets
  the update to it. Marking another state initial moves the flag, and the initial state cannot be unset or deleted.
* **Skip on new version**: a webhook call for an update in this state changes nothing, see [Concepts](./Concepts.md).
* A state which updates are in cannot be renamed or deleted. Move those updates to another state first.

The _Transitions_ page lists which state changes users may make, by default every state to every other. Changing an
update to a state without a transition from its current state is refused. The reset to the initial state on a webhook
call does not need a transition.

## Manage filter presets

_upda_ allows to manage filter presets which are a set of filters you can set a label on. To create, start filtering
Updates, then provide a label and hit the create button.

Presets can only be created if there are active filters.

![img](./img/filter_presets_01.png)

Afterward, you can reset the filter and re-apply it any time by clicking on the tag.

With this, you can build arbitrary filters to match your needs, e.g., filter down pending Updates on specific host or
application with the ease of one click.

![img](./img/filter_presets_02.png)

## See what has changed

For a full activity view, head over to the Events page or the tab for a specific update.

![img](./img/events.png)

## MCP

With `MCP_ENABLED=true`, AI agents such as Claude Code, Cursor or VS Code reach _upda_ through the
[Model Context Protocol](https://modelcontextprotocol.io) over streamable HTTP at `<SERVER_BASE_PATH>api/v1/mcp`.

An agent authenticates with an API key, created under _API keys_ in the web interface. The key is shown once.
It acts as the user who created it, with a role chosen at creation and at most that user's own, and it works the same
with session and OpenID Connect authentication. Keys expire after 90 days unless another date or none is chosen.
Users see and revoke their own keys, admins every key. With OpenID Connect, a key keeps its role after the
identity provider takes the user's role away, until it expires or is revoked.

```shell
claude mcp add --transport http upda https://upda.example.com/api/v1/mcp \
  --header "Authorization: Bearer upda_..."
```

| Tool               | Role     | Does                                                          |
|--------------------|----------|---------------------------------------------------------------|
| list_updates       | viewer   | Lists updates, filtered by search term and states.            |
| get_update         | viewer   | Gets an update with its metadata.                             |
| list_update_states | viewer   | Lists states and the transitions allowed between them.        |
| list_events        | viewer   | Lists events, optionally those of one update.                 |
| list_comments      | viewer   | Lists the comments of an update.                              |
| set_update_state   | operator | Moves an update into another state.                           |
| add_comment        | operator | Comments on an update as the key's owner.                     |

An agent only sees the tools its key's role allows. Both writing tools are marked destructive, because they create
events which may run [actions](#actions) against external systems, so agents ask before calling them.

Webhooks are public, so whoever can send one controls the application, host, version and metadata an agent reads.
Give keys the least role the agent needs, and keep confirmation prompts for writing tools on.
