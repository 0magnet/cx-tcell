package cxtcell

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// LibraryName is the name --enable takes. The library reaches the terminal,
// so a program calls it only under --enable=tcell.
const LibraryName = "tcell"

// Library returns the tcell library for extension.LibraryRegister. The
// functions of a common shape are bound through the adapters of extension, the
// others have handlers. They run on the old loop, so a program that calls
// one runs there under --executor=auto.
func Library() extension.Library {
	return extension.Library{
		LibraryName:   LibraryName,
		LibraryRunEnd: ScreenClose,
		LibraryFunctions: []extension.Function{
			extension.Bind("tcell.ScreenOpen", extension.NoneToBoolStr(ScreenOpen)),
			extension.Bind("tcell.ScreenOpenSimulated", extension.I32I32ToBoolStr(ScreenOpenSimulated)),
			extension.Bind("tcell.ScreenClose", extension.NoneToNone(ScreenClose)),
			extension.Bind("tcell.ScreenSizeGet", extension.NoneToI32I32(ScreenSizeGet)),
			extension.Bind("tcell.ScreenClear", extension.NoneToNone(ScreenClear)),
			extension.Bind("tcell.ScreenShow", extension.NoneToNone(ScreenShow)),
			extension.Bind("tcell.ScreenRedraw", extension.NoneToNone(ScreenRedraw)),
			extension.Bind("tcell.CursorHide", extension.NoneToNone(CursorHide)),
			{FunctionName: "tcell.CellSet", FunctionInputs: "i32 i32 str i32 i32 i32", FunctionRun: opCellSet},
			{FunctionName: "tcell.CellGet", FunctionInputs: "i32 i32", FunctionOutputs: "str i32 i32 i32", FunctionRun: opCellGet},
			{FunctionName: "tcell.TextSet", FunctionInputs: "i32 i32 str i32 i32 i32", FunctionRun: opTextSet},
			{FunctionName: "tcell.EventRead", FunctionInputs: "i32", FunctionOutputs: "i32 i32 i32 i32 i32 i32", FunctionRun: opEventRead},
			extension.Bind("tcell.EventKeyPost", extension.I32I32I32ToNone(func(key int32, character int32, modifiers int32) { EventKeyPost(key, character, modifiers) })),
		},
	}
}

func opCellSet(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
	CellSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), string(inputs[2].StrBytesGet(prgrm)), inputs[3].I32Get(prgrm), inputs[4].I32Get(prgrm), inputs[5].I32Get(prgrm))
}

func opCellGet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	text, foreground, background, attributes := CellGet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm))
	outputs[0].StrBytesSet(prgrm, []byte(text))
	outputs[1].I32Set(prgrm, foreground)
	outputs[2].I32Set(prgrm, background)
	outputs[3].I32Set(prgrm, attributes)
}

func opTextSet(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
	TextSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), string(inputs[2].StrBytesGet(prgrm)), inputs[3].I32Get(prgrm), inputs[4].I32Get(prgrm), inputs[5].I32Get(prgrm))
}

func opEventRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	kind, key, character, modifiers, columns, rows := EventRead(inputs[0].I32Get(prgrm))
	for index, value := range [...]int32{kind, key, character, modifiers, columns, rows} {
		outputs[index].I32Set(prgrm, value)
	}
}
