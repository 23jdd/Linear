//go:build !js

package desktopcli

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf16"
)

func utf16Bytes(s string) []byte {
	u := utf16.Encode([]rune(s + "\x00"))
	result := make([]byte, len(u)*2)
	for i, n := range u {
		binary.LittleEndian.PutUint16(result[i*2:], n)
	}
	return result
}

func padResource(b *bytes.Buffer) {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

// versionBlock encodes the SDK VS_VERSIONINFO block structure. Text values
// count UTF-16 code units, while binary values count bytes.
func versionBlock(key string, typ uint16, value []byte, children ...[]byte) ([]byte, error) {
	var b bytes.Buffer
	b.Write(make([]byte, 6))
	b.Write(utf16Bytes(key))
	if len(value) > 0 {
		padResource(&b)
		b.Write(value)
	}
	for _, child := range children {
		padResource(&b)
		b.Write(child)
	}
	if b.Len() > 65535 {
		return nil, errors.New("linear: version resource too large")
	}
	vlen := len(value)
	if typ == 1 {
		vlen /= 2
	}
	data := b.Bytes()
	binary.LittleEndian.PutUint16(data, uint16(len(data)))
	binary.LittleEndian.PutUint16(data[2:], uint16(vlen))
	binary.LittleEndian.PutUint16(data[4:], typ)
	return data, nil
}

func versionResource(name string, p PackageConfig) ([]byte, error) {
	version, err := parsePackageVersion(p.Version)
	if err != nil {
		return nil, err
	}
	ms := uint32(version[0])<<16 | uint32(version[1])
	ls := uint32(version[2]) << 16
	var fixed bytes.Buffer
	for _, v := range []uint32{0xFEEF04BD, 0x00010000, ms, ls, ms, ls, 0x3f, 0, 0x00040004, 1, 0, 0, 0} {
		_ = binary.Write(&fixed, binary.LittleEndian, v)
	}
	var strings [][]byte
	for _, v := range [][2]string{
		{"CompanyName", p.Publisher}, {"FileDescription", name}, {"FileVersion", p.Version + ".0"},
		{"InternalName", name}, {"OriginalFilename", name + ".exe"}, {"ProductName", name}, {"ProductVersion", p.Version},
	} {
		b, err := versionBlock(v[0], 1, utf16Bytes(v[1]))
		if err != nil {
			return nil, err
		}
		strings = append(strings, b)
	}
	table, err := versionBlock("040904B0", 1, nil, strings...)
	if err != nil {
		return nil, err
	}
	stringInfo, err := versionBlock("StringFileInfo", 1, nil, table)
	if err != nil {
		return nil, err
	}
	translation, err := versionBlock("Translation", 0, []byte{0x09, 0x04, 0xb0, 0x04})
	if err != nil {
		return nil, err
	}
	varInfo, err := versionBlock("VarFileInfo", 1, nil, translation)
	if err != nil {
		return nil, err
	}
	return versionBlock("VS_VERSION_INFO", 0, fixed.Bytes(), stringInfo, varInfo)
}

// readICO splits a Windows ICO file into RT_ICON payloads and the corresponding
// RT_GROUP_ICON directory. The IDs are private to the packaged executable.
func readICO(path string) ([]byte, [][]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if err != nil {
		return nil, nil, err
	}
	if len(data) > 16<<20 {
		return nil, nil, errors.New("linear: ICO exceeds 16 MiB")
	}
	if len(data) < 6 || binary.LittleEndian.Uint16(data) != 0 || binary.LittleEndian.Uint16(data[2:]) != 1 {
		return nil, nil, errors.New("linear: invalid ICO header")
	}
	count := int(binary.LittleEndian.Uint16(data[4:]))
	if count <= 0 || count > 256 || len(data) < 6+count*16 {
		return nil, nil, errors.New("linear: invalid ICO directory")
	}
	group := make([]byte, 6+count*14)
	copy(group, data[:6])
	images := make([][]byte, count)
	for i := 0; i < count; i++ {
		entry := data[6+i*16 : 6+(i+1)*16]
		size := uint64(binary.LittleEndian.Uint32(entry[8:]))
		offset := uint64(binary.LittleEndian.Uint32(entry[12:]))
		if size == 0 || offset < uint64(6+count*16) || offset+size > uint64(len(data)) {
			return nil, nil, fmt.Errorf("linear: invalid ICO image %d", i)
		}
		index := 6 + 14*i
		copy(group[index:index+12], entry[:12])
		binary.LittleEndian.PutUint16(group[index+12:], uint16(2000+i))
		images[i] = data[offset : offset+size]
	}
	return group, images, nil
}
