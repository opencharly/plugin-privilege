package privilege

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheOnlyPrivilegeIsRootful(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#PrivilegeType.key":  {`"rootful"`: true, `"root"`: false, `"SYS_ADMIN"`: false},
		"#PrivilegeType.need": {`{}`: true, `{"capability":"SYS_ADMIN"}`: false, `{"exclusive":true}`: false},
		"#PrivilegeType.use":  {`{}`: true, `{"default":"rootful"}`: false},
	})
}
