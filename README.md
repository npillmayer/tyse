# TySE

TySE is an opinionated typesetting CLI under development. It will read
`hugo-adapter`'s assembled publication and an HTML page-template collection,
then produce one PDF in one pagination job. Articles start on a new page by
default; continuous flow is configurable. Printed page numbers and a numbered
table of contents are deferred. The CLI framework is `github.com/urfave/cli/v3`.

TySE assembles the sibling typesetting modules, choosing their concrete services
and application policies. Fonts and shaping use `opentype` through the
`typography` adapters; pagination uses `pagelayout`; PDF output uses `docrender`.
Reusable functionality and changes to those libraries belong in their owning
modules and are handled separately.

The repository currently contains the initial design, not an executable CLI:

- [Design and module responsibilities](doc/DESIGN.md)
- [Implementation plan](doc/IMPLEMENTATION-PLAN.md)
- [Publication input and article boundaries](doc/MULTI-SOURCE-CONTENT.md)

The integration blueprints are [tytui/tycli](../tytui/tycli/README.md) and the
closer end-to-end [tytui PDF demo](../tytui/demo/README.md).
