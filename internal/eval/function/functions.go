package function

import (
	"github.com/hashicorp/go-cty-funcs/crypto"
	"github.com/hashicorp/go-cty-funcs/encoding"
	"github.com/hashicorp/go-cty-funcs/filesystem"
	"github.com/hashicorp/go-cty-funcs/uuid"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

// Registry returns the complete function table for use in HCL expression
// evaluation.
// The workingDir parameter scopes filesystem functions to the caller's
// effective directory.
func Registry(workingDir string) map[string]function.Function {
	return map[string]function.Function{
		// String
		"chomp":        stdlib.ChompFunc,
		"endswith":     EndsWith(),
		"format":       stdlib.FormatFunc,
		"join":         stdlib.JoinFunc,
		"lower":        stdlib.LowerFunc,
		"regexreplace": stdlib.RegexReplaceFunc,
		"replace":      stdlib.ReplaceFunc,
		"split":        stdlib.SplitFunc,
		"startswith":   StartsWith(),
		"strlen":       stdlib.StrlenFunc,
		"substr":       stdlib.SubstrFunc,
		"trim":         stdlib.TrimFunc,
		"trimprefix":   stdlib.TrimPrefixFunc,
		"trimspace":    stdlib.TrimSpaceFunc,
		"trimsuffix":   stdlib.TrimSuffixFunc,
		"upper":        stdlib.UpperFunc,

		// Number
		"max":      stdlib.MaxFunc,
		"min":      stdlib.MinFunc,
		"parseint": stdlib.ParseIntFunc,

		// Collection
		"coalesce": stdlib.CoalesceFunc,
		"compact":  stdlib.CompactFunc,
		"concat":   stdlib.ConcatFunc,
		"contains": stdlib.ContainsFunc,
		"distinct": stdlib.DistinctFunc,
		"element":  stdlib.ElementFunc,
		"flatten":  stdlib.FlattenFunc,
		"keys":     stdlib.KeysFunc,
		"length":   stdlib.LengthFunc,
		"lookup":   stdlib.LookupFunc,
		"merge":    stdlib.MergeFunc,
		"slice":    stdlib.SliceFunc,
		"sort":     stdlib.SortFunc,
		"values":   stdlib.ValuesFunc,

		// Encoding
		"base64decode": encoding.Base64DecodeFunc,
		"base64encode": encoding.Base64EncodeFunc,
		"jsondecode":   stdlib.JSONDecodeFunc,
		"jsonencode":   stdlib.JSONEncodeFunc,
		"urlencode":    encoding.URLEncodeFunc,

		// Crypto
		"md5":    crypto.Md5Func,
		"sha256": crypto.Sha256Func,

		// Filesystem
		"abspath":    filesystem.AbsPathFunc,
		"basename":   filesystem.BasenameFunc,
		"dirname":    filesystem.DirnameFunc,
		"file":       filesystem.MakeFileFunc(workingDir, false),
		"filebase64": filesystem.MakeFileFunc(workingDir, true),
		"fileexists": filesystem.MakeFileExistsFunc(workingDir),
		"fileset":    filesystem.MakeFileSetFunc(workingDir),
		"pathexpand": filesystem.PathExpandFunc,

		// Datetime
		"formatdate": stdlib.FormatDateFunc,

		// Regex
		"regex":    stdlib.RegexFunc,
		"regexall": stdlib.RegexAllFunc,

		// UUID
		"uuid": uuid.V4Func,

		// Conversion
		"tobool":   stdlib.MakeToFunc(cty.Bool),
		"tonumber": stdlib.MakeToFunc(cty.Number),
		"tostring": stdlib.MakeToFunc(cty.String),

		// Environment
		"env": Env(),

		// Runtime
		"os":   OS(),
		"arch": Arch(),
	}
}
