# Concepts, a deeper dive

This section explains how _upda_ treats incoming updates and their attributes.

_upda_ retrieves new updates when webhooks of _upda_ are invoked, e.g., [diun](https://crazymax.dev/diun/) invokes it or
any other application/script which can reach the instance. Tracked updates are unique for the
attributes `(application,provider,host)` which means that subsequent updates for an identical _application_, _provider_
and _host_ simply updates the `version` and `metadata` attributes for that tracked _update_, also when only the metadata
changed. An invocation which repeats the tracked version and metadata changes nothing, so scripts can report on every
run.

Every invocation records when the _update_ was last reported, also one that changes nothing or is skipped. Sort by
_Reported_ to find updates of hosts that stopped reporting. This works only for reporters that send on a schedule:
[diun](https://crazymax.dev/diun/), for example, reports an image only when it finds a new version.

State management of tracked updates:

* On first creation, state is set to the _initial_ state (_pending_ by default).
* When an _update_ is in any other state, an invocation with a new version or new metadata resets its state back to the
  initial one.
* Updates in a state flagged _skip on new version_ (_ignored_ by default) are skipped entirely and no attribute is
  updated.

_The reset on invocation is deliberately not subject to the configured state transitions._ An invocation always returns
a tracked update to the initial state, even where a transition from its current state to the initial state has been
removed. Transitions constrain the state changes requested through the API and the web interface, not the reset a
webhook invocation performs.

##### The `application` attribute

The _application_ attribute is an arbitrary identifier, name or label of a subject you like to track,
e.g., `git.myservermanager.com/varakh/upda` for an OCI image.

##### The `provider` attribute

The _provider_ attribute is an arbitrary name or label. During webhook invocation the provider attribute is derived in
priority:

For the _generic_ webhook:

1. If the incoming payload contains a non-blank `provider` attribute, it's taken from the request.
2. If the incoming payload contains a blank or missing `provider` attribute, the issuing webhook's label is taken.

For the _diun_ webhook, the issuing webhook's label is always used and a `provider` attribute in the payload is
ignored.

Because a webhook's label is used whenever the payload leaves `provider` blank, setting the _same_ label for all
webhooks results in a grouping. Also see the _ignore host_ setting for `host` below.

_A webhook's token authenticates the webhook it belongs to, but it does not confine writes to that webhook's
namespace._ Since the _generic_ webhook accepts `provider` from the payload and tracked updates are keyed by
`(application,provider,host)` alone, any webhook token can create or update any tuple, including one another webhook
produced - which is what makes the grouping described above possible in the first place. Treat every webhook token as a
credential with write access to all tracked updates, and do not hand them out expecting isolation between webhooks.

_Remember that changing a webhook's label won't be reflected in already created/tracked updates!_

##### The `host` attribute

_host_ should be set to the originating host name a webhook has been issued from. The _host_
attribute can also be "ignored" (a setting in each webhook). If set to ignored, _upda_ sets _host_ to the webhook's
defined "ignore host replacement" which can be configured per webhook (by default "global"), thus update versions can be
grouped (in a custom way) independent of the originating host. If set for all webhooks, you'll end up with a host
independent update dashboard.

##### The `version` attribute

The _version_ attribute is an arbitrary name or label and subject to change across invocations of webhooks. This can be
a version number, a number of total updates, anything.

##### The `metadata` attribute

An update can hold any additional metadata information provided by request payload `metadata`. Metadata can be inspected
via web interface or API.