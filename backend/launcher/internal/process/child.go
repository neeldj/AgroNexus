package process

type ChildDefinition struct {
	Label  string
	Port   int
	Cmd    string
	Args   []string
	WorkDir string
}

var BackendChildren = []ChildDefinition{
	{
		Label:   "auth-service",
		Port:    8001,
		Cmd:     "go",
		Args:    []string{"run", "./cmd/"},
		WorkDir: "backend/auth-service/",
	},
	{
		Label:   "customer-service",
		Port:    8004,
		Cmd:     "go",
		Args:    []string{"run", "./cmd/"},
		WorkDir: "backend/customer-service/",
	},
	{
		Label:   "analytics-service",
		Port:    8082,
		Cmd:     "go",
		Args:    []string{"run", "./cmd/"},
		WorkDir: "backend/analytics-service/",
	},
	{
		Label:   "gis-report-service",
		Port:    8083,
		Cmd:     "go",
		Args:    []string{"run", "./cmd/"},
		WorkDir: "backend/gis-report-service/",
	},
	{
		Label:   "frontend",
		Port:    3000,
		Cmd:     "npm",
		Args:    []string{"run", "dev", "--", "--host", "127.0.0.1"},
		WorkDir: "frontend/",
	},
}
