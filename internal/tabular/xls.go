package tabular

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"time"
	"unicode/utf16"

	"github.com/richardlehane/mscfb"
)

// XLS reads the first sheet and the day that date serials count from.
func XLS(path string) (rows []Row, epoch time.Time, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, epoch, err
	}
	defer f.Close()
	document, err := mscfb.New(f)
	if err != nil {
		return nil, epoch, err
	}
	var stream []byte
	for entry, err := document.Next(); err == nil; entry, err = document.Next() {
		if entry.Name == "Workbook" || entry.Name == "Book" {
			if stream, err = io.ReadAll(entry); err != nil {
				return nil, epoch, err
			}
			break
		}
	}
	if stream == nil {
		return nil, epoch, errors.New("no workbook stream in " + path)
	}
	defer func() {
		if recover() != nil {
			err = errors.New("malformed workbook " + path)
		}
	}()
	rows, mac, err := biff(stream)
	epoch = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	if mac {
		epoch = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return rows, epoch, err
}

var le = binary.LittleEndian

type record struct {
	id   uint16
	data []byte
	next int
}

func read(stream []byte, at int) record {
	n := int(le.Uint16(stream[at+2:]))
	return record{le.Uint16(stream[at:]), stream[at+4 : at+4+n], at + 4 + n}
}

type chunks struct {
	parts [][]byte
	at    int
}

func (c *chunks) advance() {
	for c.at == len(c.parts[0]) && len(c.parts) > 1 {
		c.parts, c.at = c.parts[1:], 0
	}
}

func (c *chunks) bytes(n int) []byte {
	out := make([]byte, 0, n)
	for len(out) < n {
		c.advance()
		take := min(n-len(out), len(c.parts[0])-c.at)
		if take == 0 {
			panic("short record")
		}
		out = append(out, c.parts[0][c.at:c.at+take]...)
		c.at += take
	}
	return out
}

func (c *chunks) string() string {
	length := int(le.Uint16(c.bytes(2)))
	flags := c.bytes(1)[0]
	runs, extra := 0, 0
	if flags&8 != 0 {
		runs = int(le.Uint16(c.bytes(2)))
	}
	if flags&4 != 0 {
		extra = int(le.Uint32(c.bytes(4)))
	}
	wide := flags&1 != 0
	units := make([]uint16, 0, length)
	for len(units) < length {
		if c.at == len(c.parts[0]) {
			c.advance()
			// A continued string restarts with its own width flag.
			wide = c.bytes(1)[0]&1 != 0
		}
		if wide {
			units = append(units, le.Uint16(c.bytes(2)))
		} else {
			units = append(units, uint16(c.bytes(1)[0]))
		}
	}
	c.bytes(4*runs + extra)
	return string(utf16.Decode(units))
}

// narrow decodes BIFF5 text, which is single-byte Windows-1252 in these sources.
func narrow(data []byte) string {
	high := []rune("€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–\u2014˜™š›œ\u009džŸ")
	runes := make([]rune, len(data))
	for i, b := range data {
		if b >= 0x80 && b < 0xa0 {
			runes[i] = high[b-0x80]
		} else {
			runes[i] = rune(b)
		}
	}
	return string(runes)
}

func cellString(data []byte, old bool) string {
	length := int(le.Uint16(data))
	if old {
		return narrow(data[2 : 2+length])
	}
	return (&chunks{parts: [][]byte{data}}).string()
}

func rk(value uint32) float64 {
	var x float64
	if value&2 != 0 {
		x = float64(int32(value) >> 2)
	} else {
		x = math.Float64frombits(uint64(value&^3) << 32)
	}
	if value&1 != 0 {
		x /= 100
	}
	return x
}

func biff(stream []byte) ([]Row, bool, error) {
	first := read(stream, 0)
	if first.id != 0x809 {
		return nil, false, errors.New("unsupported BIFF version")
	}
	old := le.Uint16(first.data) == 0x500
	var shared []string
	var mac bool
	sheet := -1
	for at := first.next; at < len(stream); {
		r := read(stream, at)
		at = r.next
		switch r.id {
		case 0x2f:
			return nil, false, errors.New("encrypted workbook")
		case 0x22:
			mac = le.Uint16(r.data) != 0
		case 0x85:
			if sheet < 0 && r.data[5] == 0 {
				sheet = int(le.Uint32(r.data))
			}
		case 0xfc:
			c := &chunks{parts: [][]byte{r.data}}
			for at < len(stream) && read(stream, at).id == 0x3c {
				next := read(stream, at)
				c.parts, at = append(c.parts, next.data), next.next
			}
			c.bytes(8)
			for range le.Uint32(r.data[4:]) {
				shared = append(shared, c.string())
			}
		}
		if r.id == 0x0a {
			break
		}
	}
	if sheet < 0 {
		return nil, false, errors.New("no worksheet")
	}
	cells := map[int]map[int]any{}
	height, width := 0, 0
	set := func(row, col int, value any) {
		if cells[row] == nil {
			cells[row] = map[int]any{}
		}
		cells[row][col] = value
		height, width = max(height, row+1), max(width, col+1)
	}
	pending := [2]int{-1, -1}
	depth := 0
	for at := sheet; at < len(stream); {
		r := read(stream, at)
		at = r.next
		d := r.data
		var row, col int
		if len(d) >= 4 {
			row, col = int(le.Uint16(d)), int(le.Uint16(d[2:]))
		}
		switch r.id {
		case 0x809:
			depth++
		case 0x0a:
			depth--
		}
		if r.id == 0x0a && depth == 0 {
			break
		}
		if depth != 1 {
			continue
		}
		switch r.id {
		case 0x203:
			set(row, col, math.Float64frombits(le.Uint64(d[6:])))
		case 0x27e:
			set(row, col, rk(le.Uint32(d[6:])))
		case 0xbd:
			for i := range (len(d) - 6) / 6 {
				set(row, col+i, rk(le.Uint32(d[4+6*i+2:])))
			}
		case 0xfd:
			set(row, col, shared[le.Uint32(d[6:])])
		case 0x204, 0xd6:
			set(row, col, cellString(d[6:], old))
		case 0x205:
			set(row, col, float64(d[6]))
		case 0x06:
			switch {
			case d[12] != 0xff || d[13] != 0xff:
				set(row, col, math.Float64frombits(le.Uint64(d[6:])))
			case d[6] == 0:
				pending = [2]int{row, col}
			case d[6] == 1 || d[6] == 2:
				set(row, col, float64(d[8]))
			}
		case 0x207:
			if pending[0] >= 0 {
				set(pending[0], pending[1], cellString(d, old))
				pending = [2]int{-1, -1}
			}
		}
	}
	rows := make([]Row, height)
	for i := range rows {
		rows[i] = make(Row, width)
		for j, v := range cells[i] {
			rows[i][j] = v
		}
	}
	return rows, mac, nil
}
