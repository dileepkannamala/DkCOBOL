package sema

import (
	"strings"

	"cobc/internal/ast"
)

type Kind int

const (
	KindGroup Kind = iota
	KindAlnum
	KindNumeric
	KindNumericEdited
	KindIndex
	KindPointer
)

type CondName struct {
	Name   string
	Parent *Symbol
	Values []*ast.Value
	Thru   *ast.Value
}

type Symbol struct {
	Name         string
	Level        int
	Item         *ast.DataItem
	Parent       *Symbol
	Children     []*Symbol
	Kind         Kind
	Usage        string
	Pic          *Picture
	Digits       int
	Scale        int
	Signed       bool
	SignSep      bool
	Size         int
	ElemSize     int
	Offset       int
	Section      string
	OccursCount  int
	Leaf         bool
	IsLinkage    bool
	LinkageIndex int
	IsFiller     bool
	IsFileRecord bool
	FileName     string
	CondNames    map[string]*CondName
}

func (s *Symbol) IsNumeric() bool {
	return s.Kind == KindNumeric
}

func (s *Symbol) IsAlnum() bool {
	return s.Kind == KindAlnum || s.Kind == KindNumericEdited
}

type FileInfo struct {
	Name       string
	AssignTo   string
	Org        string
	Access     string
	RecordKey  string
	AltKey     string
	StatusSym  *Symbol
	Record     *Symbol
	Status     string
	Sequential bool
}

type Program struct {
	AST            *ast.Program
	Name           string
	Symbols        []*Symbol
	ByName         map[string][]*Symbol
	WSSize         int
	LSSize         int
	LinkSize       int
	Params         []*Symbol
	Paragraphs     map[string]int
	ParagraphOrder []string
	Sections       map[string]bool
	Errors         []string
	Files          map[string]*FileInfo
	FileOrder      []string
	LocalSym       map[string]bool
	CondByName     map[string]*CondName
	RecByName      map[string]*FileInfo
}

func Analyze(p *ast.Program) *Program {
	pr := &Program{
		AST:        p,
		Name:       p.Name,
		ByName:     map[string][]*Symbol{},
		Paragraphs: map[string]int{},
		Sections:   map[string]bool{},
		Files:      map[string]*FileInfo{},
		LocalSym:   map[string]bool{},
		CondByName: map[string]*CondName{},
		RecByName:  map[string]*FileInfo{},
	}
	if p.Data != nil {
		pr.buildSections(p.Data)
	}
	if p.Proc != nil {
		pr.collectParagraphs(p.Proc)
	}
	if p.Env != nil {
		pr.buildFiles(p.Env)
	}
	return pr
}

func (pr *Program) errf(f string, a ...interface{}) {
	pr.Errors = append(pr.Errors, "semantic: "+f)
}

func (pr *Program) buildSections(d *ast.DataDivision) {
	ws, wsize := pr.buildSection(d.WorkingStorage, "WS")
	pr.WSSize = wsize
	ls, lsize := pr.buildSection(d.LocalStorage, "LS")
	pr.LSSize = lsize
	lk, lsize2 := pr.buildSection(d.Linkage, "LK")
	pr.LinkSize = lsize2
	for _, s := range lk {
		s.IsLinkage = true
		s.LinkageIndex = len(pr.Params)
		pr.Params = append(pr.Params, s)
	}
	if len(d.FileSection) > 0 {
		fs, _ := pr.buildSection(d.FileSection, "FILE")
		pr.Symbols = append(pr.Symbols, fs...)
	}
	pr.Symbols = append(pr.Symbols, ws...)
	pr.Symbols = append(pr.Symbols, ls...)
	pr.Symbols = append(pr.Symbols, lk...)
	pr.registerAll()
}

func (pr *Program) buildSection(items []*ast.DataItem, section string) ([]*Symbol, int) {
	var syms []*Symbol
	cur := 0
	idxNames := map[string]bool{}
	for _, it := range items {
		s := pr.mkSymbol(it, section)
		collectIndexNames(s, idxNames)
		if it.Redefines != "" {
			ref := findByName(syms, it.Redefines)
			if ref != nil {
				s.Offset = ref.Offset
			} else {
				s.Offset = cur
			}
		} else {
			s.Offset = cur
		}
		sz := pr.layout(s, s.Offset)
		if it.Redefines != "" {
			if s.Offset+sz > cur {
				cur = s.Offset + sz
			}
		} else {
			cur = s.Offset + sz
		}
		syms = append(syms, s)
	}
	for name := range idxNames {
		is := &Symbol{Name: name, Kind: KindIndex, Usage: "INDEX", Size: 8, ElemSize: 8, Offset: cur, Section: section, Leaf: true}
		cur += 8
		syms = append(syms, is)
	}
	return syms, cur
}

func collectIndexNames(s *Symbol, m map[string]bool) {
	if s.Item != nil && s.Item.Occurs != nil {
		for _, n := range s.Item.Occurs.IndexedBy {
			m[n] = true
		}
	}
	for _, c := range s.Children {
		collectIndexNames(c, m)
	}
}

func (pr *Program) mkSymbol(it *ast.DataItem, section string) *Symbol {
	s := &Symbol{
		Name:      it.Name,
		Level:     it.Level,
		Item:      it,
		Section:   section,
		IsFiller:  it.Filler,
		Usage:     it.Usage,
		SignSep:   it.SignSep,
		CondNames: map[string]*CondName{},
	}
	if s.Usage == "" {
		s.Usage = "DISPLAY"
	}
	if it.Filler && s.Name == "" {
		s.Name = "FILLER"
	}
	if it.HasPicture {
		s.Pic = ParsePicture(it.Picture)
		s.Digits = s.Pic.Digits
		s.Scale = s.Pic.Scale
		s.Signed = s.Pic.Signed || it.SignSep
		switch s.Pic.Kind {
		case PicNumeric:
			s.Kind = KindNumeric
		case PicNumericEdited:
			s.Kind = KindNumericEdited
		default:
			s.Kind = KindAlnum
		}
	}
	if it.Occurs != nil {
		s.OccursCount = it.Occurs.Count
		if s.OccursCount < 1 {
			s.OccursCount = 1
		}
	}
	for _, c := range it.Children {
		cs := pr.mkSymbol(c, section)
		cs.Parent = s
		s.Children = append(s.Children, cs)
	}
	if len(s.Children) == 0 {
		s.Leaf = true
		if !it.HasPicture {
			s.Kind = KindAlnum
			s.Pic = &Picture{Kind: PicAlnum, DisplayLen: 1, Raw: "X"}
			s.Digits = 0
			s.Scale = 0
		}
	} else {
		s.Kind = KindGroup
	}
	for _, cn := range it.Cond88 {
		s.CondNames[cn.Name] = &CondName{Name: cn.Name, Parent: s, Values: cn.Values}
	}
	return s
}

func (pr *Program) layout(s *Symbol, base int) int {
	if s.Leaf {
		es := storageSize(s)
		s.ElemSize = es
		if s.OccursCount > 1 {
			s.Size = es * s.OccursCount
		} else {
			s.Size = es
		}
		return s.Size
	}
	cur := base
	for _, c := range s.Children {
		if c.Item != nil && c.Item.Redefines != "" {
			ref := findByName(s.Children, c.Item.Redefines)
			if ref != nil {
				c.Offset = ref.Offset
			} else {
				c.Offset = cur
			}
		} else {
			c.Offset = cur
		}
		sz := pr.layout(c, c.Offset)
		if c.Item != nil && c.Item.Redefines != "" {
			if c.Offset+sz > cur {
				cur = c.Offset + sz
			}
		} else {
			cur = c.Offset + sz
		}
	}
	one := cur - base
	s.ElemSize = one
	if s.OccursCount > 1 {
		s.Size = one * s.OccursCount
	} else {
		s.Size = one
	}
	return s.Size
}

func storageSize(s *Symbol) int {
	switch s.Usage {
	case "COMP-3":
		d := s.Digits
		if d < 1 {
			d = 1
		}
		return (d+2)/2 + 0
	case "COMP":
		d := s.Digits
		if d < 1 {
			d = 1
		}
		if d <= 4 {
			return 2
		}
		if d <= 9 {
			return 4
		}
		return 8
	case "COMP-1":
		return 4
	case "COMP-2":
		return 8
	case "INDEX", "POINTER":
		return 8
	}
	switch s.Kind {
	case KindNumeric:
		d := s.Digits
		if d < 1 {
			d = 1
		}
		if s.SignSep {
			d++
		}
		return d
	case KindNumericEdited:
		if s.Pic != nil {
			return s.Pic.DisplayLen
		}
		return s.Digits
	case KindAlnum:
		if s.Pic != nil && s.Pic.DisplayLen > 0 {
			return s.Pic.DisplayLen
		}
		return 1
	}
	return 1
}

func findByName(syms []*Symbol, name string) *Symbol {
	for _, s := range syms {
		if s.Name == name {
			return s
		}
	}
	return nil
}

func (pr *Program) registerAll() {
	for _, s := range pr.Symbols {
		pr.register(s)
	}
}

func (pr *Program) register(s *Symbol) {
	if s.Name != "" && s.Name != "FILLER" {
		pr.ByName[s.Name] = append(pr.ByName[s.Name], s)
	}
	for _, cn := range s.CondNames {
		pr.CondByName[cn.Name] = cn
		cs := &Symbol{Name: cn.Name, Kind: s.Kind, Parent: s, Leaf: true, Section: s.Section}
		pr.ByName[cn.Name] = append(pr.ByName[cn.Name], cs)
	}
	for _, c := range s.Children {
		pr.register(c)
	}
}

func (pr *Program) collectParagraphs(pd *ast.ProcedureDivision) {
	for _, st := range pd.Body {
		if p, ok := st.(*ast.ParagraphDecl); ok {
			name := p.Name
			if p.Section {
				pr.Sections[name] = true
			}
			if _, exists := pr.Paragraphs[name]; !exists {
				pr.Paragraphs[name] = len(pr.ParagraphOrder)
				pr.ParagraphOrder = append(pr.ParagraphOrder, name)
			}
		}
	}
}

func (pr *Program) buildFiles(env *ast.EnvironmentDivision) {
	for _, fc := range env.FileControls {
		fi := &FileInfo{Name: fc.SelectName, AssignTo: fc.AssignTo, Org: fc.Org, Access: fc.Access, RecordKey: fc.RecordKey, AltKey: fc.AltKey}
		fi.Sequential = fc.Org == "" || fc.Org == "SEQUENTIAL" || fc.Org == "LINE"
		if fc.FileStatus != "" {
			if syms := pr.LookupLocal(fc.FileStatus); len(syms) > 0 {
				fi.StatusSym = syms[0]
			}
		}
		pr.Files[fc.SelectName] = fi
		pr.FileOrder = append(pr.FileOrder, fc.SelectName)
	}
	for _, fd := range allFDs(pr.AST) {
		fi, ok := pr.Files[fd.Name]
		if !ok {
			fi = &FileInfo{Name: fd.Name, AssignTo: fd.Name, Sequential: true}
			pr.Files[fd.Name] = fi
			pr.FileOrder = append(pr.FileOrder, fd.Name)
		}
		if fd.Record != nil {
			if syms := pr.LookupLocal(fd.Record.Name); len(syms) > 0 {
				fi.Record = syms[0]
				pr.RecByName[syms[0].Name] = fi
			}
		}
		if _, ok := pr.Files[fd.Name]; ok {
			pr.RecByName[fd.Name] = fi
		}
	}
}

func allFDs(p *ast.Program) []*ast.FD {
	if p.Data != nil {
		return p.Data.FDs
	}
	return nil
}

func (pr *Program) LookupLocal(name string) []*Symbol {
	return pr.ByName[name]
}

func (pr *Program) Resolve(r *ast.Ref) *Symbol {
	if r == nil || len(r.Parts) == 0 {
		return nil
	}
	name := r.Parts[0]
	cands := pr.ByName[name]
	if len(cands) == 0 {
		return nil
	}
	if len(cands) == 1 {
		return cands[0]
	}
	for _, c := range cands {
		if matchesQualifiers(c, r.Parts[1:]) {
			return c
		}
	}
	return cands[0]
}

func matchesQualifiers(s *Symbol, quals []string) bool {
	for _, q := range quals {
		found := false
		p := s.Parent
		for p != nil {
			if strings.EqualFold(p.Name, q) {
				found = true
				break
			}
			p = p.Parent
		}
		if !found {
			return false
		}
	}
	return true
}

func (pr *Program) ResolveCondName(r *ast.Ref) *CondName {
	if r == nil || len(r.Parts) == 0 {
		return nil
	}
	return pr.CondByName[r.Parts[0]]
}
