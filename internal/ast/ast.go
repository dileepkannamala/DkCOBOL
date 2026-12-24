package ast

type Program struct {
	Path   string
	Name   string
	ID     *IdentificationDivision
	Env    *EnvironmentDivision
	Data   *DataDivision
	Proc   *ProcedureDivision
	Nested []*Program
}

type IdentificationDivision struct {
	ProgramID    string
	Author       string
	Installation string
	DateWritten  string
	DateCompiled string
	Remarks      string
}

type EnvironmentDivision struct {
	SourceComputer string
	ObjectComputer string
	SpecialNames   []SpecialName
	FileControls   []*FileControl
}

type SpecialName struct {
	Name  string
	Value string
}

type FileControl struct {
	SelectName string
	FileName   string
	AssignTo   string
	Org        string
	Access     string
	RecordKey  string
	AltKey     string
	FileStatus string
	IsLine     bool
}

type DataDivision struct {
	FileSection    []*DataItem
	FDs            []*FD
	WorkingStorage []*DataItem
	LocalStorage   []*DataItem
	Linkage        []*DataItem
}

type FD struct {
	Name   string
	Items  []*DataItem
	Record *DataItem
}

type Value struct {
	IsNum bool
	Num   string
	Str   string
	Fig   string
}

type OccursKey struct {
	Name      string
	Ascending bool
}

type Occurs struct {
	Count       int
	Dynamic     bool
	DependingOn string
	IndexedBy   []string
	Keys        []*OccursKey
	HasKey      bool
}

type ConditionName struct {
	Name   string
	Values []*Value
	Thru   *Value
}

type DataItem struct {
	Level         int
	Name          string
	Filler        bool
	Picture       string
	HasPicture    bool
	Usage         string
	Sign          string
	SignSep       bool
	Justified     bool
	BlankWhenZero bool
	External      bool
	Global        bool
	IsConstant    bool
	Value         *Value
	Values        []*Value
	Occurs        *Occurs
	Redefines     string
	Renames       []string
	Children      []*DataItem
	Parent        *DataItem
	Cond88        []*ConditionName
	Line          int
}

type ProcedureDivision struct {
	Using     []string
	Returning string
	Body      []Statement
}

type Varying struct {
	Ref  *Ref
	From Expr
	By   Expr
}

type UnstringDst struct {
	Ref   *Ref
	Delim *Ref
	Count *Ref
}

type StringSrc struct {
	Value  Expr
	All    bool
	IsFig  bool
	Fig    string
	Delim  Expr
	BySize bool
}

type When struct {
	Subjects []Expr
	Cond     Condition
	IsOther  bool
	Body     []Statement
}

type InitRepl struct {
	Category string
	Value    *Value
}

type SortKey struct {
	Name      string
	Ascending bool
}

type Statement interface{ stmtNode() }

type ParagraphDecl struct {
	Name    string
	Section bool
	Line    int
}

type MoveStmt struct {
	Dsts          []*Ref
	Src           Expr
	Corresponding bool
	Line          int
}

type DisplayStmt struct {
	Items []Expr
	Upon  string
	NoAdv bool
	Line  int
}

type AcceptStmt struct {
	Dst  *Ref
	From string
	Line int
}

type ComputeStmt struct {
	Dsts      []*Ref
	Expr      Expr
	Rounded   bool
	SizeErr   []Statement
	NoSizeErr []Statement
	Line      int
}

type ArithStmt struct {
	Op        string
	Operands  []Expr
	Dsts      []*Ref
	Giving    []*Ref
	DivMode   string
	Rounded   bool
	Remainder *Ref
	SizeErr   []Statement
	NoSizeErr []Statement
	Line      int
}

type IfStmt struct {
	Cond Condition
	Then []Statement
	Else []Statement
	Line int
}

type EvaluateStmt struct {
	Subjects []Expr
	Whens    []*When
	Line     int
}

type PerformStmt struct {
	Target    string
	Through   string
	Times     Expr
	Varying   []*Varying
	Until     []Condition
	TestAfter bool
	Body      []Statement
	Line      int
}

type GoToStmt struct {
	Targets   []string
	Depending *Ref
	Line      int
}

type StopStmt struct {
	Kind string
	Line int
}

type CallStmt struct {
	Name           Expr
	Using          []Expr
	ByValue        []bool
	Returning      *Ref
	OnException    []Statement
	NotOnException []Statement
	Line           int
}

type StringStmt struct {
	Dst        *Ref
	Srcs       []*StringSrc
	Pointer    *Ref
	Overflow   []Statement
	NoOverflow []Statement
	Line       int
}

type UnstringStmt struct {
	Src        *Ref
	Delims     []Expr
	All        bool
	Dsts       []*UnstringDst
	Pointer    *Ref
	Tallying   *Ref
	Overflow   []Statement
	NoOverflow []Statement
	Line       int
}

type InspectStmt struct {
	Src       *Ref
	Tallying  []*InspectTally
	Replacing []*InspectRepl
	Line      int
}

type InspectTally struct {
	Kind   string
	Value  *Value
	Target *Ref
}

type InspectRepl struct {
	From *Value
	To   *Value
	Kind string
}

type InitializeStmt struct {
	Refs     []*Ref
	Defaults string
	Repls    []InitRepl
	Line     int
}

type SetStmt struct {
	Kind    string
	Targets []*Ref
	Value   Expr
	Entry   string
	Line    int
}

type ExitStmt struct {
	Kind string
	Line int
}

type ContinueStmt struct{ Line int }

type NextSentenceStmt struct{ Line int }

type GoBackStmt struct{ Line int }

type OpenStmt struct {
	Modes []OpenMode
	Line  int
}

type OpenMode struct {
	Mode  string
	Files []string
}

type CloseStmt struct {
	Files []string
	Line  int
}

type ReadStmt struct {
	File          string
	Next          bool
	Into          *Ref
	Key           *Ref
	AtEnd         []Statement
	NotAtEnd      []Statement
	InvalidKey    []Statement
	NotInvalidKey []Statement
	Line          int
}

type WriteStmt struct {
	File       string
	From       Expr
	Advancing  string
	AfterPos   *Ref
	BeforePos  *Ref
	AtEnd      []Statement
	NotAtEnd   []Statement
	InvalidKey []Statement
	Line       int
}

type RewriteStmt struct {
	File       string
	From       Expr
	InvalidKey []Statement
	Line       int
}

type DeleteStmt struct {
	File       string
	InvalidKey []Statement
	Line       int
}

type StartStmt struct {
	File       string
	Key        *Ref
	Op         string
	InvalidKey []Statement
	Line       int
}

type DBStmt struct {
	Kind   string
	SQL    Expr
	Hand   *Ref
	Into   []*Ref
	Using  []*Ref
	Status *Ref
	Line   int
}

type Expr interface{ exprNode() }

type Ident struct {
	Ref  *Ref
	Line int
}

type IntLit struct {
	Text string
	Line int
}

type StrLit struct {
	Text string
	Line int
}

type FigLit struct {
	Name   string
	Repeat Expr
	Line   int
}

type BinExpr struct {
	Op   string
	L    Expr
	R    Expr
	Line int
}

type UnaryExpr struct {
	Op   string
	X    Expr
	Line int
}

type FuncCall struct {
	Name string
	Args []Expr
	Line int
}

type Ref struct {
	Parts      []string
	Subscripts []Expr
	Start      Expr
	Length     Expr
	All        bool
	Line       int
}

func (r *Ref) Name() string {
	if len(r.Parts) == 0 {
		return ""
	}
	return r.Parts[0]
}

func (r *Ref) LastName() string {
	if len(r.Parts) == 0 {
		return ""
	}
	return r.Parts[len(r.Parts)-1]
}

type Condition interface{ condNode() }

type RelCond struct {
	L    Expr
	Op   string
	R    Expr
	Line int
}

type ClassCond struct {
	X     Expr
	Class string
	Line  int
}

type SignCond struct {
	X    Expr
	Sign string
	Line int
}

type CondNameCond struct {
	Ref     *Ref
	Negated bool
	Line    int
}

type NegCond struct {
	X    Condition
	Line int
}

type BinCond struct {
	Op   string
	L    Condition
	R    Condition
	Line int
}

type ParenCond struct {
	X    Condition
	Line int
}

func (*ParagraphDecl) stmtNode()    {}
func (*MoveStmt) stmtNode()         {}
func (*DisplayStmt) stmtNode()      {}
func (*AcceptStmt) stmtNode()       {}
func (*ComputeStmt) stmtNode()      {}
func (*ArithStmt) stmtNode()        {}
func (*IfStmt) stmtNode()           {}
func (*EvaluateStmt) stmtNode()     {}
func (*PerformStmt) stmtNode()      {}
func (*GoToStmt) stmtNode()         {}
func (*StopStmt) stmtNode()         {}
func (*CallStmt) stmtNode()         {}
func (*StringStmt) stmtNode()       {}
func (*UnstringStmt) stmtNode()     {}
func (*InspectStmt) stmtNode()      {}
func (*InitializeStmt) stmtNode()   {}
func (*SetStmt) stmtNode()          {}
func (*ExitStmt) stmtNode()         {}
func (*ContinueStmt) stmtNode()     {}
func (*NextSentenceStmt) stmtNode() {}
func (*GoBackStmt) stmtNode()       {}
func (*OpenStmt) stmtNode()         {}
func (*CloseStmt) stmtNode()        {}
func (*ReadStmt) stmtNode()         {}
func (*WriteStmt) stmtNode()        {}
func (*RewriteStmt) stmtNode()      {}
func (*DeleteStmt) stmtNode()       {}
func (*StartStmt) stmtNode()        {}
func (*DBStmt) stmtNode()           {}

func (*Ident) exprNode()     {}
func (*IntLit) exprNode()    {}
func (*StrLit) exprNode()    {}
func (*FigLit) exprNode()    {}
func (*BinExpr) exprNode()   {}
func (*UnaryExpr) exprNode() {}
func (*FuncCall) exprNode()  {}

func (*RelCond) condNode()      {}
func (*ClassCond) condNode()    {}
func (*SignCond) condNode()     {}
func (*CondNameCond) condNode() {}
func (*NegCond) condNode()      {}
func (*BinCond) condNode()      {}
func (*ParenCond) condNode()    {}
