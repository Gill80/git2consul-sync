package version

import "fmt"

var (
	Branch    = "dev"
	BuildDate = "unknown"
	GitSHA1   = "unknown"
)

func String() string {
	return fmt.Sprintf("branch=%s buildDate=%s gitSHA1=%s", Branch, BuildDate, GitSHA1)
}
