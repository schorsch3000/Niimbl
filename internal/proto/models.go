// Code generated from niimbluelib printer_models.ts (MIT, Copyright (c) 2024 MultiMote). DO NOT EDIT.

package proto

// Model describes static properties of a printer model.
type Model struct {
	Name string
	IDs  []int
	DPI  int
	// Direction is "left" when the image must be rotated 90 degrees
	// clockwise before sending, "top" when it is sent as is.
	Direction      string
	DensityMin     int
	DensityMax     int
	DensityDefault int
}

// Models is the known model library. Some ids are shared between models;
// the first match wins in ModelByID.
var Models = []Model{
	{Name: "A1", IDs: []int{7424}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "A1_PRO", IDs: []int{7424}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "A20", IDs: []int{2817}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "A203", IDs: []int{2818}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "A63", IDs: []int{2054}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 15, DensityDefault: 10},
	{Name: "A8", IDs: []int{256}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "A8_P", IDs: []int{273}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B1", IDs: []int{4096}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B1_PRO", IDs: []int{4097}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B1_SE", IDs: []int{4098}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B11", IDs: []int{51457}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "B16", IDs: []int{1792}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "B18", IDs: []int{3584}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "B18S", IDs: []int{3585}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "B2", IDs: []int{6913}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B2_PRO", IDs: []int{6912}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B203", IDs: []int{2816}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B21", IDs: []int{768}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B21_PRO", IDs: []int{785}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B21_C2B", IDs: []int{771, 775}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B21_L2B", IDs: []int{769}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B21S", IDs: []int{777}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B21S_C2B", IDs: []int{776}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B3", IDs: []int{52993}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B31", IDs: []int{5632}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B32", IDs: []int{2049}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 15, DensityDefault: 10},
	{Name: "B32R", IDs: []int{2050}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 15, DensityDefault: 10},
	{Name: "B3S", IDs: []int{256, 260, 262}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B3S_A", IDs: []int{275}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B3S_P", IDs: []int{272}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B4", IDs: []int{6656}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B4_PRO", IDs: []int{6657}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "B50", IDs: []int{51713}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "B50W", IDs: []int{51714}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "BETTY", IDs: []int{2561}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "C1", IDs: []int{5120}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "D101", IDs: []int{2560}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "D11", IDs: []int{512}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "D11_H", IDs: []int{528}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "D11_PRO", IDs: []int{531}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "D110", IDs: []int{2304, 2305}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "D110_M", IDs: []int{2320}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "D11S", IDs: []int{514}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "EP1C", IDs: []int{5121}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "EP2M_H", IDs: []int{4610}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "EP3M", IDs: []int{6402}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "ET10", IDs: []int{5376}, DPI: 203, Direction: "top", DensityMin: 3, DensityMax: 3, DensityDefault: 3},
	{Name: "FUST", IDs: []int{513}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "H1", IDs: []int{3840}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "H1S", IDs: []int{4352}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "HI_D110", IDs: []int{2305}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 3},
	{Name: "HI_NB_D11", IDs: []int{512}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "JC_M90", IDs: []int{51461}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "JCB3S", IDs: []int{256}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 2},
	{Name: "K2", IDs: []int{6144}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "K3", IDs: []int{4864}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "K3_ITD", IDs: []int{4868}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "K3_W", IDs: []int{4865}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "K4", IDs: []int{7168}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 15, DensityDefault: 7},
	{Name: "M2_H", IDs: []int{4608}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "M3", IDs: []int{6400}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "MP3K", IDs: []int{4866}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "MP3K_W", IDs: []int{4867}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "N1", IDs: []int{3586}, DPI: 203, Direction: "left", DensityMin: 1, DensityMax: 3, DensityDefault: 2},
	{Name: "P1", IDs: []int{1024}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "P18", IDs: []int{1026}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "P1S", IDs: []int{1025}, DPI: 300, Direction: "left", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "S1", IDs: []int{51458}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "S3", IDs: []int{51460}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "S6", IDs: []int{261, 259, 258, 257}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "S6_P", IDs: []int{274}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "T2S", IDs: []int{53250}, DPI: 203, Direction: "top", DensityMin: 1, DensityMax: 20, DensityDefault: 15},
	{Name: "T6", IDs: []int{51715}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "T7", IDs: []int{51717}, DPI: 203, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "T8", IDs: []int{51718}, DPI: 300, Direction: "top", DensityMin: 6, DensityMax: 15, DensityDefault: 10},
	{Name: "T8S", IDs: []int{2053}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 15, DensityDefault: 10},
	{Name: "TP2M_H", IDs: []int{4609}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 5, DensityDefault: 3},
	{Name: "Z401", IDs: []int{2051}, DPI: 300, Direction: "top", DensityMin: 1, DensityMax: 15, DensityDefault: 10},
}

// ModelByID looks up a model by the id reported with InfoModelID.
func ModelByID(id int) (Model, bool) {
	for _, m := range Models {
		for _, i := range m.IDs {
			if i == id {
				return m, true
			}
		}
	}
	return Model{}, false
}
