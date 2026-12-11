package export

import (
	"bytes"
	"errors"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/trendvidia/protowire-go/encoding/pxf"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	_ "google.golang.org/protobuf/types/known/durationpb"
	_ "google.golang.org/protobuf/types/known/timestamppb"
)

// rowDescriptor builds the message the columns declare, with the field
// numbers the exporter gives them.
func rowDescriptor(t *testing.T, cols []Column) protoreflect.MessageDescriptor {
	t.Helper()
	scalars := map[FieldType]descriptorpb.FieldDescriptorProto_Type{
		FieldString: descriptorpb.FieldDescriptorProto_TYPE_STRING,
		FieldBool:   descriptorpb.FieldDescriptorProto_TYPE_BOOL,
		FieldInt64:  descriptorpb.FieldDescriptorProto_TYPE_INT64,
		FieldUint64: descriptorpb.FieldDescriptorProto_TYPE_UINT64,
		FieldDouble: descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
		FieldBytes:  descriptorpb.FieldDescriptorProto_TYPE_BYTES,
	}
	row := &descriptorpb.DescriptorProto{Name: proto.String("Row")}
	for i, col := range cols {
		fd := &descriptorpb.FieldDescriptorProto{
			Name:   proto.String(col.Field),
			Number: proto.Int32(int32(i + 1)),
			Label:  descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
		}
		if scalar, ok := scalars[col.Type]; ok {
			fd.Type = scalar.Enum()
		} else {
			fd.Type = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
			fd.TypeName = proto.String("." + col.Type.String())
		}
		row.Field = append(row.Field, fd)
	}
	file, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:        proto.String("row.proto"),
		Package:     proto.String("decode.v1"),
		Syntax:      proto.String("proto3"),
		Dependency:  []string{"google/protobuf/duration.proto", "google/protobuf/timestamp.proto"},
		MessageType: []*descriptorpb.DescriptorProto{row},
	}, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatal(err)
	}
	return file.Messages().Get(0)
}

// exportAndDecode exports data and reads it back with the PXF decoder, one
// map of the fields that are set per row.
func exportAndDecode(t *testing.T, cols []Column, data DataAccess) []map[string]any {
	t.Helper()
	var buf bytes.Buffer
	if err := PXF(&buf, "decode.v1.Row", cols, data); err != nil {
		t.Fatal(err)
	}
	doc := buf.String()
	r, err := pxf.NewDatasetReader(&buf)
	if err != nil {
		t.Fatalf("decoder refused the document: %v\n%s", err, doc)
	}
	if r.Type() != "decode.v1.Row" {
		t.Errorf("dataset type = %q", r.Type())
	}
	desc := rowDescriptor(t, cols)
	var rows []map[string]any
	for {
		msg := dynamicpb.NewMessage(desc)
		err := r.Scan(msg)
		if errors.Is(err, io.EOF) {
			return rows
		}
		if err != nil {
			t.Fatalf("decoder refused row %d: %v\n%s", len(rows), err, doc)
		}
		row := map[string]any{}
		msg.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
			if fd.Message() == nil {
				row[string(fd.Name())] = v.Interface()
				return true
			}
			fields := fd.Message().Fields()
			seconds := v.Message().Get(fields.ByName("seconds")).Int()
			nanos := v.Message().Get(fields.ByName("nanos")).Int()
			if fd.Message().Name() == "Timestamp" {
				row[string(fd.Name())] = time.Unix(seconds, nanos).UTC()
			} else {
				row[string(fd.Name())] = time.Duration(seconds)*time.Second + time.Duration(nanos)
			}
			return true
		})
		rows = append(rows, row)
	}
}

// The other PXF tests compare text the exporter wrote with text the test
// wrote. This one asks the decoder, which is what reads the file (#1915).
func TestPXF_DecoderReadsEveryTypeBack(t *testing.T) {
	cols := []Column{
		{Field: "s", Type: FieldString},
		{Field: "b", Type: FieldBool},
		{Field: "i", Type: FieldInt64},
		{Field: "u", Type: FieldUint64},
		{Field: "d", Type: FieldDouble},
		{Field: "y", Type: FieldBytes},
		{Field: "ts", Type: FieldTimestamp},
		{Field: "dur", Type: FieldDuration},
		{Field: "f", Type: FieldString, Formatter: func(v any) string { return "<" + v.(string) + ">" }},
	}
	in := sliceData{
		{
			"s": "\"q\" \\ \n\r\t\x00\x01\x7f é \U0001F600", "b": true,
			"i": int64(math.MinInt64), "u": uint64(math.MaxUint64), "d": math.Inf(-1),
			"y": []byte{0xff, 0x00, 'a'}, "f": "日本",
			"ts":  time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC),
			"dur": -1500 * time.Nanosecond,
		},
		{}, // every cell empty
		{
			"i": int64(math.MaxInt64), "d": math.MaxFloat64,
			"ts":  time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC),
			"dur": time.Duration(math.MaxInt64),
		},
	}
	got := exportAndDecode(t, cols, in)
	if len(got) != len(in) {
		t.Fatalf("decoded %d rows, want %d", len(got), len(in))
	}
	for r, want := range in {
		for _, col := range cols {
			w, g := want[col.Field], got[r][col.Field]
			if col.Formatter != nil && w != nil {
				w = col.Formatter(w)
			}
			if !reflect.DeepEqual(g, w) {
				t.Errorf("row %d column %s = %v, want %v", r, col.Field, g, w)
			}
		}
	}
}

func TestPXF_InvalidUTF8Errors(t *testing.T) {
	data := sliceData{{"s": "fine"}, {"s": "a\xffb"}}
	for name, col := range map[string]Column{
		"cell":      {Field: "s", Type: FieldString},
		"formatter": {Field: "s", Formatter: func(v any) string { return v.(string) }},
	} {
		t.Run(name, func(t *testing.T) {
			err := PXF(io.Discard, "p.T", []Column{col}, data)
			if err == nil {
				t.Fatal("a string that is not UTF-8 was exported")
			}
			for _, want := range []string{"row 1", `column "s"`, "UTF-8"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}

// A time RFC 3339 cannot write in its own zone is written in UTC, and reads
// back as the same instant.
func TestPXF_TimestampKeepsInstant(t *testing.T) {
	cols := []Column{{Field: "ts", Type: FieldTimestamp}}
	zone := func(offset int) *time.Location { return time.FixedZone("", offset) }
	for name, ts := range map[string]time.Time{
		"zero time":               {},
		"zero time, west":         time.Time{}.In(zone(-5 * 3600)),
		"whole-minute offset":     time.Date(2026, 1, 2, 3, 4, 5, 0, zone(5*3600+45*60)),
		"offset with seconds":     time.Date(1890, 1, 1, 0, 0, 0, 0, zone(-(3*3600 + 6*60 + 28))),
		"offset past a day":       time.Date(1990, 1, 1, 0, 0, 0, 0, zone(25*3600)),
		"offset past minus a day": time.Date(1990, 1, 1, 0, 0, 0, 0, zone(-25*3600)),
		"year 10000 in zone":      time.Date(10000, 1, 1, 1, 0, 0, 0, zone(2*3600)),
	} {
		t.Run(name, func(t *testing.T) {
			got := exportAndDecode(t, cols, sliceData{{"ts": ts}})
			if g, _ := got[0]["ts"].(time.Time); !g.Equal(ts) {
				t.Errorf("read back %v, want %v", got[0]["ts"], ts)
			}
		})
	}

	// The zone is kept where it can be.
	var buf bytes.Buffer
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, zone(5*3600+45*60))
	if err := PXF(&buf, "p.T", cols, sliceData{{"ts": ts}}); err != nil {
		t.Fatal(err)
	}
	if got := datasetPart(t, buf.String())[1]; got != "(2026-01-02T03:04:05+05:45)" {
		t.Errorf("row = %s", got)
	}
}

func TestPXF_TimestampOutOfRangeErrors(t *testing.T) {
	cols := []Column{{Field: "ts", Type: FieldTimestamp}}
	for name, ts := range map[string]time.Time{
		"year 10000":         time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
		"year 10000 in UTC":  time.Date(9999, 12, 31, 23, 0, 0, 0, time.FixedZone("", -5*3600)),
		"year 0":             time.Date(0, 12, 31, 0, 0, 0, 0, time.UTC),
		"before our era":     time.Date(-5, 1, 1, 0, 0, 0, 0, time.UTC),
		"year 0 in UTC only": time.Date(1, 1, 1, 0, 0, 0, 0, time.FixedZone("", 3600)),
	} {
		t.Run(name, func(t *testing.T) {
			err := PXF(io.Discard, "p.T", cols, sliceData{{"ts": time.Now()}, {"ts": ts}})
			if err == nil || !strings.Contains(err.Error(), `row 1: column "ts"`) {
				t.Errorf("err = %v, want one naming row 1 and column ts", err)
			}
		})
	}
}
