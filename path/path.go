package path

import (
	"errors"
)

var (
	ErrUnexpectedClosingBrace = errors.New("unexpected closing brace")
	ErrEmptyParam             = errors.New("empty param")
	ErrEmptyWildcardParam     = errors.New("empty wildcard param")
	ErrIllegalCharacter       = errors.New("illegal character")
	ErrUnclosedParam          = errors.New("unclosed param")
)

type Path struct {
	buffer string
}

func (p Path) Buffer() string { return p.buffer }

func New(p string) Path {
	return Path{buffer: p}
}

func (p Path) At(index int) (byte, bool) {
	if index >= len(p.buffer) {
		return 0, false
	}
	return p.buffer[index], true
}

func (p Path) Last() (byte, bool) {
	if len(p.buffer) == 0 {
		return 0, false
	}
	return p.buffer[len(p.buffer)-1], true
}

func (p Path) After(index int) Path {
	return New(p.buffer[index:])
}

func (p Path) Until(index int) Path {
	return New(p.buffer[0:index])
}

func (p Path) IsEmpty() bool {
	return len(p.buffer) == 0
}

func (p Path) IntoView() View {
	return View{
		offset: 0,
		path:   p,
		ok:     true,
	}
}

func (p Path) FindParam() (View, error) {
	for i := 0; i < len(p.buffer); i += 1 {
		ch := p.buffer[i]

		if ch == '}' {
			return View{ok: false}, ErrUnexpectedClosingBrace
		}
		if ch != '{' {
			continue
		}

		start := i
		i += 1

		if i >= len(p.buffer) {
			return View{ok: false}, ErrUnclosedParam
		}
		first_ch := p.buffer[i]
		if first_ch == '}' {
			return View{ok: false}, ErrEmptyParam
		}
		if first_ch == '/' {
			return View{ok: false}, ErrIllegalCharacter
		}

		is_wildcard := first_ch == '*'

		for ; i < len(p.buffer); i += 1 {
			r_ch := p.buffer[i]
			switch r_ch {
			case '}':
				if is_wildcard && i == start+2 {
					return View{ok: false}, ErrEmptyWildcardParam
				}
				return View{
					offset: start,
					path:   Path{buffer: p.buffer[start : i+1]},
					ok:     true,
				}, nil
			case '/':
				return View{ok: false}, ErrIllegalCharacter
			case '*':
				if i != start+1 {
					return View{ok: false}, ErrIllegalCharacter
				}
			default:
			}
		}

		return View{ok: false}, ErrUnclosedParam
	}

	return View{ok: false}, nil
}

type View struct {
	offset int
	path   Path
	ok     bool
}

func (v View) Ok() bool       { return v.ok }
func (v View) Offset() int    { return v.offset }
func (v View) Path() Path     { return v.path }
func (v View) Buffer() string { return v.path.Buffer() }

func (v View) At(index int) (byte, bool) {
	return v.path.At(index)
}

func (v View) Last() (byte, bool) {
	return v.path.Last()
}

func (v View) After(index int) View {
	return View{
		offset: index,
		path:   v.path.After(index),
		ok:     true,
	}
}

func (v View) Until(index int) View {
	return View{
		offset: 0,
		path:   v.path.Until(index),
		ok:     true,
	}
}

func (v View) IsEmpty() bool {
	return v.path.IsEmpty()
}

func (v View) FindParam() (View, error) {
	return v.path.FindParam()
}
