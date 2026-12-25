package jsonserialization

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	absser "github.com/microsoft/kiota-abstractions-go/serialization"
	"github.com/microsoft/kiota-serialization-json-go/internal"
	"github.com/stretchr/testify/require"
)

func TestGetSerializedContentKeepsCollectionIntact(t *testing.T) {
	serializer := NewJsonSerializationWriter()
	defer serializer.Close()

	first := internal.NewTestEntity()
	firstID := "first,]}"
	first.SetId(&firstID)
	second := internal.NewTestEntity()
	secondID := "second"
	second.SetId(&secondID)

	require.NoError(t, serializer.WriteCollectionOfObjectValues("", []absser.Parsable{first, nil, second}))
	want := `[{"id":"first,]}"},null,{"id":"second"}]`
	result, err := serializer.GetSerializedContent()
	require.NoError(t, err)
	require.Equal(t, want, string(result))

	// Reading serialized content must not shift the underlying bytes or make
	// the recorded separators invalid for later reads.
	again, err := serializer.GetSerializedContent()
	require.NoError(t, err)
	require.Equal(t, result, again)
	require.True(t, json.Valid(again))
}

func TestSerializeLargeObjectCollection(t *testing.T) {
	serializer := NewJsonSerializationWriter()
	defer serializer.Close()

	type item struct {
		ID string `json:"id"`
	}
	want := make([]item, 4096)
	collection := make([]absser.Parsable, len(want))
	for i := range want {
		want[i].ID = fmt.Sprintf("item-%d,]}", i)
		entity := internal.NewTestEntity()
		entity.SetId(&want[i].ID)
		collection[i] = entity
	}

	require.NoError(t, serializer.WriteCollectionOfObjectValues("", collection))
	actual, err := serializer.GetSerializedContent()
	require.NoError(t, err)
	expected, err := json.Marshal(want)
	require.NoError(t, err)
	require.Equal(t, expected, actual)

	// The result is an isolated copy, as before.
	actual[0] = ' '
	again, err := serializer.GetSerializedContent()
	require.NoError(t, err)
	require.Equal(t, expected, again)
}

func TestGetSerializedContentCompactsAdjacentSeparators(t *testing.T) {
	cases := []struct {
		name   string
		chunks []string
		want   string
	}{
		{
			name:   "before_array_end",
			chunks: []string{`["literal,,]}"`, "2", "", "]"},
			want:   `["literal,,]}",2]`,
		},
		{
			name:   "before_object_end",
			chunks: []string{`{"literal":",,]}"`, `"number":2`, "", "}"},
			want:   `{"literal":",,]}","number":2}`,
		},
		{
			name:   "at_end_of_buffer",
			chunks: []string{`["literal,,]}"`, "2]", "", ""},
			want:   `["literal,,]}",2]`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writer := NewJsonSerializationWriter()
			defer writer.Close()

			// Only commas emitted between chunks are tracked. Each input has
			// a normal separator, two adjacent trailing separators, and
			// literal commas and closing brackets that must remain unchanged.
			for i, chunk := range tc.chunks {
				if i > 0 {
					writer.writePropertySeparator()
				}
				writer.writeRawValue(chunk)
			}
			raw := writer.getWriter().String()
			indices := append([]int(nil), writer.separatorIndices...)

			result, err := writer.GetSerializedContent()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(result))
			require.True(t, json.Valid(result))
			require.Equal(t, raw, writer.getWriter().String())
			require.Equal(t, indices, writer.separatorIndices)

			// A caller can modify the returned slice without affecting later reads.
			result[0] = ' '
			again, err := writer.GetSerializedContent()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(again))
		})
	}
}

func TestGetSerializedContentCompactsComposedCollectionSeparators(t *testing.T) {
	writer := NewJsonSerializationWriter()
	defer writer.Close()

	value := "literal,,]}"
	first := internal.NewUnionTypeMock()
	first.SetStringValue(&value)
	// Unset composed values write no bytes. When these occur at the end of
	// a collection, the collection writer still emits a separator for each.
	collection := []absser.Parsable{first, internal.NewUnionTypeMock(), internal.NewUnionTypeMock()}
	require.NoError(t, writer.WriteCollectionOfObjectValues("", collection))
	require.Equal(t, `["literal,,]}",,,]`, writer.getWriter().String())

	for i := 0; i < 2; i++ {
		result, err := writer.GetSerializedContent()
		require.NoError(t, err)
		require.Equal(t, `["literal,,]}"]`, string(result))
		require.True(t, json.Valid(result))
	}
}

func BenchmarkSerializeObjectCollection(b *testing.B) {
	factory := absser.DefaultSerializationWriterFactoryInstance.ContentTypeAssociatedFactories
	old, hadOld := factory["application/json"]
	factory["application/json"] = NewJsonSerializationWriterFactory()
	defer func() {
		if hadOld {
			factory["application/json"] = old
		} else {
			delete(factory, "application/json")
		}
	}()

	entity := internal.NewTestEntity()
	id, location := "some-id", "a long location name, with a comma"
	entity.SetId(&id)
	entity.SetOfficeLocation(&location)

	for _, size := range []int{1000, 10000, 30000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			collection := make([]absser.Parsable, size)
			for i := range collection {
				collection[i] = entity
			}
			b.ReportAllocs()
			var serialized []byte
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var err error
				serialized, err = absser.SerializeCollectionToJson(collection)
				if err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			const object = `{"id":"some-id","officeLocation":"a long location name, with a comma"}`
			expected := "[" + strings.Repeat(object+",", size-1) + object + "]"
			if string(serialized) != expected {
				b.Fatal("serialized collection differed from expected JSON")
			}
		})
	}
}
