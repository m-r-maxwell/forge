package templates

import _ "embed"

//go:embed blank.tmpl
var BLANK string

//go:embed web.tmpl
var WEB string

//go:embed grpc.tmpl
var GRPC string

//go:embed cli.tmpl
var CLI string

//go:embed mw.tmpl
var MW string

//go:embed mdl.tmpl
var MDL string

//go:embed cliroot.tmpl
var CLIROOT string

//go:embed py.tmpl
var PY string

//go:embed task.yaml
var TASK string

//go:embed py_gui.tmpl
var PYGUI string

//go:embed docker.tmpl
var DOCKER string

//go:embed python-class.tmpl
var PYCLASS string

//go:embed service.tmpl
var SERVICE string
