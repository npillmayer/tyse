// Package typeset renders local HTML or a prepared publication as a complete PDF.
//
// # Choose inputs
//
// Set [Options.PublicationDir] to use a verified project, or set [Options.HTMLFile]
// with exactly one of [Options.FontFile] and [Options.FontsFile] for manual input.
// [Options.TemplateFile] is required in both modes. Relative option paths use the
// process working directory; font-mapping paths use the mapping's directory.
//
// Project mode loads the declared HTML, ordered styles and font mapping from
// verified snapshots. Manual mode accepts explicit files and optional content
// CSS. Template CSS is separate from content CSS in both modes. The content
// loader's normal cascade determines article starts; no application break policy
// overrides those declarations.
//
// # Render and publish
//
// [Render] returns complete PDF bytes and a [Summary] without writing a file.
// [RenderFile] also protects input files against output aliases and atomically
// replaces the destination after successful rendering. Prefer RenderFile when
// writing a PDF. [WriteFile] is a lower-level publication helper: it does not
// validate PDF bytes or check their destination against rendering inputs.
//
// Calls require a nonnil context. Errors return no partial PDF and a zero Summary;
// cancellation is observed between stages and at supported library boundaries.
// Each render owns its services and retained fonts until painting completes.
//
// # Supported inputs
//
// Use hyphens:none content and static, single-face monochrome TrueType fonts.
// Linked stylesheet elements and unsupported HTML/CSS are reported as source
// errors; resources and fonts are not fetched implicitly. A font mapping selects
// concrete default, style-rule and fallback faces; it does not synthesize styles.
package typeset
