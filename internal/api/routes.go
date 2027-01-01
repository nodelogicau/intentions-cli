package api

var (
	subject  = param{name: "subject"}
	activity = param{name: "activity"}
	scope    = param{name: "scope"}
	retired  = param{name: "retired", kind: boolean}
	now      = param{name: "now"}
)

// routes is the API: every route here is in openapi.json and nothing else
// is. Each names the read-only MCP tool whose result it serves.
var routes = []route{
	{"/api/v1/intentions", "intention_list", []param{subject, activity, {name: "stability"},
		{name: "recurring", kind: boolean}, {name: "placed", kind: boolean}, {name: "unplaced", kind: boolean},
		{name: "instances_of"}, retired, {name: "external"}, {name: "external_system"}}},
	{"/api/v1/intentions/{id}", "intention_show", []param{now}},
	{"/api/v1/desires", "desire_list", []param{subject, activity, retired}},
	{"/api/v1/desires/{id}", "desire_show", nil},
	{"/api/v1/availability", "availability_list", []param{subject, {name: "activities"}, scope, retired, now}},
	{"/api/v1/commitments", "commitment_list", []param{{name: "party"}, {name: "status"}, {name: "intention"}, {name: "cancelled", kind: boolean}}},
	{"/api/v1/commitments/{id}", "commitment_show", []param{now}},
	{"/api/v1/occurrences", "occurrences", []param{{name: "from"}, {name: "to"}, {name: "recurring", repeat: true}, now}},
	{"/api/v1/unresolved", "unresolved", []param{subject, scope, now}},
	{"/api/v1/flags", "check", []param{{name: "id", arg: "ids", repeat: true}, scope, now}},
	{"/api/v1/bounds", "bounds", []param{{name: "id"}, {name: "calendar"}, {name: "clock"}, {name: "timezone"}, {name: "hemisphere"}, now}},
	{"/api/v1/validation", "validate", nil},
	{"/api/v1/status", "workspace_status", nil},
}
