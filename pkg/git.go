package muir

import (
	"fmt"
)

// Git initializes a git repository
func Git(dir string) error {
	fmt.Println("Running Git init...")
	return runCommand(dir, "git", "init")
}
