package oops

// New creates a problem with the given HTTP status and options.
func New(cfg ...BuilderFunc) *Problem {
	p := &Problem{}
	for _, fn := range cfg {
		fn(&Builder{p})
	}
	return p
}

// BuilderFunc is a function that configures a problem.
type BuilderFunc = func(*Builder)

// Builder is a builder for a problem.
type Builder struct {
	problem *Problem
}

// Status sets the HTTP status code for the problem.
func (p *Builder) Status(status int) {
	p.problem.Status = status
}

// Detail sets the detail for the problem.
func (p *Builder) Detail(detail string) {
	p.problem.Detail = detail
}

// Title sets the title for the problem.
func (p *Builder) Title(title string) {
	p.problem.Title = title
}

// Type sets the type for the problem.
func (p *Builder) SetType(uri string) {
	p.problem.Type = uri
}

// Instance sets the instance for the problem.
func (p *Builder) SetInstance(uri string) {
	p.problem.Instance = uri
}

// Error sets the internal error for the problem.
func (p *Builder) Error(err error) {
	p.problem.err = err
}
