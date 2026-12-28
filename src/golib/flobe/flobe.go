package flobe

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
)

type Encoder struct {
	writer      *bufio.Writer
	storedError error
	scratch     [8]byte
}

func (b *Encoder) pushArrayHeader(length int) {
	b.PushByte(0x1)
	b.PushInt64(int64(length))
}

func (b *Encoder) pushObjectHeader() {
	b.PushByte(0x2)
}

func (b *Encoder) DeclareInt16(name string) {
	b.PushByte(0x20)
	b.PushShortString(name)
}

func (b *Encoder) DeclareInt32(name string) {
	b.PushByte(0x21)
	b.PushShortString(name)
}

func (b *Encoder) DeclareInt64(name string) {
	b.PushByte(0x22)
	b.PushShortString(name)
}

func (b *Encoder) DeclareUInt16(name string) {
	b.PushByte(0x23)
	b.PushShortString(name)
}

func (b *Encoder) DeclareUInt32(name string) {
	b.PushByte(0x24)
	b.PushShortString(name)
}

func (b *Encoder) DeclareUInt64(name string) {
	b.PushByte(0x25)
	b.PushShortString(name)
}

func (b *Encoder) DeclareString(name string) {
	b.PushByte(0x26)
	b.PushShortString(name)
}

func (b *Encoder) DeclareFloat32(name string) {
	b.PushByte(0x27)
	b.PushShortString(name)
}

func (b *Encoder) DeclareFloat64(name string) {
	b.PushByte(0x28)
	b.PushShortString(name)
}

func (b *Encoder) DeclareBool(name string) {
	b.PushByte(0x29)
	b.PushShortString(name)
}

func (b *Encoder) DeclareBytes(name string) {
	b.PushByte(0x2a)
	b.PushShortString(name)
}

func (b *Encoder) DeclareShortString(name string) {
	b.PushByte(0x2b)
	b.PushShortString(name)
}

func (b *Encoder) declareEnd() {
	b.PushByte(0x0)
}

type Encodable interface {
	Define(*Encoder)
	Encode(*Encoder)
}

func (b *Encoder) PushString(v string) {
	if b.storedError != nil {
		return
	}
	b.PushUInt64(uint64(len(v)))
	n, err := io.WriteString(b.writer, v)
	if err != nil {
		b.storedError = err
	} else if n != len(v) {
		b.storedError = io.ErrShortWrite
	}
}

const shortStringMaxLen = 256*256 - 1

func (b *Encoder) PushShortString(v string) {
	if b.storedError != nil {
		return
	}
	if len(v) > shortStringMaxLen {
		b.storedError = errors.New("Trying to store too long string in short string size")
	} else {
		b.PushUInt16(uint16(len(v)))
		n, err := io.WriteString(b.writer, v)
		if err != nil {
			b.storedError = err
		} else if n != len(v) {
			b.storedError = io.ErrShortWrite
		}
	}
}

func (b *Encoder) PushBool(v bool) {
	if b.storedError != nil {
		return
	}
	if v {
		b.PushByte(0x1)
	} else {
		b.PushByte(0x0)
	}
}

func (b *Encoder) PushByte(v byte) {
	if b.storedError != nil {
		return
	}
	b.scratch[0] = v
	b.pushBytes(b.scratch[:1])
}

func (b *Encoder) PushInt16(v int16) {
	if b.storedError != nil {
		return
	}
	binary.LittleEndian.PutUint16(b.scratch[:], uint16(v))
	b.pushBytes(b.scratch[:2])
}

func (b *Encoder) PushInt32(v int32) {
	if b.storedError != nil {
		return
	}
	binary.LittleEndian.PutUint32(b.scratch[:], uint32(v))
	b.pushBytes(b.scratch[:4])
}

func (b *Encoder) PushInt64(v int64) {
	if b.storedError != nil {
		return
	}
	binary.LittleEndian.PutUint64(b.scratch[:], uint64(v))
	b.pushBytes(b.scratch[:8])
}

func (b *Encoder) PushUInt16(v uint16) {
	if b.storedError != nil {
		return
	}
	binary.LittleEndian.PutUint16(b.scratch[:], uint16(v))
	b.pushBytes(b.scratch[:2])
}

func (b *Encoder) PushUInt32(v uint32) {
	if b.storedError != nil {
		return
	}
	binary.LittleEndian.PutUint32(b.scratch[:], uint32(v))
	b.pushBytes(b.scratch[:4])
}

func (b *Encoder) PushUInt64(v uint64) {
	if b.storedError != nil {
		return
	}
	binary.LittleEndian.PutUint64(b.scratch[:], uint64(v))
	b.pushBytes(b.scratch[:8])
}

func (b *Encoder) pushBytes(arr []byte) {
	if b.storedError != nil {
		return
	}
	n, err := b.writer.Write(arr)
	if err != nil {
		b.storedError = err
	} else if n != len(arr) {
		b.storedError = io.ErrShortWrite
	}
}

func WriteArray[T Encodable](w io.Writer, arr []T) error {
	encoder := &Encoder{
		writer: bufio.NewWriter(w),
	}
	encoder.pushArrayHeader(len(arr))
	if len(arr) > 0 {
		representative := arr[0]
		representative.Define(encoder)
		if encoder.storedError != nil {
			return encoder.storedError
		}
		encoder.declareEnd()
		for _, obj := range arr {
			obj.Encode(encoder)
			if encoder.storedError != nil {
				return encoder.storedError
			}
		}
	}

	err := encoder.writer.Flush()
	if err != nil {
		return err
	}
	return encoder.storedError
}

func EncodeArray[T Encodable](arr []T) ([]byte, error) {
	var buff bytes.Buffer
	err := WriteArray(&buff, arr)
	if err != nil {
		return []byte{}, err
	}
	return buff.Bytes(), err
}

func WriteObject(w io.Writer, obj Encodable) error {
	encoder := &Encoder{
		writer: bufio.NewWriter(w),
	}
	encoder.pushObjectHeader()
	obj.Define(encoder)
	if encoder.storedError != nil {
		return encoder.storedError
	}
	encoder.declareEnd()
	obj.Encode(encoder)

	if encoder.storedError != nil {
		return encoder.storedError
	}

	err := encoder.writer.Flush()
	if err != nil {
		return err
	}
	return encoder.storedError
}

func EncodeObject(w io.Writer, obj Encodable) ([]byte, error) {
	var buff bytes.Buffer
	err := WriteObject(&buff, obj)
	if err != nil {
		return []byte{}, err
	}
	return buff.Bytes(), err
}
