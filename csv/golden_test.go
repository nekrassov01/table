package csv

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nekrassov01/table"
	"github.com/nekrassov01/table/internal/testutil"
)

type (
	flag   bool
	size   uint
	ratio  float32
	amount float64
)

func TestGolden_TableAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_all_placeholder", goldenAllPlaceholder().renderTable(t))
}

func TestGolden_StreamAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_all_placeholder", goldenAllPlaceholder().renderStream(t))
}

func TestGolden_TableBandBlank(t *testing.T) {
	testutil.AssertGolden(t, "common_band_blank", goldenBandBlank().renderTable(t))
}

func TestGolden_StreamBandBlank(t *testing.T) {
	testutil.AssertGolden(t, "common_band_blank", goldenBandBlank().renderStream(t))
}

func TestGolden_TableBasic(t *testing.T) {
	testutil.AssertGolden(t, "common_basic", goldenBasic().renderTable(t))
}

func TestGolden_StreamBasic(t *testing.T) {
	testutil.AssertGolden(t, "common_basic", goldenBasic().renderStream(t))
}

func TestGolden_TableCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_cjk", goldenCJK().renderTable(t))
}

func TestGolden_StreamCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_cjk", goldenCJK().renderStream(t))
}

func TestGolden_TableCRLFQuote(t *testing.T) {
	testutil.AssertGolden(t, "common_crlf_quote", goldenCRLFQuote().renderTable(t))
}

func TestGolden_StreamCRLFQuote(t *testing.T) {
	testutil.AssertGolden(t, "common_crlf_quote", goldenCRLFQuote().renderStream(t))
}

func TestGolden_TableControlChars(t *testing.T) {
	testutil.AssertGolden(t, "common_control_chars", goldenControlChars().renderTable(t))
}

func TestGolden_StreamControlChars(t *testing.T) {
	testutil.AssertGolden(t, "common_control_chars", goldenControlChars().renderStream(t))
}

func TestGolden_TableDelimiterPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_delimiter_placeholder", goldenDelimiterPlaceholder().renderTable(t))
}

func TestGolden_StreamDelimiterPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_delimiter_placeholder", goldenDelimiterPlaceholder().renderStream(t))
}

func TestGolden_TableDelimiterTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_delimiter_transformer", goldenDelimiterTransformer().renderTable(t))
}

func TestGolden_StreamDelimiterTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_delimiter_transformer", goldenDelimiterTransformer().renderStream(t))
}

func TestGolden_TableDelimiterUnicode(t *testing.T) {
	testutil.AssertGolden(t, "common_delimiter_unicode", goldenDelimiterUnicode().renderTable(t))
}

func TestGolden_StreamDelimiterUnicode(t *testing.T) {
	testutil.AssertGolden(t, "common_delimiter_unicode", goldenDelimiterUnicode().renderStream(t))
}

func TestGolden_TableEmoji(t *testing.T) {
	testutil.AssertGolden(t, "common_emoji", goldenEmoji().renderTable(t))
}

func TestGolden_StreamEmoji(t *testing.T) {
	testutil.AssertGolden(t, "common_emoji", goldenEmoji().renderStream(t))
}

func TestGolden_TableEmptyHeaderLabel(t *testing.T) {
	testutil.AssertGolden(t, "common_empty_header_label", goldenEmptyHeaderLabel().renderTable(t))
}

func TestGolden_StreamEmptyHeaderLabel(t *testing.T) {
	testutil.AssertGolden(t, "common_empty_header_label", goldenEmptyHeaderLabel().renderStream(t))
}

func TestGolden_TableEmptyVsNil(t *testing.T) {
	testutil.AssertGolden(t, "common_empty_vs_nil", goldenEmptyVsNil().renderTable(t))
}

func TestGolden_StreamEmptyVsNil(t *testing.T) {
	testutil.AssertGolden(t, "common_empty_vs_nil", goldenEmptyVsNil().renderStream(t))
}

func TestGolden_TableFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_footer", goldenFooter().renderTable(t))
}

func TestGolden_StreamFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_footer", goldenFooter().renderStream(t))
}

func TestGolden_TableFooterDelimiter(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_delimiter", goldenFooterDelimiter().renderTable(t))
}

func TestGolden_StreamFooterDelimiter(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_delimiter", goldenFooterDelimiter().renderStream(t))
}

func TestGolden_TableFooterEmptyBody(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_empty_body", goldenFooterEmptyBody().renderTable(t))
}

func TestGolden_StreamFooterEmptyBody(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_empty_body", goldenFooterEmptyBody().renderStream(t))
}

func TestGolden_TableFooterNoHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_no_header", goldenFooterNoHeader().renderTable(t))
}

func TestGolden_StreamFooterNoHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_no_header", goldenFooterNoHeader().renderStream(t))
}

func TestGolden_TableFooterTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_transformer", goldenFooterTransformer().renderTable(t))
}

func TestGolden_StreamFooterTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_transformer", goldenFooterTransformer().renderStream(t))
}

func TestGolden_TableHeaderOnly(t *testing.T) {
	testutil.AssertGolden(t, "common_header_only", goldenHeaderOnly().renderTable(t))
}

func TestGolden_StreamHeaderOnly(t *testing.T) {
	testutil.AssertGolden(t, "common_header_only", goldenHeaderOnly().renderStream(t))
}

func TestGolden_TableHeaderWiderThanRows(t *testing.T) {
	testutil.AssertGolden(t, "common_header_wider_than_rows", goldenHeaderWiderThanRows().renderTable(t))
}

func TestGolden_StreamHeaderWiderThanRows(t *testing.T) {
	testutil.AssertGolden(t, "common_header_wider_than_rows", goldenHeaderWiderThanRows().renderStream(t))
}

func TestGolden_TableInvalidUtf8(t *testing.T) {
	testutil.AssertGolden(t, "common_invalid_utf8", goldenInvalidUtf8().renderTable(t))
}

func TestGolden_StreamInvalidUtf8(t *testing.T) {
	testutil.AssertGolden(t, "common_invalid_utf8", goldenInvalidUtf8().renderStream(t))
}

func TestGolden_TableLongValue(t *testing.T) {
	testutil.AssertGolden(t, "common_long_value", goldenLongValue().renderTable(t))
}

func TestGolden_StreamLongValue(t *testing.T) {
	testutil.AssertGolden(t, "common_long_value", goldenLongValue().renderStream(t))
}

func TestGolden_TableNilInNumeric(t *testing.T) {
	testutil.AssertGolden(t, "common_nil_in_numeric", goldenNilInNumeric().renderTable(t))
}

func TestGolden_StreamNilInNumeric(t *testing.T) {
	testutil.AssertGolden(t, "common_nil_in_numeric", goldenNilInNumeric().renderStream(t))
}

func TestGolden_TableNoHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_no_header", goldenNoHeader().renderTable(t))
}

func TestGolden_StreamNoHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_no_header", goldenNoHeader().renderStream(t))
}

func TestGolden_TablePlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder", goldenPlaceholder().renderTable(t))
}

func TestGolden_StreamPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder", goldenPlaceholder().renderStream(t))
}

func TestGolden_TablePlaceholderTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_transformer", goldenPlaceholderTransformer().renderTable(t))
}

func TestGolden_StreamPlaceholderTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_transformer", goldenPlaceholderTransformer().renderStream(t))
}

func TestGolden_TablePointer(t *testing.T) {
	testutil.AssertGolden(t, "common_pointer", goldenPointer().renderTable(t))
}

func TestGolden_StreamPointer(t *testing.T) {
	testutil.AssertGolden(t, "common_pointer", goldenPointer().renderStream(t))
}

func TestGolden_TableQuoteComma(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_comma", goldenQuoteComma().renderTable(t))
}

func TestGolden_StreamQuoteComma(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_comma", goldenQuoteComma().renderStream(t))
}

func TestGolden_TableQuoteDoubleQuote(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_double_quote", goldenQuoteDoubleQuote().renderTable(t))
}

func TestGolden_StreamQuoteDoubleQuote(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_double_quote", goldenQuoteDoubleQuote().renderStream(t))
}

func TestGolden_TableQuoteMixed(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_mixed", goldenQuoteMixed().renderTable(t))
}

func TestGolden_StreamQuoteMixed(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_mixed", goldenQuoteMixed().renderStream(t))
}

func TestGolden_TableQuoteNewline(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_newline", goldenQuoteNewline().renderTable(t))
}

func TestGolden_StreamQuoteNewline(t *testing.T) {
	testutil.AssertGolden(t, "common_quote_newline", goldenQuoteNewline().renderStream(t))
}

func TestGolden_TableRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "common_ragged_rows", goldenRaggedRows().renderTable(t))
}

func TestGolden_StreamRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "common_ragged_rows", goldenRaggedRows().renderStream(t))
}

func TestGolden_TableSingleCell(t *testing.T) {
	testutil.AssertGolden(t, "common_single_cell", goldenSingleCell().renderTable(t))
}

func TestGolden_StreamSingleCell(t *testing.T) {
	testutil.AssertGolden(t, "common_single_cell", goldenSingleCell().renderStream(t))
}

func TestGolden_TableSlice(t *testing.T) {
	testutil.AssertGolden(t, "common_slice", goldenSlice().renderTable(t))
}

func TestGolden_StreamSlice(t *testing.T) {
	testutil.AssertGolden(t, "common_slice", goldenSlice().renderStream(t))
}

func TestGolden_TableSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "common_special_chars", goldenSpecialChars().renderTable(t))
}

func TestGolden_StreamSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "common_special_chars", goldenSpecialChars().renderStream(t))
}

func TestGolden_TableStringerError(t *testing.T) {
	testutil.AssertGolden(t, "common_stringer_error", goldenStringerError().renderTable(t))
}

func TestGolden_StreamStringerError(t *testing.T) {
	testutil.AssertGolden(t, "common_stringer_error", goldenStringerError().renderStream(t))
}

func TestGolden_TableTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer", goldenTransformer().renderTable(t))
}

func TestGolden_StreamTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer", goldenTransformer().renderStream(t))
}

func TestGolden_TableTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "common_type_float", goldenTypeFloat().renderTable(t))
}

func TestGolden_StreamTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "common_type_float", goldenTypeFloat().renderStream(t))
}

func TestGolden_TableTypeIndirect(t *testing.T) {
	testutil.AssertGolden(t, "common_type_indirect", goldenTypeIndirect().renderTable(t))
}

func TestGolden_StreamTypeIndirect(t *testing.T) {
	testutil.AssertGolden(t, "common_type_indirect", goldenTypeIndirect().renderStream(t))
}

func TestGolden_TableTypeNamed(t *testing.T) {
	testutil.AssertGolden(t, "common_type_named", goldenTypeNamed().renderTable(t))
}

func TestGolden_StreamTypeNamed(t *testing.T) {
	testutil.AssertGolden(t, "common_type_named", goldenTypeNamed().renderStream(t))
}

func TestGolden_TableTypedNil(t *testing.T) {
	testutil.AssertGolden(t, "common_typed_nil", goldenTypedNil().renderTable(t))
}

func TestGolden_StreamTypedNil(t *testing.T) {
	testutil.AssertGolden(t, "common_typed_nil", goldenTypedNil().renderStream(t))
}

func TestGolden_TableValueEqualsPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_value_equals_placeholder", goldenValueEqualsPlaceholder().renderTable(t))
}

func TestGolden_StreamValueEqualsPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_value_equals_placeholder", goldenValueEqualsPlaceholder().renderStream(t))
}

func TestGolden_TableWideNumber(t *testing.T) {
	testutil.AssertGolden(t, "common_wide_number", goldenWideNumber().renderTable(t))
}

func TestGolden_StreamWideNumber(t *testing.T) {
	testutil.AssertGolden(t, "common_wide_number", goldenWideNumber().renderStream(t))
}

func TestGolden_TableZeroWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_zero_width", goldenZeroWidth().renderTable(t))
}

func TestGolden_StreamZeroWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_zero_width", goldenZeroWidth().renderStream(t))
}

func TestGolden_StreamCSV(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDelimiter(','),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(200)},
		},
	}
	testutil.AssertGolden(t, "stream_csv", input.renderStream(t))
}

func TestGolden_StreamQuote(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDelimiter(','),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("comma"), table.String("a, b")},
			{table.String("newline"), table.String("a\nb")},
			{table.String("quote"), table.String(`say "hi"`)},
			{table.String("plain"), table.String("ok")},
		},
	}
	testutil.AssertGolden(t, "stream_quote", input.renderStream(t))
}

func TestGolden_StreamQuoteCRLF(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("crlf"), table.String("a\r\nb")},
			{table.String("cr"), table.String("a\rb")},
		},
	}
	testutil.AssertGolden(t, "stream_quote_crlf", input.renderStream(t))
}

func TestGolden_StreamQuoteTab(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("tab-value"), table.String("a\tb")},
			{table.String("plain"), table.String("ok")},
		},
	}
	testutil.AssertGolden(t, "stream_quote_tab", input.renderStream(t))
}

func TestGolden_StreamSingleRow(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
		},
	}
	testutil.AssertGolden(t, "stream_single_row", input.renderStream(t))
}

func TestGolden_StreamTypeInteger(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{
				"i", "i8", "i16", "i32", "i64",
				"u", "u8", "u16", "u32", "u64",
			}),
		},
		rows: [][]table.Value{
			{table.Int(int(-1)), table.Int8(int8(-2)), table.Int16(int16(-3)), table.Int32(int32(-4)), table.Int64(int64(-5)),
				table.Uint(uint(1)), table.Uint8(uint8(2)), table.Uint16(uint16(3)), table.Uint32(uint32(4)), table.Uint64(uint64(5))},
		},
	}
	testutil.AssertGolden(t, "common_type_integer", input.renderStream(t))
}

func TestGolden_StreamTypeMixed(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Label", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("text"), table.String("hello")},
			{table.String("number"), table.Int(42)},
			{table.String("nil"), table.Any(nil)},
			{table.String("neg"), table.Any(-7)},
		},
	}
	testutil.AssertGolden(t, "stream_type_mixed", input.renderStream(t))
}

func TestGolden_TableCSV(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDelimiter(','),
			WithHeader([]string{"Name", "Score", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100), table.String("good")},
			{table.String("bob"), table.Int(200), table.String("needs work")},
			{table.String("carol"), table.Int(300), table.String("excellent")},
		},
	}
	testutil.AssertGolden(t, "table_csv", input.renderTable(t))
}

func TestGolden_TableNoHeaderRagged(t *testing.T) {
	input := renderInput{
		rows: [][]table.Value{
			{table.String("a"), table.Int(1)},
			{table.String("b")},
		},
	}
	testutil.AssertGolden(t, "table_no_header_ragged", input.renderTable(t))
}

func TestGolden_TableQuoteCRLF(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("crlf"), table.String("line1\r\nline2")},
			{table.String("cr-only"), table.String("a\rb")},
			{table.String("lf-only"), table.String("a\nb")},
		},
	}
	testutil.AssertGolden(t, "table_quote_crlf", input.renderTable(t))
}

func TestGolden_TableQuoteTab(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("embedded-tab"), table.String("a\tb")},
			{table.String("no-tab"), table.String("plain")},
		},
	}
	testutil.AssertGolden(t, "table_quote_tab", input.renderTable(t))
}

func TestGolden_TableTypeInteger(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{
				"i", "i8", "i16", "i32", "i64",
				"u", "u8", "u16", "u32", "u64",
			}),
		},
		rows: [][]table.Value{
			{table.Int(int(-1)), table.Int8(int8(-2)), table.Int16(int16(-3)), table.Int32(int32(-4)), table.Int64(int64(-5)),
				table.Uint(uint(1)), table.Uint8(uint8(2)), table.Uint16(uint16(3)), table.Uint32(uint32(4)), table.Uint64(uint64(5))},
		},
	}
	testutil.AssertGolden(t, "common_type_integer", input.renderTable(t))
}

func TestGolden_TableTypeMixed(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Label", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("text"), table.String("hello")},
			{table.String("number"), table.Int(42)},
			{table.String("big-num"), table.Int(100000)},
			{table.String("empty"), table.Any(nil)},
			{table.String("neg"), table.Any(-7)},
		},
	}
	testutil.AssertGolden(t, "table_type_mixed", input.renderTable(t))
}

type renderInput struct {
	opts []Option
	rows [][]table.Value
}

func (o renderInput) renderTable(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	tb := NewTable(&buf, o.opts...)
	if err := tb.Render(o.rows); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (o renderInput) renderStream(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	s := NewStream(&buf, o.opts...)
	for i, row := range o.rows {
		if err := s.Render(row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func goldenAllPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.Any(nil), table.Any(nil), table.Any(nil)},
			{table.Any(nil), table.Any(nil), table.Any(nil)},
		},
	}
}

func goldenBandBlank() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "A", "B", "Total"}),
			WithFooter(func() [][]string {
				return [][]string{{"Total", ""}}
			}),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Int(1), table.Int(2), table.Int(3)},
			{table.String("y"), table.Any(nil), table.Int(5)},
		},
	}
}

func goldenBasic() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenCJK() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"日本語", "ASCII"}),
		},
		rows: [][]table.Value{
			{table.String("あいう"), table.String("abc")},
			{table.String("日本"), table.String("longer-text")},
			{table.String("テスト"), table.String("x")},
		},
	}
}

func goldenCRLFQuote() renderInput {
	return renderInput{
		opts: []Option{
			WithCRLF(),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("crlf"), table.String("a\r\nb")},
			{table.String("cr"), table.String("a\rb")},
		},
	}
}

func goldenControlChars() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("a\tb"), table.String("c\vd"), table.String("e\x00f")},
		},
	}
}

func goldenDelimiterPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithDelimiter(';'),
			WithPlaceholder(AllColumns(), "-"),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenDelimiterTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithDelimiter(';'),
			WithTransformer(Columns(1), func(table.Value) string {
				return `a;b"c`
			}),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenDelimiterUnicode() renderInput {
	return renderInput{
		opts: []Option{
			WithDelimiter('・'),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("alpha"), table.String("x・y")},
			{table.String("beta"), table.String("a,b")},
		},
	}
}

func goldenEmoji() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("\U0001F600"), table.String("\U0001F469\u200D\U0001F4BB"), table.String("e\u0301")},
		},
	}
}

func goldenEmptyHeaderLabel() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"", "B", ""}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y"), table.String("z")},
		},
	}
}

func goldenEmptyVsNil() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Kind", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("nil"), table.Any(nil)},
			{table.String("empty"), table.String("")},
			{table.String("space"), table.String(" ")},
			{table.String("text"), table.String("hello")},
		},
	}
}

func goldenFooter() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Score"}),
			WithFooter(func() [][]string {
				return [][]string{{"Total", "300"}}
			}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(200)},
		},
	}
}

func goldenFooterDelimiter() renderInput {
	return renderInput{
		opts: []Option{
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
			WithDelimiter(';'),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
		},
	}
}

func goldenFooterEmptyBody() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"x", "y"}}
			}),
		},
	}
}

func goldenFooterNoHeader() renderInput {
	return renderInput{
		opts: []Option{
			WithFooter(func() [][]string {
				return [][]string{{"Total", "300"}}
			}),
		},
	}
}

func goldenFooterTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithFooter(func() [][]string {
				return [][]string{{"t", "raw"}}
			}),
			WithTransformer(Columns(1), func(v table.Value) string {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T"
				}
				return ""
			}),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenHeaderOnly() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
	}
}

func goldenHeaderWiderThanRows() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C", "D", "E"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenInvalidUtf8() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("a\xffb"), table.String("\xfe"), table.String("ok")},
		},
	}
}

func goldenLongValue() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("s"), table.Int(1)},
			{table.Any(strings.Repeat("longvalue", 40)), table.Int(2)},
			{table.String("t"), table.Int(3)},
		},
	}
}

func goldenNilInNumeric() renderInput {
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"N", "V"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.Int(100)},
			{table.Int(2), table.Any(nil)},
			{table.Int(3), table.Any(-5)},
		},
	}
}

func goldenNoHeader() renderInput {
	return renderInput{
		rows: [][]table.Value{
			{table.String("a"), table.Int(1)},
			{table.String("b"), table.Int(2)},
		},
	}
}

func goldenPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("")},
			{table.Any(nil), table.String("y")},
		},
	}
}

func goldenPlaceholderTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "-"),
			WithTransformer(Columns(1), func(v table.Value) string {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T"
				}
				return ""
			}),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.String("p"), table.String("raw")},
		},
	}
}

func goldenPointer() renderInput {
	stringer := testutil.Stringer{
		Value: "y",
	}
	str := "alive"
	return renderInput{
		opts: []Option{
			WithHeader([]string{"a", "b"}),
		},
		rows: [][]table.Value{
			{table.Any(&str), table.Any(&stringer)},
		},
	}
}

func goldenQuoteComma() renderInput {
	return renderInput{
		opts: []Option{
			WithDelimiter(','),
			WithHeader([]string{"Name", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String("hello, world")},
			{table.String("bob"), table.String("no comma")},
		},
	}
}

func goldenQuoteDoubleQuote() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String(`say "hello"`)},
			{table.String("bob"), table.String("no quote")},
		},
	}
}

func goldenQuoteMixed() renderInput {
	return renderInput{
		opts: []Option{
			WithDelimiter(','),
			WithHeader([]string{"Name", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String("has, comma\nand newline")},
			{table.String("bob"), table.String(`"quoted"`)},
			{table.String("carol"), table.String("plain")},
			{table.String("dave"), table.String(" leading")},
			{table.String("erin"), table.String(`\.`)},
		},
	}
}

func goldenQuoteNewline() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String("line1\nline2")},
			{table.String("bob"), table.String("single")},
		},
	}
}

func goldenRaggedRows() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x")},
			{table.String("p"), table.String("q"), table.String("r")},
			{},
		},
	}
}

func goldenSingleCell() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"only"}),
		},
		rows: [][]table.Value{
			{table.String("v")},
		},
	}
}

func goldenSlice() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Type", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("[]int"), table.Any([]int{1, 2, 3})},
			{table.String("[]string"), table.Any([]string{"a", "b"})},
			{table.String("[]bool"), table.Any([]bool{true, false})},
		},
	}
}

func goldenSpecialChars() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Char", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("less-than"), table.String("<")},
			{table.String("greater-than"), table.String(">")},
			{table.String("double-quote"), table.String("\"")},
			{table.String("single-quote"), table.String("'")},
			{table.String("ampersand"), table.String("&")},
			{table.String("space"), table.String(" ")},
			{table.String("asterisk"), table.String("*")},
			{table.String("backslash"), table.String("\\")},
			{table.String("underscore"), table.String("_")},
			{table.String("pipe"), table.String("|")},
		},
	}
}

func goldenStringerError() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Stringer", "Error"}),
		},
		rows: [][]table.Value{
			{table.Any(testutil.Stringer{
				Value: "x",
			}), table.Any(testutil.Error{
				Value: "boom",
			})},
		},
	}
}

func goldenTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithTransformer(Columns(1), func(v table.Value) string {
				n, ok := v.AsAny().(int)
				if !ok {
					return ""
				}
				if n >= 100 {
					return "high"
				}
				return ""
			}),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenTypeFloat() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"f32", "f64"}),
		},
		rows: [][]table.Value{
			{table.Float32(float32(3.14)), table.Float64(float64(2.71828))},
		},
	}
}

func goldenTypeIndirect() renderInput {
	stringer := &testutil.PtrStringer{
		Value: "from Stringer",
	}
	err := &testutil.PtrError{
		Value: "from error",
	}
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Stringer", "Error"}),
		},
		rows: [][]table.Value{
			{table.Any(&stringer), table.Any(&err)},
		},
	}
}

func goldenTypeNamed() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"bool", "uint", "float32", "float64", "uintptr", "complex"}),
		},
		rows: [][]table.Value{
			{table.Any(flag(true)), table.Any(size(7)), table.Any(ratio(1.5)), table.Any(amount(2.25)), table.Uintptr(uintptr(42)), table.Any(complex(1, 2))},
		},
	}
}

func goldenTypedNil() renderInput {
	var nilStringer *testutil.PtrStringer
	var nilError *testutil.PtrError
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "<nil>"),
			WithHeader([]string{"Stringer", "Error"}),
		},
		rows: [][]table.Value{
			{table.Any(nilStringer), table.Any(nilError)},
		},
	}
}

func goldenValueEqualsPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithPlaceholder(AllColumns(), "N/A"),
		},
		rows: [][]table.Value{
			{table.String("N/A"), table.String("")},
			{table.String("x"), table.String("N/A")},
		},
	}
}

func goldenWideNumber() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"N", "V"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.Int(1)},
			{table.Int(2), table.Int(1000000)},
			{table.Int(3), table.Any(-99)},
		},
	}
}

func goldenZeroWidth() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("a\u200Bb"), table.String("\uFEFF"), table.String("x\u200Dy")},
		},
	}
}
