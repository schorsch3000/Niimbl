// Package plugin defines the niimbl plugin protocol and a small helper for
// writing plugins in Go.
//
// A plugin is an executable named niimbl-<name>, found in $PATH, next to the
// niimbl binary, or in the plugin directory. niimbl runs it with one of
// these subcommands:
//
//	niimbl-<name> describe
//	    Print a Manifest as JSON to stdout.
//
//	niimbl-<name> complete <flag> <prefix>
//	    Print completion candidates for a flag whose Complete is "dynamic"
//	    as a JSON array of Value to stdout. <flag> is empty for positional
//	    arguments.
//
//	niimbl-<name> render
//	    Read a RenderRequest as JSON from stdin, write a RenderResponse as
//	    JSON to stdout.
//
// Anything written to stderr is shown to the user as log output. A plugin
// never talks to the printer; niimbl owns the connection.
package plugin

// ProtocolVersion is the protocol version described in this package.
const ProtocolVersion = 1

// Flag types.
const (
	TypeString = "string"
	TypeInt    = "int"
	TypeFloat  = "float"
	TypeBool   = "bool"
	TypeEnum   = "enum" // string restricted to Values
)

// Completion hints.
const (
	CompleteNone    = ""
	CompleteFile    = "file"    // file names, optionally filtered by Extensions
	CompleteDir     = "dir"     // directory names
	CompleteDynamic = "dynamic" // ask the plugin via "complete"
)

// Manifest describes a plugin and its parameters.
type Manifest struct {
	Protocol    int    `json:"protocol"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Long is shown in "niimbl print <name> --help".
	Long    string `json:"long,omitempty"`
	Example string `json:"example,omitempty"`
	Flags   []Flag `json:"flags,omitempty"`
	// Args describes positional arguments. Nil means none are accepted.
	Args *Args `json:"args,omitempty"`
}

// Flag is a named parameter, exposed as --<name> on the command line.
type Flag struct {
	Name     string `json:"name"`
	Short    string `json:"short,omitempty"` // single letter
	Type     string `json:"type"`
	Help     string `json:"help"`
	Default  any    `json:"default,omitempty"`
	Required bool   `json:"required,omitempty"`
	// Repeated flags may be given several times and arrive as a list.
	Repeated bool `json:"repeated,omitempty"`
	// Values lists allowed values for TypeEnum, or suggestions otherwise.
	Values     []Value  `json:"values,omitempty"`
	Complete   string   `json:"complete,omitempty"`
	Extensions []string `json:"extensions,omitempty"` // for CompleteFile, without dot
}

// Args describes positional arguments.
type Args struct {
	Name       string   `json:"name"` // shown in usage, e.g. "TEXT"
	Help       string   `json:"help"`
	Min        int      `json:"min"`
	Max        int      `json:"max"` // -1 for unlimited
	Values     []Value  `json:"values,omitempty"`
	Complete   string   `json:"complete,omitempty"`
	Extensions []string `json:"extensions,omitempty"`
}

// Value is an allowed or suggested value with an optional description.
type Value struct {
	Value string `json:"value"`
	Help  string `json:"help,omitempty"`
}

// RenderRequest is sent to "render" on stdin.
type RenderRequest struct {
	Protocol int     `json:"protocol"`
	Printer  Printer `json:"printer"`
	Label    Label   `json:"label"`
	// Params holds flag values by flag name: string, float64 (for int and
	// float, as JSON numbers), bool, or a list of those for repeated flags.
	// Flags not given on the command line carry their default, if any.
	Params map[string]any `json:"params"`
	Args   []string       `json:"args"`
}

// Printer is the connected printer.
type Printer struct {
	Model       string `json:"model"`
	DPI         int    `json:"dpi"`
	PrintheadPx int    `json:"printhead_px"`
	Battery     *int   `json:"battery,omitempty"`
	Serial      string `json:"serial,omitempty"`
	Firmware    string `json:"firmware,omitempty"`
}

// Label is the inserted label and the canvas the plugin must fill.
//
// WidthPx x HeightPx is the exact image size to return, in reading
// orientation (niimbl rotates it for the printhead as needed).
type Label struct {
	WidthMM  float64 `json:"width_mm"`
	HeightMM float64 `json:"height_mm"`
	WidthPx  int     `json:"width_px"`
	HeightPx int     `json:"height_px"`
	DPI      int     `json:"dpi"`
	// Source tells where the size came from: "flag", "printer", "roll"
	// (learned barcode), or "config".
	Source string `json:"source"`
	Type   string `json:"type,omitempty"` // e.g. "with-gaps"
	// Roll information from the RFID tag, if available.
	Barcode   string `json:"barcode,omitempty"`
	Total     int    `json:"total,omitempty"`
	Used      int    `json:"used,omitempty"`
	Remaining int    `json:"remaining,omitempty"`
}

// Status values in RenderResponse.
const (
	StatusOK    = "ok"
	StatusError = "error"
)

// RenderResponse is written by "render" to stdout.
type RenderResponse struct {
	Status   string   `json:"status"`
	Message  string   `json:"message,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
	// Image is a base64 encoded PNG of exactly Label.WidthPx x
	// Label.HeightPx. Dark pixels print, light and transparent ones don't.
	Image string `json:"image,omitempty"`
}
