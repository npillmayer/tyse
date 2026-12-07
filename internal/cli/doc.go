// Package cli runs the TySE command with caller-supplied arguments and writers.
//
// Call [Run] with a context, an argument slice whose first element is the program
// name, and separate stdout/stderr writers. Run returns an exit code; it does not
// terminate the process or install signal handlers. The command entry point owns
// those responsibilities, so tests and other callers can invoke Run directly.
//
// Use --publication DIR for a prepared project, or --html FILE with exactly one
// of --font FILE and --fonts FILE for manual input. Both modes require --template
// and --output. Project mode rejects manual HTML, content CSS and font overrides.
// --template-css applies in either mode. Article starts follow publication CSS.
package cli
