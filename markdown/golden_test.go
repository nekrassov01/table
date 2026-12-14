package markdown

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nekrassov01/table"
	"github.com/nekrassov01/table/internal/param"
	"github.com/nekrassov01/table/internal/testutil"
)

func TestGolden_TableAlignCenter(t *testing.T) {
	testutil.AssertGolden(t, "table_align_center", goldenAlignCenter().renderTable(t))
}

func TestGolden_StreamAlignCenter(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_center", goldenAlignCenter().renderStream(t))
}

func TestGolden_TableAlignColspan(t *testing.T) {
	testutil.AssertGolden(t, "table_align_colspan", goldenAlignColspan().renderTable(t))
}

func TestGolden_StreamAlignColspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_colspan", goldenAlignColspan().renderStream(t))
}

func TestGolden_TableAlignLeft(t *testing.T) {
	testutil.AssertGolden(t, "table_align_left", goldenAlignLeft().renderTable(t))
}

func TestGolden_StreamAlignLeft(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_left", goldenAlignLeft().renderStream(t))
}

func TestGolden_TableAlignMixed(t *testing.T) {
	testutil.AssertGolden(t, "table_align_mixed", goldenAlignMixed().renderTable(t))
}

func TestGolden_StreamAlignMixed(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_mixed", goldenAlignMixed().renderStream(t))
}

func TestGolden_TableAlignRight(t *testing.T) {
	testutil.AssertGolden(t, "table_align_right", goldenAlignRight().renderTable(t))
}

func TestGolden_StreamAlignRight(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_right", goldenAlignRight().renderStream(t))
}

func TestGolden_TableAlignTransformer(t *testing.T) {
	testutil.AssertGolden(t, "table_align_transformer", goldenAlignTransformer().renderTable(t))
}

func TestGolden_StreamAlignTransformer(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_transformer", goldenAlignTransformer().renderStream(t))
}

func TestGolden_TableAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_all_placeholder", goldenAllPlaceholder().renderTable(t))
}

func TestGolden_StreamAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_all_placeholder", goldenAllPlaceholder().renderStream(t))
}

func TestGolden_TableAutolink(t *testing.T) {
	testutil.AssertGolden(t, "table_autolink", goldenAutolink().renderTable(t))
}

func TestGolden_StreamAutolink(t *testing.T) {
	testutil.AssertGolden(t, "stream_autolink", goldenAutolink().renderStream(t))
}

func TestGolden_TableBasic(t *testing.T) {
	testutil.AssertGolden(t, "table_basic", goldenBasic().renderTable(t))
}

func TestGolden_StreamBasic(t *testing.T) {
	testutil.AssertGolden(t, "stream_basic", goldenBasic().renderStream(t))
}

func TestGolden_TableBold(t *testing.T) {
	testutil.AssertGolden(t, "table_bold", goldenBold().renderTable(t))
}

func TestGolden_StreamBold(t *testing.T) {
	testutil.AssertGolden(t, "stream_bold", goldenBold().renderStream(t))
}

func TestGolden_TableCJK(t *testing.T) {
	testutil.AssertGolden(t, "table_cjk", goldenCJK().renderTable(t))
}

func TestGolden_StreamCJK(t *testing.T) {
	testutil.AssertGolden(t, "stream_cjk", goldenCJK().renderStream(t))
}

func TestGolden_TableCode(t *testing.T) {
	testutil.AssertGolden(t, "table_code", goldenCode().renderTable(t))
}

func TestGolden_StreamCode(t *testing.T) {
	testutil.AssertGolden(t, "stream_code", goldenCode().renderStream(t))
}

func TestGolden_TableCodeSpanEdges(t *testing.T) {
	testutil.AssertGolden(t, "table_code_span_edges", goldenCodeSpanEdges().renderTable(t))
}

func TestGolden_StreamCodeSpanEdges(t *testing.T) {
	testutil.AssertGolden(t, "stream_code_span_edges", goldenCodeSpanEdges().renderStream(t))
}

func TestGolden_TableColor(t *testing.T) {
	testutil.AssertGolden(t, "table_color", goldenColor().renderTable(t))
}

func TestGolden_StreamColor(t *testing.T) {
	testutil.AssertGolden(t, "stream_color", goldenColor().renderStream(t))
}

func TestGolden_TableColorAlign(t *testing.T) {
	testutil.AssertGolden(t, "table_color_align", goldenColorAlign().renderTable(t))
}

func TestGolden_StreamColorAlign(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_align", goldenColorAlign().renderStream(t))
}

func TestGolden_TableColorAttrEscape(t *testing.T) {
	testutil.AssertGolden(t, "table_color_attr_escape", goldenColorAttrEscape().renderTable(t))
}

func TestGolden_StreamColorAttrEscape(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_attr_escape", goldenColorAttrEscape().renderStream(t))
}

func TestGolden_TableColorBg(t *testing.T) {
	testutil.AssertGolden(t, "table_color_bg", goldenColorBg().renderTable(t))
}

func TestGolden_StreamColorBg(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_bg", goldenColorBg().renderStream(t))
}

func TestGolden_TableColorCode(t *testing.T) {
	testutil.AssertGolden(t, "table_color_code", goldenColorCode().renderTable(t))
}

func TestGolden_StreamColorCode(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_code", goldenColorCode().renderStream(t))
}

func TestGolden_TableColorEscape(t *testing.T) {
	testutil.AssertGolden(t, "table_color_escape", goldenColorEscape().renderTable(t))
}

func TestGolden_StreamColorEscape(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_escape", goldenColorEscape().renderStream(t))
}

func TestGolden_TableColorFgBg(t *testing.T) {
	testutil.AssertGolden(t, "table_color_fg_bg", goldenColorFgBg().renderTable(t))
}

func TestGolden_StreamColorFgBg(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_fg_bg", goldenColorFgBg().renderStream(t))
}

func TestGolden_TableColorNil(t *testing.T) {
	testutil.AssertGolden(t, "table_color_nil", goldenColorNil().renderTable(t))
}

func TestGolden_StreamColorNil(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_nil", goldenColorNil().renderStream(t))
}

func TestGolden_TableColorPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_color_placeholder", goldenColorPlaceholder().renderTable(t))
}

func TestGolden_StreamColorPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_placeholder", goldenColorPlaceholder().renderStream(t))
}

func TestGolden_TableColorRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_color_rowspan", goldenColorRowspan().renderTable(t))
}

func TestGolden_StreamColorRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_rowspan", goldenColorRowspan().renderStream(t))
}

func TestGolden_TableColorScope(t *testing.T) {
	testutil.AssertGolden(t, "table_color_scope", goldenColorScope().renderTable(t))
}

func TestGolden_StreamColorScope(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_scope", goldenColorScope().renderStream(t))
}

func TestGolden_TableColspan(t *testing.T) {
	testutil.AssertGolden(t, "table_colspan", goldenColspan().renderTable(t))
}

func TestGolden_StreamColspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_colspan", goldenColspan().renderStream(t))
}

func TestGolden_TableColspanColor(t *testing.T) {
	testutil.AssertGolden(t, "table_colspan_color", goldenColspanColor().renderTable(t))
}

func TestGolden_StreamColspanColor(t *testing.T) {
	testutil.AssertGolden(t, "stream_colspan_color", goldenColspanColor().renderStream(t))
}

func TestGolden_TableColspanDecoration(t *testing.T) {
	testutil.AssertGolden(t, "table_colspan_decoration", goldenColspanDecoration().renderTable(t))
}

func TestGolden_StreamColspanDecoration(t *testing.T) {
	testutil.AssertGolden(t, "stream_colspan_decoration", goldenColspanDecoration().renderStream(t))
}

func TestGolden_TableColspanEdges(t *testing.T) {
	testutil.AssertGolden(t, "table_colspan_edges", goldenColspanEdges().renderTable(t))
}

func TestGolden_StreamColspanEdges(t *testing.T) {
	testutil.AssertGolden(t, "stream_colspan_edges", goldenColspanEdges().renderStream(t))
}

func TestGolden_TableColspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "table_colspan_transformer", goldenColspanTransformer().renderTable(t))
}

func TestGolden_StreamColspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "stream_colspan_transformer", goldenColspanTransformer().renderStream(t))
}

func TestGolden_TableControlChars(t *testing.T) {
	testutil.AssertGolden(t, "table_control_chars", goldenControlChars().renderTable(t))
}

func TestGolden_StreamControlChars(t *testing.T) {
	testutil.AssertGolden(t, "stream_control_chars", goldenControlChars().renderStream(t))
}

func TestGolden_TableDecoAlign(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_align", goldenDecoAlign().renderTable(t))
}

func TestGolden_StreamDecoAlign(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_align", goldenDecoAlign().renderStream(t))
}

func TestGolden_TableDecoColorRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_color_rowspan", goldenDecoColorRowspan().renderTable(t))
}

func TestGolden_StreamDecoColorRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_color_rowspan", goldenDecoColorRowspan().renderStream(t))
}

func TestGolden_TableDecoEscape(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_escape", goldenDecoEscape().renderTable(t))
}

func TestGolden_StreamDecoEscape(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_escape", goldenDecoEscape().renderStream(t))
}

func TestGolden_TableDecoMultiCol(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_multi_col", goldenDecoMultiCol().renderTable(t))
}

func TestGolden_StreamDecoMultiCol(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_multi_col", goldenDecoMultiCol().renderStream(t))
}

func TestGolden_TableDecoRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_rowspan", goldenDecoRowspan().renderTable(t))
}

func TestGolden_StreamDecoRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_rowspan", goldenDecoRowspan().renderStream(t))
}

func TestGolden_TableDecoShortRow(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_short_row", goldenDecoShortRow().renderTable(t))
}

func TestGolden_StreamDecoShortRow(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_short_row", goldenDecoShortRow().renderStream(t))
}

func TestGolden_TableEmoji(t *testing.T) {
	testutil.AssertGolden(t, "table_emoji", goldenEmoji().renderTable(t))
}

func TestGolden_StreamEmoji(t *testing.T) {
	testutil.AssertGolden(t, "stream_emoji", goldenEmoji().renderStream(t))
}

func TestGolden_TableEmptyHeaderLabel(t *testing.T) {
	testutil.AssertGolden(t, "table_empty_header_label", goldenEmptyHeaderLabel().renderTable(t))
}

func TestGolden_StreamEmptyHeaderLabel(t *testing.T) {
	testutil.AssertGolden(t, "stream_empty_header_label", goldenEmptyHeaderLabel().renderStream(t))
}

func TestGolden_TableEmptyVsNil(t *testing.T) {
	testutil.AssertGolden(t, "table_empty_vs_nil", goldenEmptyVsNil().renderTable(t))
}

func TestGolden_StreamEmptyVsNil(t *testing.T) {
	testutil.AssertGolden(t, "stream_empty_vs_nil", goldenEmptyVsNil().renderStream(t))
}

func TestGolden_TableEscapeCRLF(t *testing.T) {
	testutil.AssertGolden(t, "table_escape_crlf", goldenEscapeCRLF().renderTable(t))
}

func TestGolden_StreamEscapeCRLF(t *testing.T) {
	testutil.AssertGolden(t, "stream_escape_crlf", goldenEscapeCRLF().renderStream(t))
}

func TestGolden_TableEscapeSpace(t *testing.T) {
	testutil.AssertGolden(t, "table_escape_space", goldenEscapeSpace().renderTable(t))
}

func TestGolden_StreamEscapeSpace(t *testing.T) {
	testutil.AssertGolden(t, "stream_escape_space", goldenEscapeSpace().renderStream(t))
}

func TestGolden_TableHeaderOnly(t *testing.T) {
	testutil.AssertGolden(t, "table_header_only", goldenHeaderOnly().renderTable(t))
}

func TestGolden_StreamHeaderOnly(t *testing.T) {
	testutil.AssertGolden(t, "stream_header_only", goldenHeaderOnly().renderStream(t))
}

func TestGolden_TableHeaderWiderThanRows(t *testing.T) {
	testutil.AssertGolden(t, "table_header_wider_than_rows", goldenHeaderWiderThanRows().renderTable(t))
}

func TestGolden_StreamHeaderWiderThanRows(t *testing.T) {
	testutil.AssertGolden(t, "stream_header_wider_than_rows", goldenHeaderWiderThanRows().renderStream(t))
}

func TestGolden_TableInvalidUtf8(t *testing.T) {
	testutil.AssertGolden(t, "table_invalid_utf8", goldenInvalidUtf8().renderTable(t))
}

func TestGolden_StreamInvalidUtf8(t *testing.T) {
	testutil.AssertGolden(t, "stream_invalid_utf8", goldenInvalidUtf8().renderStream(t))
}

func TestGolden_TableItalic(t *testing.T) {
	testutil.AssertGolden(t, "table_italic", goldenItalic().renderTable(t))
}

func TestGolden_StreamItalic(t *testing.T) {
	testutil.AssertGolden(t, "stream_italic", goldenItalic().renderStream(t))
}

func TestGolden_TableLongValue(t *testing.T) {
	testutil.AssertGolden(t, "table_long_value", goldenLongValue().renderTable(t))
}

func TestGolden_StreamLongValue(t *testing.T) {
	testutil.AssertGolden(t, "stream_long_value", goldenLongValue().renderStream(t))
}

func TestGolden_TableNilInNumeric(t *testing.T) {
	testutil.AssertGolden(t, "table_nil_in_numeric", goldenNilInNumeric().renderTable(t))
}

func TestGolden_StreamNilInNumeric(t *testing.T) {
	testutil.AssertGolden(t, "stream_nil_in_numeric", goldenNilInNumeric().renderStream(t))
}

func TestGolden_TablePlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_placeholder", goldenPlaceholder().renderTable(t))
}

func TestGolden_StreamPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_placeholder", goldenPlaceholder().renderStream(t))
}

func TestGolden_TablePlaceholderColspan(t *testing.T) {
	testutil.AssertGolden(t, "table_placeholder_colspan", goldenPlaceholderColspan().renderTable(t))
}

func TestGolden_StreamPlaceholderColspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_placeholder_colspan", goldenPlaceholderColspan().renderStream(t))
}

func TestGolden_TablePlaceholderTransformer(t *testing.T) {
	testutil.AssertGolden(t, "table_placeholder_transformer", goldenPlaceholderTransformer().renderTable(t))
}

func TestGolden_StreamPlaceholderTransformer(t *testing.T) {
	testutil.AssertGolden(t, "stream_placeholder_transformer", goldenPlaceholderTransformer().renderStream(t))
}

func TestGolden_TablePointer(t *testing.T) {
	testutil.AssertGolden(t, "table_pointer", goldenPointer().renderTable(t))
}

func TestGolden_StreamPointer(t *testing.T) {
	testutil.AssertGolden(t, "stream_pointer", goldenPointer().renderStream(t))
}

func TestGolden_TablePreformatted(t *testing.T) {
	testutil.AssertGolden(t, "table_preformatted", goldenPreformatted().renderTable(t))
}

func TestGolden_StreamPreformatted(t *testing.T) {
	testutil.AssertGolden(t, "stream_preformatted", goldenPreformatted().renderStream(t))
}

func TestGolden_TableRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "table_ragged_rows", goldenRaggedRows().renderTable(t))
}

func TestGolden_StreamRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "stream_ragged_rows", goldenRaggedRows().renderStream(t))
}

func TestGolden_TableRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan", goldenRowspan().renderTable(t))
}

func TestGolden_StreamRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan", goldenRowspan().renderStream(t))
}

func TestGolden_TableRowspanAlign(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_align", goldenRowspanAlign().renderTable(t))
}

func TestGolden_StreamRowspanAlign(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_align", goldenRowspanAlign().renderStream(t))
}

func TestGolden_TableRowspanAlignPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_align_placeholder", goldenRowspanAlignPlaceholder().renderTable(t))
}

func TestGolden_StreamRowspanAlignPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_align_placeholder", goldenRowspanAlignPlaceholder().renderStream(t))
}

func TestGolden_TableRowspanColspanEdge(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_colspan_edge", goldenRowspanColspanEdge().renderTable(t))
}

func TestGolden_StreamRowspanColspanEdge(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_colspan_edge", goldenRowspanColspanEdge().renderStream(t))
}

func TestGolden_TableRowspanEscape(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_escape", goldenRowspanEscape().renderTable(t))
}

func TestGolden_StreamRowspanEscape(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_escape", goldenRowspanEscape().renderStream(t))
}

func TestGolden_TableRowspanMissingKinds(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_missing_kinds", goldenRowspanMissingKinds().renderTable(t))
}

func TestGolden_StreamRowspanMissingKinds(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_missing_kinds", goldenRowspanMissingKinds().renderStream(t))
}

func TestGolden_TableRowspanPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_placeholder", goldenRowspanPlaceholder().renderTable(t))
}

func TestGolden_StreamRowspanPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_placeholder", goldenRowspanPlaceholder().renderStream(t))
}

func TestGolden_TableRowspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_transformer", goldenRowspanTransformer().renderTable(t))
}

func TestGolden_StreamRowspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_transformer", goldenRowspanTransformer().renderStream(t))
}

func TestGolden_TableSingleCell(t *testing.T) {
	testutil.AssertGolden(t, "table_single_cell", goldenSingleCell().renderTable(t))
}

func TestGolden_StreamSingleCell(t *testing.T) {
	testutil.AssertGolden(t, "stream_single_cell", goldenSingleCell().renderStream(t))
}

func TestGolden_TableSlice(t *testing.T) {
	testutil.AssertGolden(t, "table_slice", goldenSlice().renderTable(t))
}

func TestGolden_StreamSlice(t *testing.T) {
	testutil.AssertGolden(t, "stream_slice", goldenSlice().renderStream(t))
}

func TestGolden_TableSpanLimit(t *testing.T) {
	testutil.AssertGolden(t, "table_span_limit", goldenSpanLimit().renderTable(t))
}

func TestGolden_StreamSpanLimit(t *testing.T) {
	testutil.AssertGolden(t, "stream_span_limit", goldenSpanLimit().renderStream(t))
}

func TestGolden_TableSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "table_special_chars", goldenSpecialChars().renderTable(t))
}

func TestGolden_StreamSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "stream_special_chars", goldenSpecialChars().renderStream(t))
}

func TestGolden_TableStrikethrough(t *testing.T) {
	testutil.AssertGolden(t, "table_strikethrough", goldenStrikethrough().renderTable(t))
}

func TestGolden_StreamStrikethrough(t *testing.T) {
	testutil.AssertGolden(t, "stream_strikethrough", goldenStrikethrough().renderStream(t))
}

func TestGolden_TableStringerError(t *testing.T) {
	testutil.AssertGolden(t, "table_stringer_error", goldenStringerError().renderTable(t))
}

func TestGolden_StreamStringerError(t *testing.T) {
	testutil.AssertGolden(t, "stream_stringer_error", goldenStringerError().renderStream(t))
}

func TestGolden_TableTransformer(t *testing.T) {
	testutil.AssertGolden(t, "table_transformer", goldenTransformer().renderTable(t))
}

func TestGolden_StreamTransformer(t *testing.T) {
	testutil.AssertGolden(t, "stream_transformer", goldenTransformer().renderStream(t))
}

func TestGolden_TableTransformerColumnOverride(t *testing.T) {
	testutil.AssertGolden(t, "table_transformer_column_override", goldenTransformerColumnOverride().renderTable(t))
}

func TestGolden_StreamTransformerColumnOverride(t *testing.T) {
	testutil.AssertGolden(t, "stream_transformer_column_override", goldenTransformerColumnOverride().renderStream(t))
}

func TestGolden_TableTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "table_type_float", goldenTypeFloat().renderTable(t))
}

func TestGolden_StreamTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "stream_type_float", goldenTypeFloat().renderStream(t))
}

func TestGolden_TableTypedNil(t *testing.T) {
	testutil.AssertGolden(t, "table_typed_nil", goldenTypedNil().renderTable(t))
}

func TestGolden_StreamTypedNil(t *testing.T) {
	testutil.AssertGolden(t, "stream_typed_nil", goldenTypedNil().renderStream(t))
}

func TestGolden_TableUnderline(t *testing.T) {
	testutil.AssertGolden(t, "table_underline", goldenUnderline().renderTable(t))
}

func TestGolden_StreamUnderline(t *testing.T) {
	testutil.AssertGolden(t, "stream_underline", goldenUnderline().renderStream(t))
}

func TestGolden_TableValueEqualsPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_value_equals_placeholder", goldenValueEqualsPlaceholder().renderTable(t))
}

func TestGolden_StreamValueEqualsPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_value_equals_placeholder", goldenValueEqualsPlaceholder().renderStream(t))
}

func TestGolden_TableValueEqualsPlaceholderColor(t *testing.T) {
	testutil.AssertGolden(t, "table_value_equals_placeholder_color", goldenValueEqualsPlaceholderColor().renderTable(t))
}

func TestGolden_StreamValueEqualsPlaceholderColor(t *testing.T) {
	testutil.AssertGolden(t, "stream_value_equals_placeholder_color", goldenValueEqualsPlaceholderColor().renderStream(t))
}

func TestGolden_TableWideNumber(t *testing.T) {
	testutil.AssertGolden(t, "table_wide_number", goldenWideNumber().renderTable(t))
}

func TestGolden_StreamWideNumber(t *testing.T) {
	testutil.AssertGolden(t, "stream_wide_number", goldenWideNumber().renderStream(t))
}

func TestGolden_TableZeroWidth(t *testing.T) {
	testutil.AssertGolden(t, "table_zero_width", goldenZeroWidth().renderTable(t))
}

func TestGolden_StreamZeroWidth(t *testing.T) {
	testutil.AssertGolden(t, "stream_zero_width", goldenZeroWidth().renderStream(t))
}

func TestGolden_StreamAlign(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithAlign(Columns(0), AlignRight),
			WithAlign(Columns(1), AlignCenter),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
	testutil.AssertGolden(t, "stream_align", input.renderStream(t))
}

func TestGolden_StreamDecoColorAlign(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationItalic),
			WithColor(ScopeBody, Columns(1), ColorFgGreen),
			WithAlign(Columns(1), AlignCenter),
			WithHeader([]string{"Key", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("important")},
			{table.String("b"), table.String("optional")},
		},
	}
	testutil.AssertGolden(t, "stream_deco_color_align", input.renderStream(t))
}

func TestGolden_StreamDecoNil(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationBold),
			WithPlaceholder(AllColumns(), "-"),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Any(nil)},
			{table.String("b"), table.String("ok")},
		},
	}
	testutil.AssertGolden(t, "stream_deco_nil", input.renderStream(t))
}

func TestGolden_StreamDecoSlice(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithHeader([]string{"Type", "Values"}),
		},
		rows: [][]table.Value{
			{table.String("ints"), table.Any([]int{1, 2, 3})},
			{table.String("mixed"), table.Any([]string{"a", "", "c"})},
		},
	}
	testutil.AssertGolden(t, "stream_deco_slice", input.renderStream(t))
}

func TestGolden_StreamEscape(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("pipe"), table.String("a|b")},
			{table.String("newline"), table.String("a\nb")},
			{table.String("a|b"), table.String("*c* & <d>")},
		},
	}
	testutil.AssertGolden(t, "stream_escape", input.renderStream(t))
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
	testutil.AssertGolden(t, "stream_type_integer", input.renderStream(t))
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

func TestGolden_TableDecoColorAlign(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationItalic),
			WithColor(ScopeBody, Columns(1), ColorFgMagenta),
			WithAlign(Columns(1), AlignCenter),
			WithHeader([]string{"Key", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("important")},
			{table.String("b"), table.String("optional")},
		},
	}
	testutil.AssertGolden(t, "table_deco_color_align", input.renderTable(t))
}

func TestGolden_TableDecoNil(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Any(nil)},
			{table.String("b"), table.String("")},
			{table.String("c"), table.String("ok")},
		},
	}
	testutil.AssertGolden(t, "table_deco_nil", input.renderTable(t))
}

func TestGolden_TableDecoSlice(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithHeader([]string{"Type", "Values"}),
		},
		rows: [][]table.Value{
			{table.String("ints"), table.Any([]int{1, 2, 3})},
			{table.String("strings"), table.Any([]string{"a", "b"})},
			{table.String("empty-elem"), table.Any([]string{"x", "", "z"})},
		},
	}
	testutil.AssertGolden(t, "table_deco_slice", input.renderTable(t))
}

func TestGolden_TableEscape(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("pipe"), table.String("a|b")},
			{table.String("backslash"), table.String("a\\b")},
			{table.String("newline"), table.String("a\nb")},
			{table.String("combined"), table.String("a|b\nc\\d")},
			{table.String("a|b"), table.String("*c* & <d>")},
		},
	}
	testutil.AssertGolden(t, "table_escape", input.renderTable(t))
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
	testutil.AssertGolden(t, "table_type_integer", input.renderTable(t))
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

func goldenAlignCenter() renderInput {
	return renderInput{
		opts: []Option{
			WithAlign(Columns(1), AlignCenter),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenAlignColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(Columns(0, 1, 2)),
			WithAlign(Columns(1), AlignRight),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenAlignLeft() renderInput {
	return renderInput{
		opts: []Option{
			WithAlign(Columns(1), AlignLeft),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenAlignMixed() renderInput {
	return renderInput{
		opts: []Option{
			WithAlign(Columns(0), AlignRight),
			WithAlign(Columns(1), AlignCenter),
			WithAlign(Columns(2), AlignLeft),
			WithHeader([]string{"Right", "Center", "Left"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("b"), table.String("c")},
			{table.String("longer"), table.String("y"), table.String("x")},
		},
	}
}

func goldenAlignRight() renderInput {
	return renderInput{
		opts: []Option{
			WithAlign(Columns(1), AlignRight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenAlignTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithAlign(Columns(1), AlignCenter),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("q")},
		},
	}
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

func goldenAutolink() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Kind", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("www"), table.String("www.commonmark.org")},
			{table.String("https"), table.String("https://example.com/path")},
			{table.String("email"), table.String("foo@bar.baz")},
			{table.String("mailto"), table.String("mailto:foo@bar.baz")},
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

func goldenBold() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(0), DecorationBold),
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

func goldenCode() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithHeader([]string{"Name", "ID"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String("id-001")},
			{table.String("bob"), table.String("id-002")},
		},
	}
}

func goldenCodeSpanEdges() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Case", "Value"}),
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
		},
		rows: [][]table.Value{
			{table.String("backslash"), table.String(`a\b`)},
			{table.String("one backtick"), table.String("a`b")},
			{table.String("two backticks"), table.String("a``b")},
			{table.String("leading backtick"), table.String("`x")},
			{table.String("trailing backtick"), table.String("x`")},
			{table.String("only backtick"), table.String("`")},
			{table.String("pipe"), table.String(`a|b`)},
			{table.String("backslash then pipe"), table.String(`a\|b`)},
			{table.String("padded spaces"), table.String(" x ")},
			{table.String("edge line breaks"), table.String("\nx\n")},
			{table.String("crlf"), table.String("a\r\nb")},
			{table.String("only spaces"), table.String("   ")},
		},
	}
}

func goldenColor() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.String("hello")},
			{table.String("bar"), table.String("world")},
		},
	}
}

func goldenColorAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithAlign(Columns(1), AlignRight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenColorAttrEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A"}),
			WithColor(ScopeBody, Columns(0), NewColor(`red" onmouseover="alert(1)`, `blue&x|y`)),
		},
		rows: [][]table.Value{
			{table.String("x")},
		},
	}
}

func goldenColorBg() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), NewColor("", "red")),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.String("hello")},
			{table.String("bar"), table.String("world")},
		},
	}
}

func goldenColorCode() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithHeader([]string{"Type", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("text"), table.String("hello")},
			{table.String("slice"), table.Any([]int{1, 2, 3})},
		},
	}
}

func goldenColorEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("space"), table.String("a b")},
			{table.String("pipe"), table.String("a|b")},
		},
	}
}

func goldenColorFgBg() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), NewColor("red", "blue")),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.String("hello")},
			{table.String("bar"), table.String("world")},
		},
	}
}

func goldenColorNil() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Any(nil)},
			{table.String("b"), table.String("")},
			{table.String("c"), table.String("ok")},
		},
	}
}

func goldenColorPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgCyan),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Any(nil)},
			{table.String("b"), table.String("ok")},
		},
	}
}

func goldenColorRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgBlue),
			WithRowspan(Columns(0)),
			WithHeader([]string{"Group", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("x")},
			{table.String("A"), table.String("y")},
			{table.String("B"), table.String("z")},
		},
	}
}

func goldenColorScope() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Value"}),
			WithColor(ScopeHeader, Columns(0), ColorFgRed),
			WithColor(ScopeBody, Columns(1), ColorFgBlue),
			WithDecoration(ScopeHeader|ScopeBody, Columns(1), DecorationBold),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(Columns(0, 1, 2)),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenColspanColor() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(Columns(0, 1, 2)),
			WithColor(ScopeHeader|ScopeBody, Columns(1), ColorFgRed),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenColspanDecoration() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(Columns(0, 1, 2)),
			WithDecoration(ScopeHeader|ScopeBody, Columns(1), DecorationBold),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenColspanEdges() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C", "D"}),
			WithColspan(Columns(0, 1)),
			WithColspan(Columns(2, 3)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("r"), table.String("r")},
		},
	}
}

func goldenColspanTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(Columns(0, 1, 2)),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "x", ColorFgRed, nil
				}
				return "", nil, nil
			}),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw"), table.String("y")},
			{table.String("p"), table.String("raw"), table.String("z")},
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

func goldenDecoAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationBold),
			WithAlign(Columns(1), AlignRight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenDecoColorRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationBold),
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithRowspan(Columns(0)),
			WithHeader([]string{"Group", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("x")},
			{table.String("A"), table.String("y")},
			{table.String("B"), table.String("z")},
		},
	}
}

func goldenDecoEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("pipe"), table.String("a|b")},
			{table.String("newline"), table.String("line1\nline2")},
			{table.String("space"), table.String("a b")},
		},
	}
}

func goldenDecoMultiCol() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(0), DecorationCode),
			WithDecoration(ScopeBody, Columns(2), DecorationBold),
			WithHeader([]string{"ID", "Name", "Status"}),
		},
		rows: [][]table.Value{
			{table.String("id-1"), table.String("alice"), table.String("active")},
			{table.String("id-2"), table.String("bob"), table.String("inactive")},
		},
	}
}

func goldenDecoRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(0), DecorationBold),
			WithRowspan(Columns(0)),
			WithHeader([]string{"Group", "Item"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("x")},
			{table.String("A"), table.String("y")},
			{table.String("B"), table.String("z")},
		},
	}
}

func goldenDecoShortRow() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithPlaceholder(AllColumns(), "-"),
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("full"), table.String("ok")},
			{table.String("short")},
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

func goldenEscapeCRLF() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("crlf"), table.String("a\r\nb")},
			{table.String("cr"), table.String("a\rb")},
			{table.String("lf"), table.String("a\nb")},
		},
	}
}

func goldenEscapeSpace() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Key", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("interior"), table.String("a b")},
			{table.String("run"), table.String("a  b")},
			{table.String("lead"), table.String("  a")},
			{table.String("trail"), table.String("a ")},
			{table.String("json"), table.String("{\n  \"k\": 1\n}")},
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

func goldenItalic() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationItalic),
			WithHeader([]string{"Key", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("important")},
			{table.String("b"), table.String("optional")},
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

func goldenPlaceholderColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "-"),
			WithColspan(Columns(0, 1, 2)),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil), table.Any(nil)},
			{table.Any(nil), table.Any(nil), table.String("q")},
		},
	}
}

func goldenPlaceholderTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "-"),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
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

func goldenPreformatted() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithDecoration(ScopeBody, Columns(1), DecorationPreformatted),
			WithHeader([]string{"Name", "Content"}),
		},
		rows: [][]table.Value{
			{table.String("alpha"), table.String("first\nsecond")},
			{table.String("beta"), table.String("  <value>")},
			{table.String("gamma"), table.String("{\n  \"k\": 1\n}")},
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

func goldenRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithRowspan(Columns(0)),
			WithHeader([]string{"Group", "Item"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("x")},
			{table.String("A"), table.String("y")},
			{table.String("B"), table.String("z")},
		},
	}
}

func goldenRowspanAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithRowspan(Columns(0)),
			WithAlign(Columns(1), AlignRight),
			WithHeader([]string{"Group", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.Int(100)},
			{table.String("A"), table.Int(200)},
			{table.String("B"), table.Int(300)},
		},
	}
}

func goldenRowspanAlignPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithRowspan(Columns(0)),
			WithAlign(Columns(1), AlignCenter),
			WithPlaceholder(AllColumns(), "-"),
			WithHeader([]string{"Group", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.Int(100)},
			{table.String("A"), table.Any(nil)},
			{table.String("B"), table.Int(200)},
		},
	}
}

func goldenRowspanColspanEdge() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
			WithRowspan(Columns(0)),
			WithColspan(Columns(1, 2)),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("x"), table.String("x")},
			{table.String("g"), table.String("y"), table.String("y")},
			{table.String("h"), table.String("z"), table.String("w")},
		},
	}
}

func goldenRowspanEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithRowspan(Columns(0)),
			WithHeader([]string{"Group", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("a|b"), table.String("x")},
			{table.String("a|b"), table.String("y")},
			{table.String("c\\d"), table.String("z")},
		},
	}
}

func goldenRowspanMissingKinds() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithRowspan(Columns(1)),
			WithPlaceholder(AllColumns(), "X"),
		},
		rows: [][]table.Value{
			{table.Int(1), table.String("X")},
			{table.Int(2)},
			{table.Int(3), table.Any(nil)},
		},
	}
}

func goldenRowspanPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithRowspan(Columns(0)),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"Group", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.Any(nil)},
			{table.String("A"), table.String("y")},
			{table.String("B"), table.Any(nil)},
		},
	}
}

func goldenRowspanTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithRowspan(Columns(1)),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("raw")},
			{table.String("q"), table.String("z")},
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

func goldenSpanLimit() renderInput {
	const n = param.SpanLimit + 2
	header := make([]string, n)
	cols := make([]int, n)
	for i := range n {
		header[i] = "c"
		cols[i] = i
	}
	rows := make([][]table.Value, 2)
	for r := range rows {
		row := make([]table.Value, n)
		for i := range n {
			row[i] = table.String("v")
		}
		rows[r] = row
	}
	return renderInput{
		opts: []Option{
			WithHeader(header),
			WithColspan(Columns(cols...)),
			WithRowspan(Columns(cols...)),
		},
		rows: rows,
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
			{table.String("backtick"), table.String("`")},
			{table.String("backslash"), table.String("\\")},
			{table.String("left-bracket"), table.String("[")},
			{table.String("right-bracket"), table.String("]")},
			{table.String("tilde"), table.String("~")},
			{table.String("underscore"), table.String("_")},
			{table.String("pipe"), table.String("|")},
		},
	}
}

func goldenStrikethrough() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationStrikethrough),
			WithHeader([]string{"Feature", "Status"}),
		},
		rows: [][]table.Value{
			{table.String("login"), table.String("deprecated")},
			{table.String("signup"), table.String("active")},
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
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				n, ok := v.AsAny().(int)
				if !ok {
					return "", nil, nil
				}
				if n >= 100 {
					return "high", ColorFgRed, DecorationBold
				}
				return "", nil, nil
			}),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenTransformerColumnOverride() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), ColorFgBlue),
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "warn" {
					return "", ColorFgYellow, DecorationItalic
				}
				return "", nil, nil
			}),
			WithHeader([]string{"Level", "Message"}),
		},
		rows: [][]table.Value{
			{table.String("1"), table.String("ok")},
			{table.String("2"), table.String("warn")},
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

func goldenUnderline() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationUnderline),
			WithHeader([]string{"Key", "Note"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("important")},
			{table.String("b"), table.String("optional")},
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

func goldenValueEqualsPlaceholderColor() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A"}),
			WithPlaceholder(AllColumns(), "N/A"),
			WithColor(ScopeBody, Columns(0), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("N/A")},
			{table.String("")},
			{table.String("x")},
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
