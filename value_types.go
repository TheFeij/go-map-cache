package mapcache

type ValueType int32

const (
	ValueTypeString = iota
	ValueTypeInt
	ValueTypeFloat
	ValueTypeBool
	ValueTypeSlice
	ValueTypeMap
	ValueTypeStruct
	ValueTypeUnknown
)
