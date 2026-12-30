package tiles

import (
	"encoding/binary"
	"fmt"
	"math"
)

type field struct {
	num, wire int
	varint    uint64
	bytes     []byte
}

type decodedLayer struct {
	name     string
	extent   uint64
	keys     []string
	features []decodedFeature
}

type decodedFeature struct {
	kind  uint64
	props map[string]any
	paths [][][2]int
}

func (f decodedFeature) weight() int64 {
	if count, ok := f.props["count"].(int64); ok {
		return count
	}
	return 1
}

func decodeTile(content []byte) []decodedLayer {
	var layers []decodedLayer
	for _, f := range readFields(content) {
		if f.num == 3 {
			layers = append(layers, decodeLayer(f.bytes))
		}
	}
	return layers
}

func decodeIDs(layers []decodedLayer) []string {
	var ids []string
	for _, layer := range layers {
		for _, feature := range layer.features {
			ids = append(ids, fmt.Sprint(feature.props["id"]))
		}
	}
	return ids
}

func decodeLayer(data []byte) decodedLayer {
	var layer decodedLayer
	var features [][]field
	var values []any
	for _, f := range readFields(data) {
		switch f.num {
		case 1:
			layer.name = string(f.bytes)
		case 2:
			features = append(features, readFields(f.bytes))
		case 3:
			layer.keys = append(layer.keys, string(f.bytes))
		case 4:
			values = append(values, decodeValue(f.bytes))
		case 5:
			layer.extent = f.varint
		}
	}
	for _, fields := range features {
		layer.features = append(layer.features, decodeFeature(fields, layer.keys, values))
	}
	return layer
}

func decodeValue(data []byte) any {
	for _, f := range readFields(data) {
		switch f.num {
		case 1:
			return string(f.bytes)
		case 4, 5:
			return int64(f.varint)
		case 3:
			return math.Float64frombits(binary.LittleEndian.Uint64(f.bytes))
		case 6:
			return int64(f.varint>>1) ^ -int64(f.varint&1)
		case 7:
			return f.varint != 0
		}
	}
	return nil
}

func decodeFeature(fields []field, keys []string, values []any) decodedFeature {
	var feature decodedFeature
	var tags, geometry []uint32
	for _, f := range fields {
		switch f.num {
		case 2:
			tags = packed(f.bytes)
		case 3:
			feature.kind = f.varint
		case 4:
			geometry = packed(f.bytes)
		}
	}
	feature.props = map[string]any{}
	for i := 0; i < len(tags); i += 2 {
		feature.props[keys[tags[i]]] = values[tags[i+1]]
	}
	feature.paths = decodePaths(geometry)
	return feature
}

func decodePaths(commands []uint32) [][][2]int {
	var paths [][][2]int
	var x, y int
	for i := 0; i < len(commands); {
		command, count := commands[i]&7, int(commands[i]>>3)
		i++
		for range count {
			if command == 7 {
				continue
			}
			if command == 1 {
				paths = append(paths, nil)
			}
			x += unzigzag(commands[i])
			y += unzigzag(commands[i+1])
			i += 2
			paths[len(paths)-1] = append(paths[len(paths)-1], [2]int{x, y})
		}
	}
	return paths
}

func unzigzag(value uint32) int {
	return int(value>>1) ^ -int(value&1)
}

func packed(data []byte) []uint32 {
	var values []uint32
	for len(data) > 0 {
		value, n := binary.Uvarint(data)
		values = append(values, uint32(value))
		data = data[n:]
	}
	return values
}

func readFields(data []byte) []field {
	var fields []field
	for len(data) > 0 {
		key, n := binary.Uvarint(data)
		data = data[n:]
		f := field{num: int(key >> 3), wire: int(key & 7)}
		switch f.wire {
		case 0:
			f.varint, n = binary.Uvarint(data)
			data = data[n:]
		case 1:
			f.bytes, data = data[:8], data[8:]
		case 2:
			length, size := binary.Uvarint(data)
			data = data[size:]
			f.bytes, data = data[:length], data[length:]
		case 5:
			f.bytes, data = data[:4], data[4:]
		}
		fields = append(fields, f)
	}
	return fields
}
