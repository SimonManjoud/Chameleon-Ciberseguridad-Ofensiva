package checks

import (
	"github.com/chamaleon/audit-tool/internal/core"
)

type suite struct {
	checks []core.Check
}

func (s suite) Checks() []core.Check {
	return s.checks
}

func NewSuite(module string) core.Suite {
	all := []core.Check{
		BolaCheck{},
		AuthCheck{},
		MisconfigCheck{},
	}

	if module == "" || module == "all" {
		return suite{checks: all}
	}

	var selected []core.Check
	for _, c := range all {
		if c.ID() == module {
			selected = append(selected, c)
		}
	}
	return suite{checks: selected}
}
