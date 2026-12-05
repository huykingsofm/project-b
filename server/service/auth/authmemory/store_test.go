package authmemory_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
	"github.com/huykingsofm/project-b/server/service/auth/authtest"
)

func TestTheStoreInMemoryKeepsTheContractOfAStore(t *testing.T) {
	authtest.TestStore(t, func(*testing.T) auth.Store { return authmemory.New() })
}
