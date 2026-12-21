package pdfx

import (
	"errors"
	"strconv"
	"strings"
)

// parser is a tokenizer for PDF objects and content streams.
type parser struct {
	data     []byte
	pos      int
	operands []Object
}

func newParser(data []byte, pos int) *parser {
	if pos < 0 {
		pos = 0
	}
	if pos > len(data) {
		pos = len(data)
	}
	return &parser{data: data, pos: pos}
}

func isSpace(b byte) bool {
	switch b {
	case 0, 9, 10, 12, 13, 32:
		return true
	}
	return false
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func isDelim(b byte) bool {
	switch b {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func (p *parser) skipSpace() {
	for p.pos < len(p.data) {
		b := p.data[p.pos]
		if isSpace(b) {
			p.pos++
			continue
		}
		if b == '%' {
			for p.pos < len(p.data) && p.data[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		return
	}
}

// next returns the next token as text: an operator ("Tj"), a number or the
// literal "<dict>"/"[array]" markers, which parseObject handles.
func (p *parser) next() (string, error) {
	p.skipSpace()
	if p.pos >= len(p.data) {
		return "", errors.New("eof")
	}
	switch b := p.data[p.pos]; {
	case b == '(':
		// literal string: hand it to parseObject to keep escapes right
		v, err := p.parseObject()
		if err != nil {
			return "", err
		}
		if str, ok := v.(string); ok {
			p.operands = append(p.operands, str)
			return "", nil
		}
		return "", nil
	case b == '<' && p.pos+1 < len(p.data) && p.data[p.pos+1] == '<':
		v, err := p.parseObject()
		if err != nil {
			return "", err
		}
		p.operands = append(p.operands, v)
		return "", nil
	case b == '<':
		v, err := p.parseObject()
		if err != nil {
			return "", err
		}
		if str, ok := v.(string); ok {
			p.operands = append(p.operands, str)
		}
		return "", nil
	case b == '[':
		v, err := p.parseObject()
		if err != nil {
			return "", err
		}
		p.operands = append(p.operands, v)
		return "", nil
	case b == ']':
		p.pos++
		return "]", nil
	case b == '/':
		p.pos++
		start := p.pos
		for p.pos < len(p.data) && !isSpace(p.data[p.pos]) && !isDelim(p.data[p.pos]) {
			p.pos++
		}
		p.operands = append(p.operands, Name(decodeName(string(p.data[start:p.pos]))))
		return "", nil
	case isDelim(b):
		p.pos++
		return string(b), nil
	default:
		start := p.pos
		for p.pos < len(p.data) && !isSpace(p.data[p.pos]) && !isDelim(p.data[p.pos]) {
			p.pos++
		}
		tok := string(p.data[start:p.pos])
		if f, err := strconv.ParseFloat(tok, 64); err == nil {
			p.operands = append(p.operands, f)
			return "", nil
		}
		if strings.HasPrefix(tok, "/") {
			p.operands = append(p.operands, Name(decodeName(tok[1:])))
			return "", nil
		}
		// operator: its operands belong to it, the caller reads them
		return tok, nil
	}
}

// parseObject reads one complete object.
func (p *parser) parseObject() (Object, error) {
	p.skipSpace()
	if p.pos >= len(p.data) {
		return nil, errors.New("eof")
	}
	switch b := p.data[p.pos]; {
	case b == '/':
		p.pos++
		start := p.pos
		for p.pos < len(p.data) && !isSpace(p.data[p.pos]) && !isDelim(p.data[p.pos]) {
			p.pos++
		}
		return Name(decodeName(string(p.data[start:p.pos]))), nil
	case b == '(':
		return p.parseLiteralString()
	case b == '<' && p.pos+1 < len(p.data) && p.data[p.pos+1] == '<':
		p.pos += 2
		d := Dict{}
		for {
			p.skipSpace()
			if p.pos+1 < len(p.data) && p.data[p.pos] == '>' && p.data[p.pos+1] == '>' {
				p.pos += 2
				return d, nil
			}
			key, err := p.parseObject()
			if err != nil {
				return d, nil
			}
			name, ok := key.(Name)
			if !ok {
				if _, skip := key.(string); skip {
					continue
				}
				return d, nil
			}
			val, err := p.parseObject()
			if err != nil {
				return d, nil
			}
			d[string(name)] = val
		}
	case b == '<':
		p.pos++
		var hex strings.Builder
		for p.pos < len(p.data) && p.data[p.pos] != '>' {
			c := p.data[p.pos]
			if !isSpace(c) {
				hex.WriteByte(c)
			}
			p.pos++
		}
		p.pos++ // '>'
		return decodeHex(hex.String()), nil
	case b == '[':
		p.pos++
		var arr Array
		for {
			p.skipSpace()
			if p.pos < len(p.data) && p.data[p.pos] == ']' {
				p.pos++
				return arr, nil
			}
			v, err := p.parseObject()
			if err != nil {
				return arr, nil
			}
			arr = append(arr, v)
		}
	default:
		start := p.pos
		for p.pos < len(p.data) && !isSpace(p.data[p.pos]) && !isDelim(p.data[p.pos]) {
			p.pos++
		}
		tok := string(p.data[start:p.pos])
		if tok == "" {
			p.pos++
			return nil, nil
		}
		switch tok {
		case "true":
			return true, nil
		case "false":
			return false, nil
		case "null":
			return nil, nil
		}
		if f, err := strconv.ParseFloat(tok, 64); err == nil {
			// look ahead for "G R" to spot an indirect reference
			save := p.pos
			p.skipSpace()
			genStart := p.pos
			for p.pos < len(p.data) && isDigit(p.data[p.pos]) {
				p.pos++
			}
			if p.pos > genStart {
				g := string(p.data[genStart:p.pos])
				p.skipSpace()
				if p.pos < len(p.data) && p.data[p.pos] == 'R' &&
					(p.pos+1 >= len(p.data) || isSpace(p.data[p.pos+1]) || isDelim(p.data[p.pos+1])) {
					p.pos++
					gen, _ := strconv.Atoi(g)
					return Ref{Num: int(f), Gen: gen}, nil
				}
			}
			p.pos = save
			return f, nil
		}
		return Name(tok), nil
	}
}

func (p *parser) parseLiteralString() (string, error) {
	p.pos++ // '('
	var sb strings.Builder
	depth := 1
	for p.pos < len(p.data) {
		c := p.data[p.pos]
		switch c {
		case '\\':
			p.pos++
			if p.pos >= len(p.data) {
				break
			}
			switch e := p.data[p.pos]; e {
			case 'n':
				sb.WriteByte('\n')
			case 'r':
				sb.WriteByte('\r')
			case 't':
				sb.WriteByte('\t')
			case 'b':
				sb.WriteByte('\b')
			case 'f':
				sb.WriteByte('\f')
			case '(', ')', '\\':
				sb.WriteByte(e)
			default:
				if e >= '0' && e <= '7' {
					val := 0
					for k := 0; k < 3 && p.pos < len(p.data) && p.data[p.pos] >= '0' && p.data[p.pos] <= '7'; k++ {
						val = val*8 + int(p.data[p.pos]-'0')
						p.pos++
					}
					p.pos--
					sb.WriteByte(byte(val))
				} else {
					sb.WriteByte(e)
				}
			}
			p.pos++
		case '(':
			depth++
			sb.WriteByte(c)
			p.pos++
		case ')':
			depth--
			p.pos++
			if depth == 0 {
				return sb.String(), nil
			}
			sb.WriteByte(c)
		default:
			sb.WriteByte(c)
			p.pos++
		}
	}
	return sb.String(), nil
}

// parseStream reads the stream that follows a dictionary.
func (p *parser) parseStream(dict Dict) (*Stream, error) {
	p.skipSpace()
	if !strings.HasPrefix(string(p.data[p.pos:min(p.pos+6, len(p.data))]), "stream") {
		return nil, nil
	}
	p.pos += len("stream")
	if p.pos < len(p.data) && p.data[p.pos] == '\r' {
		p.pos++
	}
	if p.pos < len(p.data) && p.data[p.pos] == '\n' {
		p.pos++
	}
	start := p.pos
	length := -1
	if v, ok := dict["Length"].(float64); ok {
		length = int(v)
	} else if ref, ok := dict["Length"].(Ref); ok {
		// resolved later by the document; find "endstream" instead
		_ = ref
	}
	end := -1
	if length >= 0 && start+length <= len(p.data) {
		tail := p.data[start+length:]
		if idx := strings.Index(string(tail), "endstream"); idx >= 0 && idx < 8 {
			end = start + length
		}
	}
	if end < 0 {
		if idx := strings.Index(string(p.data[start:]), "endstream"); idx >= 0 {
			end = start + idx
			for end > start && (p.data[end-1] == '\n' || p.data[end-1] == '\r') {
				end--
			}
		}
	}
	if end < 0 {
		return nil, errors.New("stream 没有结束标记")
	}
	raw := p.data[start:end]
	p.pos = end
	if idx := strings.Index(string(p.data[p.pos:min(p.pos+12, len(p.data))]), "endstream"); idx >= 0 {
		p.pos += idx + len("endstream")
	}
	return &Stream{Dict: dict, Raw: raw}, nil
}

func decodeHex(s string) string {
	if len(s)%2 == 1 {
		s += "0"
	}
	out := make([]byte, 0, len(s)/2)
	for i := 0; i+1 < len(s); i += 2 {
		v, err := strconv.ParseUint(s[i:i+2], 16, 8)
		if err != nil {
			continue
		}
		out = append(out, byte(v))
	}
	return string(out)
}

func decodeName(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '#' && i+2 < len(s) {
			v, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err == nil {
				sb.WriteByte(byte(v))
				i += 2
				continue
			}
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
