package metacoder

// AgentRequirements defines the inputs for planning a new agent.
type AgentRequirements struct {
	AgentName   string
	PackageName string
	Fields      []string
	Methods     []string
	TargetDir   string
}

// CodePlan holds the generated code content and where to save it.
type CodePlan struct {
	Content    string
	TargetPath string
}
