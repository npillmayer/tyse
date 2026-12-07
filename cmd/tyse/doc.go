// Command tyse renders a prepared publication or an HTML document to a PDF file.
//
// Select one input mode:
//
//	tyse --publication prepared-project --template pages.html --output book.pdf
//	tyse --html content.html --font body.ttf --template pages.html --output book.pdf
//	tyse --html content.html --fonts fonts.yaml --template pages.html --output book.pdf
//
// A prepared project contains tyse-project.json and all of its inventoried inputs.
// In manual mode, --font and --fonts are mutually exclusive. --css adds a content
// stylesheet in manual mode; --template-css adds a template stylesheet in either
// mode. Relative CLI paths resolve against the working directory. Font paths in
// a mapping resolve against the mapping's directory.
//
// Content must use supported HTML/CSS and hyphens:none. Fonts must be static,
// single-face monochrome TrueType fonts supported by the OpenType and PDF loaders.
// CSS controls article starts. The command does not fetch linked stylesheets,
// discover fonts, or create the output directory.
//
// Help and version text go to stdout; completion messages and errors go to stderr.
// Exit codes are 0 for success, 2 for usage or input-alias errors, 1 for processing
// errors, and 130 for cancellation. SIGINT and SIGTERM cancel the render at its
// supported cancellation boundaries. Run tyse --help for the complete flag list.
package main
