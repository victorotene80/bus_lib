package message

type Command interface {
	Name() string
	Version() int
}

type Query interface {
	Name() string
	Version() int
}

type ID struct {
	Name    string
	Version int
}

func OfCommand(c Command) ID { return ID{Name: c.Name(), Version: c.Version()} }
func OfQuery(q Query) ID     { return ID{Name: q.Name(), Version: q.Version()} }

func (id ID) Valid() bool { return id.Name != "" && id.Version > 0 }

func (id ID) String() string { return id.Name + ":v" + itoa(id.Version) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + (n % 10))
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
