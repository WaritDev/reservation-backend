//go:build release

package stub

import "fmt"

func init() {
	if err := ValidateReleaseBuild(); err != nil {
		panic(fmt.Sprintf("\n=======================================================\n%v\n=======================================================\n", err))
	}
}
