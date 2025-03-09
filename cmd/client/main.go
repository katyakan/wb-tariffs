
package main

import (
	"gophkeeper/internal/client/commands"
)


var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {

	commands.Version = Version
	commands.BuildTime = BuildTime
	commands.GitCommit = GitCommit

	
	commands.Execute()
}
