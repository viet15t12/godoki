package sudoku

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const (
	base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	shareVersion   = '1'
	shareSeedLen   = 11
	shareCodeLen   = 2 + shareSeedLen // 13 ký tự: [version][difficulty][11-char base62 seed]
)

var base62Index = func() [256]int8 {
	var idx [256]int8
	for i := range idx {
		idx[i] = -1
	}
	for i := 0; i < len(base62Alphabet); i++ {
		idx[base62Alphabet[i]] = int8(i)
	}
	return idx
}()

func difficultyToCodeChar(d Difficulty) (byte, error) {
	switch d {
	case Easy:
		return 'E', nil
	case Medium:
		return 'M', nil
	case Hard:
		return 'H', nil
	case Expert:
		return 'X', nil
	case Master:
		return 'S', nil
	case Extreme:
		return 'T', nil
	default:
		return 0, fmt.Errorf("độ khó không hợp lệ: %d", d)
	}
}

func codeCharToDifficulty(ch byte) (Difficulty, error) {
	switch ch {
	case 'E', 'e':
		return Easy, nil
	case 'M', 'm':
		return Medium, nil
	case 'H', 'h':
		return Hard, nil
	case 'X', 'x':
		return Expert, nil
	case 'S', 's':
		return Master, nil
	case 'T', 't':
		return Extreme, nil
	default:
		return Easy, fmt.Errorf("ký tự độ khó không hợp lệ: %q", ch)
	}
}

// EncodeShareCode mã hoá (độ khó, seed) thành mã ngắn 13 ký tự Base62 (0-9, a-z, A-Z).
func EncodeShareCode(d Difficulty, seed uint64) (string, error) {
	diffCh, err := difficultyToCodeChar(d)
	if err != nil {
		return "", err
	}
	var buf [shareCodeLen]byte
	buf[0] = shareVersion
	buf[1] = diffCh

	n := seed
	for i := shareCodeLen - 1; i >= 2; i-- {
		buf[i] = base62Alphabet[n%62]
		n /= 62
	}
	return string(buf[:]), nil
}

// DecodeShareCode giải mã chuỗi Base62 13 ký tự thành (độ khó, seed).
func DecodeShareCode(code string) (Difficulty, uint64, error) {
	code = strings.TrimSpace(code)
	if len(code) != shareCodeLen {
		return Easy, 0, fmt.Errorf("mã chia sẻ phải gồm đúng %d ký tự", shareCodeLen)
	}
	if code[0] != shareVersion {
		return Easy, 0, fmt.Errorf("phiên bản mã không được hỗ trợ: %q", code[0])
	}
	d, err := codeCharToDifficulty(code[1])
	if err != nil {
		return Easy, 0, err
	}

	var seed uint64
	for i := 2; i < shareCodeLen; i++ {
		digit := base62Index[code[i]]
		if digit < 0 {
			return Easy, 0, errors.New("mã chứa ký tự không hợp lệ (chỉ chấp nhận 0-9, a-z, A-Z)")
		}
		dv := uint64(digit)
		if seed > (math.MaxUint64-dv)/62 {
			return Easy, 0, errors.New("mã chia sẻ vượt quá giới hạn hợp lệ")
		}
		seed = seed*62 + dv
	}
	return d, seed, nil
}

