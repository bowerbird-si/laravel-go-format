package str

import (
	"crypto/rand"
	"encoding/binary"
	"math/big"
	"strings"
	"sync"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/google/uuid"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const digits = "0123456789"
const symbols = `~!#$%^&*()-_.,<>?/\{}[]|:;`

func draw(n int) (int, error) {
	b, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, err
	}
	return int(b.Int64()), nil
}
func randomText(n int, pools ...string) (string, error) {
	n = max(0, n)
	if err := format.DefaultLimits().CheckOutput(n); err != nil {
		return "", err
	}
	all := strings.Join(pools, "")
	b := make([]byte, n)
	selected := append([]string(nil), pools...)
	for i := range b {
		pool := all
		if i < len(selected) {
			j, e := draw(len(selected) - i)
			if e != nil {
				return "", e
			}
			selected[i], selected[i+j] = selected[i+j], selected[i]
			pool = selected[i]
		}
		v, e := draw(len(pool))
		if e != nil {
			return "", e
		}
		b[i] = pool[v]
	}
	if len(pools) > 1 {
		for i := n - 1; i > 0; i-- {
			j, e := draw(i + 1)
			if e != nil {
				return "", e
			}
			b[i], b[j] = b[j], b[i]
		}
	}
	return string(b), nil
}

// Random implements Str::random. For example, Random(8) returns eight cryptographically random alphanumeric bytes.
func Random(length ...int) (string, error) { return randomText(arg(length, 16), letters+digits) }

// PasswordOptions controls Str::password. For example, PasswordOptions{Length: 16, Letters: true, Numbers: true}.
type PasswordOptions struct {
	// Length is the Str::password length, for example 32.
	Length int
	// Letters enables the Str::password ASCII letter pool.
	Letters bool
	// Numbers enables the Str::password digit pool.
	Numbers bool
	// Symbols enables the Str::password symbol pool.
	Symbols bool
	// Spaces enables the Str::password space pool.
	Spaces bool
}

// Password implements Str::password. For example, Password() returns 32 random bytes with letters, digits and symbols.
func Password(options ...PasswordOptions) (string, error) {
	o := arg(options, PasswordOptions{32, true, true, true, false})
	pools := make([]string, 0, 4)
	if o.Letters {
		pools = append(pools, letters)
	}
	if o.Numbers {
		pools = append(pools, digits)
	}
	if o.Symbols {
		pools = append(pools, symbols)
	}
	if o.Spaces {
		pools = append(pools, " ")
	}
	if len(pools) == 0 {
		return "", format.InvalidArgument("At least one character pool must be enabled.")
	}
	return randomText(o.Length, pools...)
}

// UUID implements Str::uuid. For example, UUID() returns a random RFC UUIDv4.
func UUID() (string, error) {
	u, e := uuid.NewRandom()
	if e != nil {
		return "", e
	}
	return u.String(), nil
}
func putTime(u []byte, t int64) {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(t))
	copy(u, b[2:])
}

// OrderedUUID implements Str::orderedUuid. For example, OrderedUUID() returns a UUIDv4 with a time prefix.
func OrderedUUID() (string, error) {
	u, e := uuid.NewRandom()
	if e != nil {
		return "", e
	}
	putTime(u[:6], time.Now().UnixMicro()/10)
	return u.String(), nil
}

type monotonicID struct {
	sync.Mutex
	ready bool
	at    int64
	bytes [10]byte
}

func (s *monotonicID) next(at int64, v7 bool) ([10]byte, error) {
	s.Lock()
	defer s.Unlock()
	if !s.ready || s.at != at {
		if _, e := rand.Read(s.bytes[:]); e != nil {
			return [10]byte{}, e
		}
		s.ready = true
		s.at = at
		if v7 {
			s.bytes[0] &= 0x07
			s.bytes[2] &= 0x3f
		}
		return s.bytes, nil
	}
	for i := len(s.bytes) - 1; i >= 0; i-- {
		mask := byte(0xff)
		if v7 && i == 2 {
			mask = 0x3f
		}
		if v7 && i == 0 {
			mask = 0x0f
		}
		s.bytes[i] = (s.bytes[i] + 1) & mask
		if s.bytes[i] != 0 {
			return s.bytes, nil
		}
	}
	s.ready = false
	return [10]byte{}, format.NewError(format.KindLimitExceeded, "monotonic identifier counter exhausted")
}

var uuidV7Sequence, ulidSequence monotonicID

// UUID7 implements Str::uuid7. For example, UUID7(time.Unix(0, 0)) returns a version 7 UUID prefixed with zero milliseconds.
func UUID7(at ...time.Time) (string, error) {
	stamp := arg(at, time.Now()).UnixMilli()
	if stamp < 0 || stamp >= 1<<48 {
		return "", format.InvalidArgument("timestamp outside UUIDv7 range")
	}
	b, e := uuidV7Sequence.next(stamp, true)
	if e != nil {
		return "", e
	}
	var u uuid.UUID
	putTime(u[:6], stamp)
	copy(u[6:], b[:])
	u[6] = 0x70 | u[6]&0xf
	u[8] = 0x80 | u[8]&0x3f
	return u.String(), nil
}

// ULID implements Str::ulid. For example, ULID(time.Unix(0, 0)) returns a ULID prefixed with ten zeroes.
func ULID(at ...time.Time) (string, error) {
	stamp := arg(at, time.Now()).UnixMilli()
	if stamp < 0 {
		return "", format.InvalidArgument("The timestamp must be positive.")
	}
	if stamp >= 1<<48 {
		return "", format.InvalidArgument("timestamp outside ULID range")
	}
	b, e := ulidSequence.next(stamp, false)
	if e != nil {
		return "", e
	}
	var raw [17]byte
	putTime(raw[1:7], stamp)
	copy(raw[7:], b[:])
	var out [26]byte
	for i := range out {
		bit := 6 + i*5
		p, q := bit/8, bit%8
		v := uint16(raw[p]) << 8
		if p+1 < len(raw) {
			v |= uint16(raw[p+1])
		}
		out[i] = crockford[(v>>(11-q))&31]
	}
	return string(out[:]), nil
}
