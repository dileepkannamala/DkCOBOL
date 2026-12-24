package sema

import (
	"strconv"
	"strings"
)

type PicKind int

const (
	PicNumeric PicKind = iota
	PicNumericEdited
	PicAlnum
	PicAlphabetic
)

type Picture struct {
	Raw           string
	Kind          PicKind
	Digits        int
	Scale         int
	Signed        bool
	SignSep       bool
	DisplayLen    int
	IntegerDigits int
	HasDecimal    bool
}

func ExpandPicture(pic string) []string {
	pic = strings.ToUpper(pic)
	var out []string
	i := 0
	for i < len(pic) {
		c := pic[i]
		if c == '(' {
			j := i + 1
			num := ""
			for j < len(pic) && pic[j] != ')' {
				num += string(pic[j])
				j++
			}
			if j < len(pic) {
				j++
			}
			if len(out) > 0 {
				n, err := strconv.Atoi(strings.TrimSpace(num))
				if err == nil && n > 0 {
					last := out[len(out)-1]
					for k := 1; k < n; k++ {
						out = append(out, last)
					}
				}
			}
			i = j
			continue
		}
		if i+1 < len(pic) {
			two := pic[i : i+2]
			if two == "CR" || two == "DB" {
				out = append(out, two)
				i += 2
				continue
			}
		}
		out = append(out, string(c))
		i++
	}
	return out
}

func ParsePicture(pic string) *Picture {
	syms := ExpandPicture(pic)
	p := &Picture{Raw: pic}
	var xN, aN, d9, dZ, dStar, pN int
	hasS := false
	hasEdit := false
	hasDecimal := false
	for _, s := range syms {
		switch s {
		case "9":
			d9++
		case "Z":
			dZ++
			hasEdit = true
		case "*":
			dStar++
			hasEdit = true
		case "X":
			xN++
		case "A":
			aN++
		case "S":
			hasS = true
		case "V":
			hasDecimal = true
		case "P":
			pN++
		case ".", ",", "$", "+", "-", "B", "0", "/", "CR", "DB":
			hasEdit = true
		}
	}
	p.Digits = d9 + dZ + dStar
	p.Signed = hasS

	switch {
	case xN > 0:
		p.Kind = PicAlnum
	case aN > 0 && p.Digits == 0 && !hasEdit:
		p.Kind = PicAlphabetic
	case hasEdit:
		p.Kind = PicNumericEdited
	default:
		p.Kind = PicNumeric
	}

	dp := -1
	for i, s := range syms {
		if s == "V" || s == "." {
			dp = i
			hasDecimal = true
			break
		}
	}
	scale := 0
	if dp >= 0 {
		for i := dp + 1; i < len(syms); i++ {
			if isDigitPos(syms[i]) {
				scale++
			}
		}
	}
	leadP := 0
	for i := 0; i < len(syms); i++ {
		if syms[i] == "P" {
			leadP++
		} else if isDigitPos(syms[i]) {
			break
		} else {
			leadP = 0
		}
	}
	trailP := 0
	for i := len(syms) - 1; i >= 0; i-- {
		if syms[i] == "P" {
			trailP++
		} else if isDigitPos(syms[i]) {
			break
		} else {
			trailP = 0
		}
	}
	scale += leadP
	scale -= trailP
	p.Scale = scale
	p.HasDecimal = hasDecimal

	p.DisplayLen = 0
	for _, s := range syms {
		if isDisplayChar(s) {
			p.DisplayLen++
		}
	}
	if p.Kind == PicNumeric {
		p.DisplayLen = p.Digits
	}
	p.IntegerDigits = p.Digits - scale
	return p
}

func isDigitPos(s string) bool {
	return s == "9" || s == "Z" || s == "*"
}

func isDisplayChar(s string) bool {
	switch s {
	case "X", "A", "9", "Z", "*", "$", ",", ".", "+", "-", "B", "0", "/", "CR", "DB":
		return true
	}
	return false
}
