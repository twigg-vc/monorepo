package commitparser

// A bug tagged both ways is only in Fixes.
type Tags struct {
	Bugs  []int64
	Fixes []int64
}

// Parses and returns Tags out of a commit description.
func ParseCommitDescription(desc string) Tags {
	return parseCommitDescription(desc)
}
