package schema

import "github.com/opencharly/spec/schema"

// #PrivilegeType — the row of the capability type `privilege` (D-PRIVILEGE-1). A deployment runs without the rights of
// the administrator unless something in its stack needs them (D-PRIVILEGE-1).
#PrivilegeType: {
	key: or(_privilegeWord)
	need: {}
	use: {}
}

_privilege: [schema.#Word]: _
_privilege: {rootful: {}} @vocab(privilege)
_privilegeWord: [for word, _ in _privilege {word}]
