// Package easyjsonmodel holds struct definitions with the same JSON shape as
// the benchmark protobuf messages, plus easyjson-generated codecs.
package easyjsonmodel

type Status int32

const (
	Status_STATUS_UNSPECIFIED Status = 0
	Status_STATUS_ACTIVE      Status = 1
	Status_STATUS_DISABLED    Status = 2
)

//easyjson:json
type Child struct {
	ChildName string `json:"ChildName,omitempty"`
	ChildID   int32  `json:"childid,omitempty"`
}

//easyjson:json
type ValueTypes struct {
	DoubleValue   float64 `json:"DoubleValue,omitempty"`
	Int64Value    int64   `json:"Int64Value,omitempty"`
	Uint64Value   uint64  `json:"Uint64Value,omitempty"`
	Sint64Value   int64   `json:"Sint64Value,omitempty"`
	Fixed64Value  uint64  `json:"Fixed64Value,omitempty"`
	Sfixed64Value int64   `json:"Sfixed64Value,omitempty"`
	FloatValue    float32 `json:"FloatValue,omitempty"`
	Int32Value    int32   `json:"Int32Value,omitempty"`
	Uint32Value   uint32  `json:"Uint32Value,omitempty"`
	Sint32Value   int32   `json:"Sint32Value,omitempty"`
	Fixed32Value  uint32  `json:"Fixed32Value,omitempty"`
	Sfixed32Value int32   `json:"Sfixed32Value,omitempty"`
	Status        Status  `json:"Status,omitempty"`
	BoolValue     bool    `json:"BoolValue,omitempty"`
}

//easyjson:json
type AllTypes struct {
	Scores        map[string]int32       `json:"Scores,omitempty"`
	M1            map[int32]int32        `json:"m1,omitempty"`
	M2            map[int64]int32        `json:"m2,omitempty"`
	M3            map[uint32]int32       `json:"m3,omitempty"`
	M4            map[uint64]int32       `json:"m4,omitempty"`
	M5            map[int32]int32        `json:"m5,omitempty"`
	M6            map[int64]int32        `json:"m6,omitempty"`
	M7            map[uint32]int32       `json:"m7,omitempty"`
	M8            map[uint64]int32       `json:"m8,omitempty"`
	M9            map[int32]int32        `json:"m9,omitempty"`
	M10           map[int64]int32        `json:"m10,omitempty"`
	Values        map[string]*ValueTypes `json:"values,omitempty"`
	Next          *AllTypes              `json:"next,omitempty"`
	Children      map[uint64]*AllTypes   `json:"children,omitempty"`
	M13           map[string][]byte      `json:"m13,omitempty"`
	M14           map[string]Status      `json:"m14,omitempty"`
	StringValue   string                 `json:"StringValue,omitempty"`
	BytesValue    []byte                 `json:"BytesValue,omitempty"`
	Child         Child                  `json:"Child,omitempty"`
	Numbers       []int32                `json:"Numbers,omitempty"`
	Tags          []string               `json:"Tags,omitempty"`
	DoubleValue   float64                `json:"DoubleValue,omitempty"`
	Int64Value    int64                  `json:"Int64Value,omitempty"`
	Uint64Value   uint64                 `json:"Uint64Value,omitempty"`
	Sint64Value   int64                  `json:"Sint64Value,omitempty"`
	Fixed64Value  uint64                 `json:"Fixed64Value,omitempty"`
	Sfixed64Value int64                  `json:"Sfixed64Value,omitempty"`
	FloatValue    float32                `json:"FloatValue,omitempty"`
	Int32Value    int32                  `json:"Int32Value,omitempty"`
	Uint32Value   uint32                 `json:"Uint32Value,omitempty"`
	Sint32Value   int32                  `json:"Sint32Value,omitempty"`
	Fixed32Value  uint32                 `json:"Fixed32Value,omitempty"`
	Sfixed32Value int32                  `json:"Sfixed32Value,omitempty"`
	Status        Status                 `json:"Status,omitempty"`
	BigTag        int32                  `json:"big_tag,omitempty"`
	BoolValue     bool                   `json:"BoolValue,omitempty"`
}
