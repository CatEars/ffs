package bonkcoding

import (
	"io"
)

type Bonkcoder struct {
	writer      io.Writer
	storedError error
}

func (b *Bonkcoder) pushHeaderArray(length int) {
	b.PushByte(0x1)
	b.PushInt64(int64(length))
}

func (b *Bonkcoder) pushHeaderObject() {
	b.PushByte(0x2)
}

func (b *Bonkcoder) DeclareInt16(name string) {
	b.PushByte(0x20)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareInt32(name string) {
	b.PushByte(0x21)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareInt64(name string) {
	b.PushByte(0x22)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareUInt16(name string) {
	b.PushByte(0x23)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareUInt32(name string) {
	b.PushByte(0x24)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareUInt64(name string) {
	b.PushByte(0x25)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareString(name string) {
	b.PushByte(0x26)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareFloat32(name string) {
	b.PushByte(0x27)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareFloat64(name string) {
	b.PushByte(0x28)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareBool(name string) {
	b.PushByte(0x29)
	b.PushString(name)
}

func (b *Bonkcoder) DeclareBytes(name string) {
	b.PushByte(0x2a)
	b.PushString(name)
}

func (b *Bonkcoder) declareEnd() {
	b.PushByte(0x0)
}

type Bonkcodable interface {
	Define(*Bonkcoder)
	Encode(*Bonkcoder)
}

func (b *Bonkcoder) PushString(name string) {
	b.PushUInt64(uint64(len(name)))
	b.pushBytes([]byte(name))
}

func (b *Bonkcoder) PushBool(v bool) {
	if v {
		b.PushByte(0x1)
	} else {
		b.PushByte(0x0)
	}
}

func (b *Bonkcoder) PushByte(v byte) {
	b.pushBytes([]byte{v})
}

func (b *Bonkcoder) PushInt16(v int16) {
	b.pushBytes([]byte{
		byte(v & 255),
		byte((v >> 8) & 255),
	})
}

func (b *Bonkcoder) PushInt32(v int32) {
	b.pushBytes([]byte{
		byte(v & 255),
		byte((v >> 8) & 255),
		byte((v >> 16) & 255),
		byte((v >> 24) & 255),
	})
}

func (b *Bonkcoder) PushInt64(v int64) {
	b.pushBytes([]byte{
		byte(v & 255),
		byte((v >> 8) & 255),
		byte((v >> 16) & 255),
		byte((v >> 24) & 255),
		byte((v >> 32) & 255),
		byte((v >> 40) & 255),
		byte((v >> 48) & 255),
		byte((v >> 56) & 255),
	})
}

func (b *Bonkcoder) PushUInt16(v uint16) {
	b.pushBytes([]byte{
		byte(v & 255),
		byte((v >> 8) & 255),
	})
}

func (b *Bonkcoder) PushUInt32(v uint32) {
	b.pushBytes([]byte{
		byte(v & 255),
		byte((v >> 8) & 255),
		byte((v >> 16) & 255),
		byte((v >> 24) & 255),
	})
}

func (b *Bonkcoder) PushUInt64(v uint64) {
	b.pushBytes([]byte{
		byte(v & 255),
		byte((v >> 8) & 255),
		byte((v >> 16) & 255),
		byte((v >> 24) & 255),
		byte((v >> 32) & 255),
		byte((v >> 40) & 255),
		byte((v >> 48) & 255),
		byte((v >> 56) & 255),
	})
}

func (b *Bonkcoder) pushBytes(arr []byte) {
	full := len(arr)
	for count := 0; count < full; {
		next := arr[count:min(full, count+1024*32)]
		n, err := b.writer.Write(next)
		if err != nil {
			b.storedError = err
			return
		}
		count += n
	}
}

func EncodeArray[T Bonkcodable](w io.Writer, arr []T) error {
	encoder := &Bonkcoder{
		writer: w,
	}
	encoder.pushHeaderArray(len(arr))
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

	return encoder.storedError
}

func EncodeObject(w io.Writer, obj Bonkcodable) error {
	encoder := &Bonkcoder{
		writer: w,
	}
	encoder.pushHeaderObject()
	obj.Define(encoder)
	encoder.declareEnd()
	obj.Encode(encoder)
	return encoder.storedError
}
