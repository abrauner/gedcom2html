package gedcom

import (
	"bytes"
	"encoding/binary"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

var charRe = regexp.MustCompile(`(?im)^\s*1\s+CHAR(?:ACTER)?\s+(\S+)`)

// Decode converts raw GEDCOM bytes to a UTF-8 string and reports the
// encoding that was detected. It understands UTF-8 and UTF-16 (with or
// without BOM), ANSEL and falls back to Windows-1252 for everything else.
func Decode(data []byte) (text string, encoding string) {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return toValidUTF8(data[3:]), "UTF-8"
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return decodeUTF16(data[2:], binary.LittleEndian), "UTF-16LE"
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return decodeUTF16(data[2:], binary.BigEndian), "UTF-16BE"
	}
	// UTF-16 without BOM: a GEDCOM file starts with "0 HEAD".
	if len(data) >= 4 {
		if data[0] == '0' && data[1] == 0 && data[3] == 0 {
			return decodeUTF16(data, binary.LittleEndian), "UTF-16LE"
		}
		if data[0] == 0 && data[1] == '0' && data[2] == 0 {
			return decodeUTF16(data, binary.BigEndian), "UTF-16BE"
		}
	}
	if utf8.Valid(data) {
		return string(data), "UTF-8"
	}
	declared := ""
	head := data
	if len(head) > 4096 {
		head = head[:4096]
	}
	if m := charRe.FindSubmatch(head); m != nil {
		declared = strings.ToUpper(string(m[1]))
	}
	if declared == "ANSEL" {
		return decodeANSEL(data), "ANSEL"
	}
	return decodeCP1252(data), "CP1252"
}

func toValidUTF8(data []byte) string {
	return strings.ToValidUTF8(string(data), "�")
}

func decodeUTF16(data []byte, order binary.ByteOrder) string {
	u := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		u = append(u, order.Uint16(data[i:]))
	}
	return string(utf16.Decode(u))
}

var cp1252High = [32]rune{
	0x20AC, 0x81, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x8D, 0x017D, 0x8F,
	0x90, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x9D, 0x017E, 0x0178,
}

func decodeCP1252(data []byte) string {
	var sb strings.Builder
	sb.Grow(len(data) + len(data)/8)
	for _, b := range data {
		switch {
		case b < 0x80:
			sb.WriteByte(b)
		case b < 0xA0:
			sb.WriteRune(cp1252High[b-0x80])
		default:
			sb.WriteRune(rune(b))
		}
	}
	return sb.String()
}

var anselSpecial = map[byte]rune{
	0xA1: 'Ł', 0xA2: 'Ø', 0xA3: 'Đ', 0xA4: 'Þ', 0xA5: 'Æ', 0xA6: 'Œ',
	0xA7: 'ʹ', 0xA8: '·', 0xA9: '♭', 0xAA: '®', 0xAB: '±', 0xAC: 'Ơ',
	0xAD: 'Ư', 0xAE: 'ʼ', 0xB0: 'ʻ', 0xB1: 'ł', 0xB2: 'ø', 0xB3: 'đ',
	0xB4: 'þ', 0xB5: 'æ', 0xB6: 'œ', 0xB7: 'ʺ', 0xB8: 'ı', 0xB9: '£',
	0xBA: 'ð', 0xBC: 'ơ', 0xBD: 'ư', 0xC0: '°', 0xC1: 'ℓ', 0xC2: '℗',
	0xC3: '©', 0xC4: '♯', 0xC5: '¿', 0xC6: '¡', 0xC7: 'ß', 0xCF: 'ß',
}

var anselCombining = map[byte]rune{
	0xE0: 0x0309, 0xE1: 0x0300, 0xE2: 0x0301, 0xE3: 0x0302, 0xE4: 0x0303,
	0xE5: 0x0304, 0xE6: 0x0306, 0xE7: 0x0307, 0xE8: 0x0308, 0xE9: 0x030C,
	0xEA: 0x030A, 0xEB: 0xFE20, 0xEC: 0xFE21, 0xED: 0x0315, 0xEE: 0x030B,
	0xEF: 0x0310, 0xF0: 0x0327, 0xF1: 0x0328, 0xF2: 0x0323, 0xF3: 0x0324,
	0xF4: 0x0325, 0xF5: 0x0333, 0xF6: 0x0332, 0xF7: 0x0326, 0xF8: 0x031C,
	0xF9: 0x032E, 0xFA: 0xFE22, 0xFB: 0xFE23, 0xFE: 0x0313,
}

// precomposed maps a combining mark to pairs of (base, composed) runes so
// that the most common accented letters come out as single code points.
var precomposed = map[rune]string{
	0x0300: "AÀEÈIÌOÒUÙaàeèiìoòuù",
	0x0301: "AÁEÉIÍOÓUÚYÝaáeéiíoóuúyýCĆcćNŃnńSŚsśZŹzźLĹlĺRŔrŕ",
	0x0302: "AÂEÊIÎOÔUÛaâeêiîoôuûCĈcĉGĜgĝHĤhĥJĴjĵSŜsŝWŴwŵYŶyŷ",
	0x0303: "AÃNÑOÕaãnñoõIĨiĩUŨuũ",
	0x0304: "AĀEĒIĪOŌUŪaāeēiīoōuū",
	0x0306: "AĂaăGĞgğUŬuŭEĔeĕIĬiĭOŎoŏ",
	0x0307: "ZŻzżEĖeėCĊcċGĠgġIİ",
	0x0308: "AÄEËIÏOÖUÜaäeëiïoöuüyÿYŸ",
	0x030A: "AÅaåUŮuů",
	0x030B: "OŐoőUŰuű",
	0x030C: "CČcčDĎdďEĚeěNŇnňRŘrřSŠsšTŤtťZŽzž",
	0x0327: "CÇcçSŞsşTŢtţGĢKĶkķLĻlļNŅnņRŖrŗ",
	0x0328: "AĄaąEĘeęIĮiįUŲuų",
}

var composeTable = func() map[[2]rune]rune {
	m := make(map[[2]rune]rune)
	for mark, pairs := range precomposed {
		rs := []rune(pairs)
		for i := 0; i+1 < len(rs); i += 2 {
			m[[2]rune{rs[i], mark}] = rs[i+1]
		}
	}
	return m
}()

func decodeANSEL(data []byte) string {
	var sb strings.Builder
	sb.Grow(len(data) + len(data)/8)
	var pending []rune // combining marks precede their base character in ANSEL
	for _, b := range data {
		if b >= 0xE0 {
			if c, ok := anselCombining[b]; ok {
				pending = append(pending, c)
				continue
			}
		}
		var r rune
		switch {
		case b < 0x80:
			r = rune(b)
		default:
			var ok bool
			if r, ok = anselSpecial[b]; !ok {
				r = 0xFFFD
			}
		}
		if len(pending) > 0 {
			if c, ok := composeTable[[2]rune{r, pending[len(pending)-1]}]; ok && len(pending) == 1 {
				sb.WriteRune(c)
			} else {
				sb.WriteRune(r)
				for i := len(pending) - 1; i >= 0; i-- {
					sb.WriteRune(pending[i])
				}
			}
			pending = pending[:0]
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}
