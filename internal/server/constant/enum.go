//go:generate go-enum --marshal --mustparse --values --names --output-suffix _generated

package constant

// ENUM(json, console)
type ConfigLogEncoding string

// ENUM(epoch, epochmillis, epochnanos, iso8601, rfc3339, rfc3339nano)
type ConfigLogTimeEncoder string

// ENUM(postgres)
type ConfigDatabaseType string

// ENUM(session, oidc)
type ConfigAuthType string

// ENUM(single, credentials)
type ConfigAuthSessionProvider string

// ENUM(lax, strict)
type ConfigAuthSessionSameSite string

// ENUM(generic, diun)
type WebhookType string

// ENUM(update_created, update_updated, update_updated_state, update_updated_version, update_deleted, comment_created)
type EventName string

// ENUM(created, enqueued)
type EventState string

// ENUM(shoutrrr, yafe)
type ActionType string

// ENUM(created, running, retrying, success, error)
type ActionInvocationState string

// ENUM(update)
type FilterPresetType string

// Role is ordered from least to most privileged, and each role includes the ones before it
// ENUM(viewer, operator, admin)
type Role string

// FromVariadicToStr converts variadic notation to string array if type is of string
func FromVariadicToStr[T ~string](s ...T) []string {
	arr := make([]string, 0, len(s))
	for _, i := range s {
		arr = append(arr, string(i))
	}
	return arr
}
