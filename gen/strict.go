package gen

import (
	"fmt"
	"io"
	"strings"

	"github.com/glycerine/greenpack/cfg"
)

// The -strict pass: UnmarshalMsgStrict and UnmarshalMsgStrictState for
// each struct, decoding under the strict profile of msgp/strict.go.
//
// It prints its own code from the type tree rather than reusing the
// lenient unmarshal traversal: strict decoding starts from a zero value,
// reads each field at most once (zids must increase), and supports only
// the field types that have exactly one encoding.

func strict(w io.Writer, cfg *cfg.GreenConfig) *strictGen {
	return &strictGen{p: printer{w: w, cfg: cfg}, cfg: cfg}
}

type strictGen struct {
	passes
	p   printer
	cfg *cfg.GreenConfig
	n   int // index variable counter, per method
}

func (g *strictGen) Method() Method { return Strict }

func (g *strictGen) Execute(p Elem) error {
	if !g.p.ok() {
		return g.p.err
	}
	p = g.applyall(p)
	if p == nil || !IsPrintable(p) {
		return nil
	}
	s, ok := p.(*Struct)
	if !ok {
		return nil // only structs get strict methods
	}
	code, err := g.structCode(s)
	if err != nil {
		return err
	}
	g.p.print(code)
	return g.p.err
}

func (g *strictGen) structCode(s *Struct) (string, error) {
	name := s.TypeName()
	pre := g.cfg.MethodPrefix
	if s.GenericBracket() != "" {
		return "", fmt.Errorf("-strict: %s: generic types are not supported", name)
	}
	if s.AsTuple {
		return "", fmt.Errorf("-strict: %s: tuple structs are not supported", name)
	}

	// The field table, as the lenient decoder has it: fields with zids
	// first, at index = zid, then placeholders.
	hasZids, numZids := false, 0
	for i, f := range s.Fields {
		if f.ZebraId >= 0 {
			hasZids = true
			if f.ZebraId != int64(i) {
				return "", fmt.Errorf("-strict: %s.%s: zid %d is at field index %d; zids must be dense from 0", name, f.FieldName, f.ZebraId, i)
			}
			numZids = i + 1
		}
	}
	var keys, skips []string
	for _, f := range s.Fields {
		key := f.FieldTagZidClue
		if f.Skip {
			key = ""
		}
		keys = append(keys, fmt.Sprintf("%q", key))
		skips = append(skips, fmt.Sprintf("%v", f.Skip))
	}
	schema := "zstrictSchema" + name

	critical := len(s.Fields) > 0 && hasZids && s.Fields[0].FieldName == "Critical" && !s.Fields[0].Skip
	if critical {
		sl, ok := s.Fields[0].FieldElem.(*Slice)
		be, ok2 := (*BaseElem)(nil), false
		if ok {
			be, ok2 = sl.Els.(*BaseElem)
		}
		critical = ok && ok2 && be.Value == Uint16
	}

	var b strings.Builder
	fmt.Fprintf(&b, "\n// %s is %s's field table for strict decoding.\nvar %s = msgp.StrictSchema{\n\tKeys: []string{%s},\n\tSkip: []bool{%s},\n\tHasZids: %v,\n\tNumZids: %d,\n}\n",
		schema, name, schema, strings.Join(keys, ", "), strings.Join(skips, ", "), hasZids, numZids)

	fmt.Fprintf(&b, `
// %sUnmarshalMsgStrict decodes bts, which must hold exactly one %s, under
// the strict profile (msgp/strict.go): it accepts only what %sMarshalMsg
// writes, apart from fields an older writer left out or a newer one added.
func (z *%s) %sUnmarshalMsgStrict(bts []byte) error {
	st := msgp.NewStrict(bts)
	o, err := z.%sUnmarshalMsgStrictState(st, bts)
	if err != nil {
		return err
	}
	return st.Finish(o)
}

// %sUnmarshalMsgStrictState decodes one %s from the front of bts, as part
// of the strict decode st, and returns the rest.
func (z *%s) %sUnmarshalMsgStrictState(st *msgp.Strict, bts []byte) (o []byte, err error) {
	*z = %s{}
	var n uint32
	n, bts, err = st.BeginStruct(bts)
	if err != nil {
		return
	}
	var order msgp.ZidOrder
	for ; n > 0; n-- {
		key := bts
		var i int
		i, bts, err = st.Key(bts, &%s, &order)
		if err != nil {
			return
		}
		switch i {
`, pre, name, pre, name, pre, pre, pre, name, name, pre, name, schema)

	g.n = 0
	for i, f := range s.Fields {
		if f.Skip {
			continue
		}
		read, err := g.read(f.FieldElem, "z."+f.FieldName, name+"."+f.FieldName)
		if err != nil {
			return "", err
		}
		// Rule 12: a field present with a value the writer omits. The
		// test is the one fieldsNotEmpty applies for the writer.
		if !g.cfg.SerzEmpty || f.OmitEmpty {
			var e strings.Builder
			om := emptyOmitter(&printer{w: &e, cfg: g.cfg}, s.vname)
			next(om, f.FieldElem, &extra{pointerOrIface: f.IsPointer || f.IsIface})
			if empty := strings.TrimSpace(stripComment(e.String())); empty != "false" {
				read += fmt.Sprintf("if %s {\n\terr = st.Present(key)\n\treturn\n}\n", empty)
			}
		}
		fmt.Fprintf(&b, "\t\tcase %d:\n%s", i, indent(read, "\t\t\t"))
	}
	fmt.Fprintf(&b, `		default:
			bts, err = st.SkipField(key,bts)
			if err != nil {
				return
			}
		}
	}
	st.EndStruct()
`)
	if critical {
		fmt.Fprintf(&b, "\tif err = msgp.CheckCritical(st, bts, z.Critical, %d); err != nil {\n\t\treturn\n\t}\n", numZids)
	}
	b.WriteString("\to = bts\n\treturn\n}\n")
	return b.String(), nil
}

// stripComment drops the "// ..." the omitEmpty printer appends.
func stripComment(s string) string {
	if i := strings.Index(s, "//"); i >= 0 {
		return s[:i]
	}
	return s
}

func indent(code, tab string) string {
	lines := strings.Split(strings.TrimRight(code, "\n"), "\n")
	return tab + strings.Join(lines, "\n"+tab) + "\n"
}

const strictErrcheck = "if err != nil {\n\treturn\n}\n"

var strictBase = map[Primitive]string{
	Uint8:    "Uint8",
	Byte:     "Uint8",
	Uint16:   "Uint16",
	Uint32:   "Uint32",
	Uint64:   "Uint64",
	Bool:     "Bool",
	String:   "String",
	Bytes:    "Bytes",
	Time:     "Time",
	Duration: "Duration",
}

// read returns statements that read one value of e's type into target.
func (g *strictGen) read(e Elem, target, field string) (string, error) {
	unsupported := func() (string, error) {
		return "", fmt.Errorf("-strict: field %s: type %s is not supported (supported: uint8..uint64, byte, bool, string, []byte, [N]byte, time.Time, time.Duration, structs, named types of these, slices, and maps with string or integer keys)", field, e.TypeName())
	}
	switch e := e.(type) {
	case *BaseElem:
		if e.ShimToBase != "" || e.ShimFromBase != "" {
			return unsupported()
		}
		if e.Value == IDENT {
			// A struct defined elsewhere, also generated with -strict.
			return fmt.Sprintf("bts, err = %s.%sUnmarshalMsgStrictState(st, bts)\n%s", target, g.cfg.MethodPrefix, strictErrcheck), nil
		}
		m, ok := strictBase[e.Value]
		if !ok {
			return unsupported()
		}
		if !e.Convert {
			return fmt.Sprintf("%s, bts, err = st.%s(bts)\n%s", target, m, strictErrcheck), nil
		}
		return fmt.Sprintf("{\n\tvar v %s\n\tv, bts, err = st.%s(bts)\n%s\t%s = %s(v)\n}\n",
			e.BaseType(), m, indent(strictErrcheck, "\t"), target, e.FromBase()), nil
	case *Struct:
		if strings.HasPrefix(e.TypeName(), "struct{") || e.GenericBracket() != "" {
			return unsupported()
		}
		return fmt.Sprintf("bts, err = %s.%sUnmarshalMsgStrictState(st, bts)\n%s", target, g.cfg.MethodPrefix, strictErrcheck), nil
	case *Array:
		if be, ok := e.Els.(*BaseElem); ok && be.Value == Byte && !be.Convert {
			return fmt.Sprintf("bts, err = st.Exact(bts, %s[:])\n%s", target, strictErrcheck), nil
		}
		return unsupported()
	case *Map:
		g.n++
		id := fmt.Sprintf("zm%d", g.n)
		inner, err := g.read(e.Value, id+"v", field+"[value]")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`{
    var %[1]sn uint32
    %[2]s, %[1]sn, bts, err = msgp.MakeMap[%[3]s](st,bts)
    if err != nil {return}
    var %[1]sk %[4]s
    for %[1]si:=uint32(0); %[1]si<%[1]sn; %[1]si++ {
        %[1]sk,bts,err=msgp.MapKey(st,bts,%[1]sk,%[1]si>0)
        if err!=nil {return}
        var %[1]sv %[5]s
        %[6]s
        %[2]s[%[1]sk]=%[1]sv
    }
    st.EndStruct()
}
`, id, target, e.TypeName(), e.KeyDeclTyp, e.Value.TypeName(), inner), nil
	case *Slice:
		g.n++
		idx := fmt.Sprintf("zi%d", g.n)
		inner, err := g.read(e.Els, target+"["+idx+"]", field+"[]")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s, bts, err = msgp.MakeSlice[%s](st, bts)\n%sfor %s := range %s {\n%s}\n",
			target, e.TypeName(), strictErrcheck, idx, target, indent(inner, "\t")), nil
	}
	return unsupported()
}
