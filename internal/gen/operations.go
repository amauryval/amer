package gen

import "strconv"

const contentJSON = "application/json"

// operation is what varies from one operation to another.
type operation struct {
	id, access   string
	parameters   []object
	body         object // the schema of the body, nil when it takes none
	optionalBody bool
	success      object
	failures     []int
}

func (o operation) object() object {
	responses := object{}
	for status, response := range o.success {
		responses[status] = response
	}
	for _, status := range o.failures {
		responses[strconv.Itoa(status)] = ref("responses", failures[status].name)
	}
	described := object{"operationId": o.id, "x-access": o.access, "responses": responses}
	if len(o.parameters) > 0 {
		described["parameters"] = o.parameters
	}
	if o.body != nil {
		described["requestBody"] = object{"required": !o.optionalBody, "content": content(o.body)}
	}
	return described
}

func content(schema object) object {
	return object{contentJSON: object{"schema": schema}}
}

func jsonResponse(status, description string, schema object) object {
	return object{status: object{"description": description, "content": content(schema)}}
}

// failures are the answers to a failure an operation may give, by status.
var failures = map[int]struct{ name, description string }{
	400: {"Invalid", "The request or the write is wrong, params.problems listing why"},
	401: {"Unauthenticated", "A session is needed"},
	403: {"Forbidden", "The account, the host or the origin is refused"},
	404: {"NotFound", "No such route, function or record"},
	405: {"MethodNotAllowed", "No such method"},
	409: {"Conflict", "The version changed, or a record still points at the one deleted"},
	413: {"TooLarge", "The body is too large"},
	422: {"Refused", "A hook or a function refused"},
	429: {"TooManyRequests", "Too many requests, Retry-After telling when to ask again"},
	500: {"Internal", "Anything else"},
	503: {"Unavailable", "The instance is stopping, or the sign-in provider does not answer"},
	507: {"DiskFull", "The disk has too little room left"},
}

func failureResponses() object {
	responses := object{}
	for _, failure := range failures {
		responses[failure.name] = object{"description": failure.description, "content": content(ref("schemas", problemName))}
	}
	return responses
}
