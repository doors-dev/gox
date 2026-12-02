# v0.4.1

## Changed

- LSP: gopls's `structtag` analyzer is turned off, in `.go` files as well as `.gox`. It reported Doors path-model tags such as `` `"/post/:ID":"view | edit"` `` as bad struct tags. GoX sets `"structtag": false` in the settings it passes to gopls, overriding the editor's own value.

## Fixed

- Formatter: in `.gox` files, a generic call with one argument written over several lines, such as `doors.RouteModel[P](` with the argument on the next line, had its argument pulled up onto the call's line and ended in `),)`. Conversions written over several lines, such as `(*T)(` with the operand on the next line, had the same problem. Both now keep their layout like any other call.
