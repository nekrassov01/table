package html

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nekrassov01/table"
	"github.com/nekrassov01/table/internal/param"
	"github.com/nekrassov01/table/internal/testutil"
)

func TestGolden_TableAlignColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_align_colspan", goldenAlignColspan().renderTable(t))
}

func TestGolden_StreamAlignColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_align_colspan", goldenAlignColspan().renderStream(t))
}

func TestGolden_TableAlignRow(t *testing.T) {
	testutil.AssertGolden(t, "common_align_row", goldenAlignRow().renderTable(t))
}

func TestGolden_StreamAlignRow(t *testing.T) {
	testutil.AssertGolden(t, "common_align_row", goldenAlignRow().renderStream(t))
}

func TestGolden_TableAlignScope(t *testing.T) {
	testutil.AssertGolden(t, "common_align_scope", goldenAlignScope().renderTable(t))
}

func TestGolden_StreamAlignScope(t *testing.T) {
	testutil.AssertGolden(t, "common_align_scope", goldenAlignScope().renderStream(t))
}

func TestGolden_TableAlignTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_align_transformer", goldenAlignTransformer().renderTable(t))
}

func TestGolden_StreamAlignTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_align_transformer", goldenAlignTransformer().renderStream(t))
}

func TestGolden_TableAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_all_placeholder", goldenAllPlaceholder().renderTable(t))
}

func TestGolden_StreamAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_all_placeholder", goldenAllPlaceholder().renderStream(t))
}

func TestGolden_TableBasic(t *testing.T) {
	testutil.AssertGolden(t, "common_basic", goldenBasic().renderTable(t))
}

func TestGolden_StreamBasic(t *testing.T) {
	testutil.AssertGolden(t, "common_basic", goldenBasic().renderStream(t))
}

func TestGolden_TableBold(t *testing.T) {
	testutil.AssertGolden(t, "common_bold", goldenBold().renderTable(t))
}

func TestGolden_StreamBold(t *testing.T) {
	testutil.AssertGolden(t, "common_bold", goldenBold().renderStream(t))
}

func TestGolden_TableCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_cjk", goldenCJK().renderTable(t))
}

func TestGolden_StreamCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_cjk", goldenCJK().renderStream(t))
}

func TestGolden_TableCaptionBottom(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_bottom", goldenCaptionBottom().renderTable(t))
}

func TestGolden_StreamCaptionBottom(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_bottom", goldenCaptionBottom().renderStream(t))
}

func TestGolden_TableCaptionCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_cellattr", goldenCaptionCellAttr().renderTable(t))
}

func TestGolden_StreamCaptionCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_cellattr", goldenCaptionCellAttr().renderStream(t))
}

func TestGolden_TableCaptionColor(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_color", goldenCaptionColor().renderTable(t))
}

func TestGolden_StreamCaptionColor(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_color", goldenCaptionColor().renderStream(t))
}

func TestGolden_TableCaptionColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_colspan", goldenCaptionColspan().renderTable(t))
}

func TestGolden_StreamCaptionColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_colspan", goldenCaptionColspan().renderStream(t))
}

func TestGolden_TableCaptionDecoration(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_decoration", goldenCaptionDecoration().renderTable(t))
}

func TestGolden_StreamCaptionDecoration(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_decoration", goldenCaptionDecoration().renderStream(t))
}

func TestGolden_TableCaptionEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_escape", goldenCaptionEscape().renderTable(t))
}

func TestGolden_StreamCaptionEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_escape", goldenCaptionEscape().renderStream(t))
}

func TestGolden_TableCaptionPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_placeholder", goldenCaptionPlaceholder().renderTable(t))
}

func TestGolden_StreamCaptionPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_placeholder", goldenCaptionPlaceholder().renderStream(t))
}

func TestGolden_TableCaptionRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_caption_rowspan", goldenCaptionRowspan().renderTable(t))
}

func TestGolden_StreamCaptionRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_caption_rowspan", goldenCaptionRowspan().renderStream(t))
}

func TestGolden_TableCaptionTop(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_top", goldenCaptionTop().renderTable(t))
}

func TestGolden_StreamCaptionTop(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_top", goldenCaptionTop().renderStream(t))
}

func TestGolden_TableCaptionTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_transformer", goldenCaptionTransformer().renderTable(t))
}

func TestGolden_StreamCaptionTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_transformer", goldenCaptionTransformer().renderStream(t))
}

func TestGolden_TableCellAttrScope(t *testing.T) {
	testutil.AssertGolden(t, "common_cell_attr_scope", goldenCellAttrScope().renderTable(t))
}

func TestGolden_StreamCellAttrScope(t *testing.T) {
	testutil.AssertGolden(t, "common_cell_attr_scope", goldenCellAttrScope().renderStream(t))
}

func TestGolden_TableCellAttrTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_cellattr_transformer", goldenCellAttrTransformer().renderTable(t))
}

func TestGolden_StreamCellAttrTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_cellattr_transformer", goldenCellAttrTransformer().renderStream(t))
}

func TestGolden_TableCellClass(t *testing.T) {
	testutil.AssertGolden(t, "common_cell_class", goldenCellClass().renderTable(t))
}

func TestGolden_StreamCellClass(t *testing.T) {
	testutil.AssertGolden(t, "common_cell_class", goldenCellClass().renderStream(t))
}

func TestGolden_TableCellStyle(t *testing.T) {
	testutil.AssertGolden(t, "common_cell_style", goldenCellStyle().renderTable(t))
}

func TestGolden_StreamCellStyle(t *testing.T) {
	testutil.AssertGolden(t, "common_cell_style", goldenCellStyle().renderStream(t))
}

func TestGolden_TableClass(t *testing.T) {
	testutil.AssertGolden(t, "common_class", goldenClass().renderTable(t))
}

func TestGolden_StreamClass(t *testing.T) {
	testutil.AssertGolden(t, "common_class", goldenClass().renderStream(t))
}

func TestGolden_TableClassEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_class_escape", goldenClassEscape().renderTable(t))
}

func TestGolden_StreamClassEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_class_escape", goldenClassEscape().renderStream(t))
}

func TestGolden_TableCode(t *testing.T) {
	testutil.AssertGolden(t, "common_code", goldenCode().renderTable(t))
}

func TestGolden_StreamCode(t *testing.T) {
	testutil.AssertGolden(t, "common_code", goldenCode().renderStream(t))
}

func TestGolden_TableColor(t *testing.T) {
	testutil.AssertGolden(t, "common_color", goldenColor().renderTable(t))
}

func TestGolden_StreamColor(t *testing.T) {
	testutil.AssertGolden(t, "common_color", goldenColor().renderStream(t))
}

func TestGolden_TableColorAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_color_align", goldenColorAlign().renderTable(t))
}

func TestGolden_StreamColorAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_color_align", goldenColorAlign().renderStream(t))
}

func TestGolden_TableColorAttrEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_color_attr_escape", goldenColorAttrEscape().renderTable(t))
}

func TestGolden_StreamColorAttrEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_color_attr_escape", goldenColorAttrEscape().renderStream(t))
}

func TestGolden_TableColorBg(t *testing.T) {
	testutil.AssertGolden(t, "common_color_bg", goldenColorBg().renderTable(t))
}

func TestGolden_StreamColorBg(t *testing.T) {
	testutil.AssertGolden(t, "common_color_bg", goldenColorBg().renderStream(t))
}

func TestGolden_TableColorCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_color_cellattr", goldenColorCellAttr().renderTable(t))
}

func TestGolden_StreamColorCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_color_cellattr", goldenColorCellAttr().renderStream(t))
}

func TestGolden_TableColorCode(t *testing.T) {
	testutil.AssertGolden(t, "common_color_code", goldenColorCode().renderTable(t))
}

func TestGolden_StreamColorCode(t *testing.T) {
	testutil.AssertGolden(t, "common_color_code", goldenColorCode().renderStream(t))
}

func TestGolden_TableColorEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_color_escape", goldenColorEscape().renderTable(t))
}

func TestGolden_StreamColorEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_color_escape", goldenColorEscape().renderStream(t))
}

func TestGolden_TableColorFgBg(t *testing.T) {
	testutil.AssertGolden(t, "common_color_fg_bg", goldenColorFgBg().renderTable(t))
}

func TestGolden_StreamColorFgBg(t *testing.T) {
	testutil.AssertGolden(t, "common_color_fg_bg", goldenColorFgBg().renderStream(t))
}

func TestGolden_TableColorNil(t *testing.T) {
	testutil.AssertGolden(t, "common_color_nil", goldenColorNil().renderTable(t))
}

func TestGolden_StreamColorNil(t *testing.T) {
	testutil.AssertGolden(t, "common_color_nil", goldenColorNil().renderStream(t))
}

func TestGolden_TableColorPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_color_placeholder", goldenColorPlaceholder().renderTable(t))
}

func TestGolden_StreamColorPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_color_placeholder", goldenColorPlaceholder().renderStream(t))
}

func TestGolden_TableColorRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_color_rowspan", goldenColorRowspan().renderTable(t))
}

func TestGolden_StreamColorRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_color_rowspan", goldenColorRowspan().renderStream(t))
}

func TestGolden_TableColorScope(t *testing.T) {
	testutil.AssertGolden(t, "common_color_scope", goldenColorScope().renderTable(t))
}

func TestGolden_StreamColorScope(t *testing.T) {
	testutil.AssertGolden(t, "common_color_scope", goldenColorScope().renderStream(t))
}

func TestGolden_TableColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan", goldenColspan().renderTable(t))
}

func TestGolden_StreamColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan", goldenColspan().renderStream(t))
}

func TestGolden_TableColspanCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_cellattr", goldenColspanCellAttr().renderTable(t))
}

func TestGolden_StreamColspanCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_cellattr", goldenColspanCellAttr().renderStream(t))
}

func TestGolden_TableColspanColor(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_color", goldenColspanColor().renderTable(t))
}

func TestGolden_StreamColspanColor(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_color", goldenColspanColor().renderStream(t))
}

func TestGolden_TableColspanDecoration(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_decoration", goldenColspanDecoration().renderTable(t))
}

func TestGolden_StreamColspanDecoration(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_decoration", goldenColspanDecoration().renderStream(t))
}

func TestGolden_TableColspanEdges(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_edges", goldenColspanEdges().renderTable(t))
}

func TestGolden_StreamColspanEdges(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_edges", goldenColspanEdges().renderStream(t))
}

func TestGolden_TableColspanScope(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_scope", goldenColspanScope().renderTable(t))
}

func TestGolden_StreamColspanScope(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_scope", goldenColspanScope().renderStream(t))
}

func TestGolden_TableColspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_transformer", goldenColspanTransformer().renderTable(t))
}

func TestGolden_StreamColspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_transformer", goldenColspanTransformer().renderStream(t))
}

func TestGolden_TableControlChars(t *testing.T) {
	testutil.AssertGolden(t, "common_control_chars", goldenControlChars().renderTable(t))
}

func TestGolden_StreamControlChars(t *testing.T) {
	testutil.AssertGolden(t, "common_control_chars", goldenControlChars().renderStream(t))
}

func TestGolden_TableDecoAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_align", goldenDecoAlign().renderTable(t))
}

func TestGolden_StreamDecoAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_align", goldenDecoAlign().renderStream(t))
}

func TestGolden_TableDecoEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_escape", goldenDecoEscape().renderTable(t))
}

func TestGolden_StreamDecoEscape(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_escape", goldenDecoEscape().renderStream(t))
}

func TestGolden_TableDecoMultiCol(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_multi_col", goldenDecoMultiCol().renderTable(t))
}

func TestGolden_StreamDecoMultiCol(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_multi_col", goldenDecoMultiCol().renderStream(t))
}

func TestGolden_TableDecoNil(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_nil", goldenDecoNil().renderTable(t))
}

func TestGolden_StreamDecoNil(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_nil", goldenDecoNil().renderStream(t))
}

func TestGolden_TableDecoRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_deco_rowspan", goldenDecoRowspan().renderTable(t))
}

func TestGolden_StreamDecoRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_deco_rowspan", goldenDecoRowspan().renderStream(t))
}

func TestGolden_TableDecoShortRow(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_short_row", goldenDecoShortRow().renderTable(t))
}

func TestGolden_StreamDecoShortRow(t *testing.T) {
	testutil.AssertGolden(t, "common_deco_short_row", goldenDecoShortRow().renderStream(t))
}

func TestGolden_TableDecorationCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_decoration_cellattr", goldenDecorationCellAttr().renderTable(t))
}

func TestGolden_StreamDecorationCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_decoration_cellattr", goldenDecorationCellAttr().renderStream(t))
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

func TestGolden_TableEscapeCRLF(t *testing.T) {
	testutil.AssertGolden(t, "common_escape_crlf", goldenEscapeCRLF().renderTable(t))
}

func TestGolden_StreamEscapeCRLF(t *testing.T) {
	testutil.AssertGolden(t, "common_escape_crlf", goldenEscapeCRLF().renderStream(t))
}

func TestGolden_TableEscapeSpace(t *testing.T) {
	testutil.AssertGolden(t, "common_escape_space", goldenEscapeSpace().renderTable(t))
}

func TestGolden_StreamEscapeSpace(t *testing.T) {
	testutil.AssertGolden(t, "common_escape_space", goldenEscapeSpace().renderStream(t))
}

func TestGolden_TableFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_footer", goldenFooter().renderTable(t))
}

func TestGolden_StreamFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_footer", goldenFooter().renderStream(t))
}

func TestGolden_TableFooterCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_caption", goldenFooterCaption().renderTable(t))
}

func TestGolden_StreamFooterCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_caption", goldenFooterCaption().renderStream(t))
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

func TestGolden_TableFooterPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_placeholder", goldenFooterPlaceholder().renderTable(t))
}

func TestGolden_StreamFooterPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_placeholder", goldenFooterPlaceholder().renderStream(t))
}

func TestGolden_TableFooterRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_footer_rowspan", goldenFooterRowspan().renderTable(t))
}

func TestGolden_StreamFooterRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_footer_rowspan", goldenFooterRowspan().renderStream(t))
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

func TestGolden_TableItalic(t *testing.T) {
	testutil.AssertGolden(t, "common_italic", goldenItalic().renderTable(t))
}

func TestGolden_StreamItalic(t *testing.T) {
	testutil.AssertGolden(t, "common_italic", goldenItalic().renderStream(t))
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

func TestGolden_TablePlaceholderAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_align", goldenPlaceholderAlign().renderTable(t))
}

func TestGolden_StreamPlaceholderAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_align", goldenPlaceholderAlign().renderStream(t))
}

func TestGolden_TablePlaceholderCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_cellattr", goldenPlaceholderCellAttr().renderTable(t))
}

func TestGolden_StreamPlaceholderCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_cellattr", goldenPlaceholderCellAttr().renderStream(t))
}

func TestGolden_TablePlaceholderColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_colspan", goldenPlaceholderColspan().renderTable(t))
}

func TestGolden_StreamPlaceholderColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_colspan", goldenPlaceholderColspan().renderStream(t))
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

func TestGolden_TablePreformatted(t *testing.T) {
	testutil.AssertGolden(t, "common_preformatted", goldenPreformatted().renderTable(t))
}

func TestGolden_StreamPreformatted(t *testing.T) {
	testutil.AssertGolden(t, "common_preformatted", goldenPreformatted().renderStream(t))
}

func TestGolden_TableRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "common_ragged_rows", goldenRaggedRows().renderTable(t))
}

func TestGolden_StreamRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "common_ragged_rows", goldenRaggedRows().renderStream(t))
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

func TestGolden_TableRowspanCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "table_rowspan_cellattr", goldenRowspanCellAttr().renderTable(t))
}

func TestGolden_StreamRowspanCellAttr(t *testing.T) {
	testutil.AssertGolden(t, "stream_rowspan_cellattr", goldenRowspanCellAttr().renderStream(t))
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

func TestGolden_TableSpanLimit(t *testing.T) {
	testutil.AssertGolden(t, "table_span_limit", goldenSpanLimit().renderTable(t))
}

func TestGolden_StreamSpanLimit(t *testing.T) {
	testutil.AssertGolden(t, "stream_span_limit", goldenSpanLimit().renderStream(t))
}

func TestGolden_TableSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "common_special_chars", goldenSpecialChars().renderTable(t))
}

func TestGolden_StreamSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "common_special_chars", goldenSpecialChars().renderStream(t))
}

func TestGolden_TableStrikethrough(t *testing.T) {
	testutil.AssertGolden(t, "common_strikethrough", goldenStrikethrough().renderTable(t))
}

func TestGolden_StreamStrikethrough(t *testing.T) {
	testutil.AssertGolden(t, "common_strikethrough", goldenStrikethrough().renderStream(t))
}

func TestGolden_TableStringerError(t *testing.T) {
	testutil.AssertGolden(t, "common_stringer_error", goldenStringerError().renderTable(t))
}

func TestGolden_StreamStringerError(t *testing.T) {
	testutil.AssertGolden(t, "common_stringer_error", goldenStringerError().renderStream(t))
}

func TestGolden_TableStyle(t *testing.T) {
	testutil.AssertGolden(t, "common_style", goldenStyle().renderTable(t))
}

func TestGolden_StreamStyle(t *testing.T) {
	testutil.AssertGolden(t, "common_style", goldenStyle().renderStream(t))
}

func TestGolden_TableStyleJoined(t *testing.T) {
	testutil.AssertGolden(t, "common_style_joined", goldenStyleJoined().renderTable(t))
}

func TestGolden_StreamStyleJoined(t *testing.T) {
	testutil.AssertGolden(t, "common_style_joined", goldenStyleJoined().renderStream(t))
}

func TestGolden_TableTableAttrColor(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_color", goldenTableAttrColor().renderTable(t))
}

func TestGolden_StreamTableAttrColor(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_color", goldenTableAttrColor().renderStream(t))
}

func TestGolden_TableTableAttrColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_colspan", goldenTableAttrColspan().renderTable(t))
}

func TestGolden_StreamTableAttrColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_colspan", goldenTableAttrColspan().renderStream(t))
}

func TestGolden_TableTableAttrDecoration(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_decoration", goldenTableAttrDecoration().renderTable(t))
}

func TestGolden_StreamTableAttrDecoration(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_decoration", goldenTableAttrDecoration().renderStream(t))
}

func TestGolden_TableTableAttrPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_placeholder", goldenTableAttrPlaceholder().renderTable(t))
}

func TestGolden_StreamTableAttrPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_placeholder", goldenTableAttrPlaceholder().renderStream(t))
}

func TestGolden_TableTableAttrRowspan(t *testing.T) {
	testutil.AssertGolden(t, "table_tableattr_rowspan", goldenTableAttrRowspan().renderTable(t))
}

func TestGolden_StreamTableAttrRowspan(t *testing.T) {
	testutil.AssertGolden(t, "stream_tableattr_rowspan", goldenTableAttrRowspan().renderStream(t))
}

func TestGolden_TableTableAttrTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_transformer", goldenTableAttrTransformer().renderTable(t))
}

func TestGolden_StreamTableAttrTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_tableattr_transformer", goldenTableAttrTransformer().renderStream(t))
}

func TestGolden_TableTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer", goldenTransformer().renderTable(t))
}

func TestGolden_StreamTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer", goldenTransformer().renderStream(t))
}

func TestGolden_TableTransformerColumnOverride(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer_column_override", goldenTransformerColumnOverride().renderTable(t))
}

func TestGolden_StreamTransformerColumnOverride(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer_column_override", goldenTransformerColumnOverride().renderStream(t))
}

func TestGolden_TableTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "common_type_float", goldenTypeFloat().renderTable(t))
}

func TestGolden_StreamTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "common_type_float", goldenTypeFloat().renderStream(t))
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

func TestGolden_TableValueEqualsPlaceholderColor(t *testing.T) {
	testutil.AssertGolden(t, "common_value_equals_placeholder_color", goldenValueEqualsPlaceholderColor().renderTable(t))
}

func TestGolden_StreamValueEqualsPlaceholderColor(t *testing.T) {
	testutil.AssertGolden(t, "common_value_equals_placeholder_color", goldenValueEqualsPlaceholderColor().renderStream(t))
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

func TestGolden_StreamCaption(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"A"}),
			WithCaption("Stream Caption", CaptionDefault),
		},
		rows: [][]table.Value{
			{table.String("x")},
		},
	}
	testutil.AssertGolden(t, "stream_caption", input.renderStream(t))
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
			{table.String("amp"), table.String("a&b")},
			{table.String("newline"), table.String("a\nb")},
			{table.String("multiple&"), table.String(`<one> & "two"`)},
		},
	}
	testutil.AssertGolden(t, "stream_escape", input.renderStream(t))
}

func TestGolden_StreamRowspanColspanContinuation(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"c1", "c2", "c3"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1, 2)),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1, 2)),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("x"), table.String("x")},
			{table.String("a"), table.String("x"), table.String("x")},
		},
	}
	testutil.AssertGolden(t, "stream_rowspan_colspan_continuation", input.renderStream(t))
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

func TestGolden_TableBandColspan(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Pair", "Pair", "Solo"}),
			WithFooter(func() [][]string {
				return [][]string{{"Sum", "Sum", "Rest"}}
			}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("z")},
		},
	}
	testutil.AssertGolden(t, "table_band_colspan", input.renderTable(t))
}

func TestGolden_TableCaption(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Value"}),
			WithCaption("Test Caption", CaptionDefault),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
		},
	}
	testutil.AssertGolden(t, "table_caption", input.renderTable(t))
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
			{table.String("ampersand"), table.String("a&b")},
			{table.String("less-than"), table.String("a<b")},
			{table.String("greater-than"), table.String("a>b")},
			{table.String("double-quote"), table.String(`a"b`)},
			{table.String("newline"), table.String("a\nb")},
			{table.String("combined"), table.String("a<b&c\nd>e")},
			{table.String("multiple&"), table.String(`<one> & "two"`)},
		},
	}
	testutil.AssertGolden(t, "table_escape", input.renderTable(t))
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

func TestGolden_TableRowspanColspan(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("x")},
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("z"), table.String("z"), table.String("y")},
		},
	}
	testutil.AssertGolden(t, "table_rowspan_colspan", input.renderTable(t))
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

func goldenAlignColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenAlignRow() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Left", "Right", "Center"}),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(2), AlignCenter),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Int(100), table.String("x")},
			{table.String("b"), table.Int(200), table.String("y")},
		},
	}
}

func goldenAlignScope() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Item", "Amount"}),
			WithFooter(func() [][]string {
				return [][]string{{"Total", "300"}}
			}),
			WithAlign(ScopeHeader, Columns(0, 1), AlignCenter),
			WithAlign(ScopeBody|ScopeFooter, Columns(1), AlignRight),
		},
		rows: [][]table.Value{
			{table.String("widget"), table.Int(100)},
			{table.String("gadget"), table.Int(200)},
		},
	}
}

func goldenAlignTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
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

func goldenCaptionBottom() renderInput {
	return renderInput{
		opts: []Option{
			WithCaption("summary", CaptionBottom),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
		},
	}
}

func goldenCaptionCellAttr() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
			}),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCaptionColor() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithColor(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCaptionColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCaptionDecoration() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithDecoration(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), DecorationBold),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCaptionEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A"}),
			WithCaption("A & B <C>", CaptionDefault),
		},
		rows: [][]table.Value{
			{table.String("x")},
		},
	}
}

func goldenCaptionPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenCaptionRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCaptionTop() renderInput {
	return renderInput{
		opts: []Option{
			WithCaption("summary", CaptionTop),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
		},
	}
}

func goldenCaptionTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCaption("cap", CaptionBottom),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenCellAttrScope() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Path"}),
			WithFooter(func() [][]string {
				return [][]string{{"", "2 rows"}}
			}),
			WithCellAttr(ScopeBody, Columns(1), Attr{
				Class: "mono",
				Style: "white-space:pre-wrap",
			}),
			WithCellAttr(ScopeFooter, Columns(1), Attr{
				Class: "total",
			}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("  /etc/hosts")},
			{table.String("b"), table.String("  /etc/passwd")},
		},
	}
}

func goldenCellAttrTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
			}),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenCellClass() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Body: SectionAttr{
					Cell: Attr{
						Class: "base",
					},
				},
			}),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(0), Attr{
				Class: "col-a",
			}),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "col-b",
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
		},
	}
}

func goldenCellStyle() renderInput {
	return renderInput{
		opts: []Option{
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "score",
				Style: "color:#333",
			}),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
		},
	}
}

func goldenClass() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "tbl",
				},
				Caption: Attr{
					Class: "cap",
				},
				Header: SectionAttr{
					Section: Attr{
						Class: "hd",
					},
					Row: Attr{
						Class: "hr",
					},
					Cell: Attr{
						Class: "hc",
					},
				},
				Body: SectionAttr{
					Section: Attr{
						Class: "bd",
					},
					Row: Attr{
						Class: "br",
					},
					Cell: Attr{
						Class: "bc",
					},
				},
			}),
			WithCaption("Title", CaptionDefault),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
		},
	}
}

func goldenClassEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: `x" onmouseover="alert(1)`,
				},
			}),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(0), Attr{
				Style: `color:red" onclick="evil()`,
			}),
		},
		rows: [][]table.Value{
			{table.String("v")},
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

func goldenColor() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(1), NewColor("red", "")),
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
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y"), table.Int(1)},
			{table.String("p"), table.String("qq"), table.Int(22)},
		},
	}
}

func goldenColorAttrEscape() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A"}),
			WithColor(ScopeBody, Columns(0), NewColor(`red" onmouseover="alert(1)`, `blue&x`)),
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

func goldenColorCellAttr() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithColor(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), ColorFgRed),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
			}),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenColorCode() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(1), DecorationCode),
			WithColor(ScopeBody, Columns(1), NewColor("red", "")),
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
			WithColor(ScopeBody, Columns(0), ColorFgRed),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("<b>"), table.String("&amp;")},
			{table.String("a|b"), table.String("c\"d")},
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
			WithColor(ScopeBody, Columns(1), NewColor("red", "")),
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
			WithColor(ScopeBody, Columns(1), ColorFgRed),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String(""), table.Int(1)},
			{table.String("y"), table.String("b"), table.Int(2)},
		},
	}
}

func goldenColorRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithColor(ScopeBody, Columns(0), ColorFgBlue),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("x"), table.Int(1)},
			{table.String("g"), table.String("y"), table.Int(2)},
			{table.String("h"), table.String("z"), table.Int(3)},
		},
	}
}

func goldenColorScope() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
			WithColor(ScopeHeader, Columns(0), ColorFgRed),
			WithColor(ScopeBody, Columns(1), ColorFgBlue),
			WithColor(ScopeFooter, Columns(0, 1), ColorFgGreen),
			WithDecoration(ScopeHeader|ScopeFooter, Columns(1), DecorationBold),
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
			WithHeader([]string{"Category", "Q1", "Q2", "Q3", "Q4"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1, 2, 3, 4)),
		},
		rows: [][]table.Value{
			{table.String("Sales"), table.Int(100), table.Int(100), table.Int(100), table.Int(200)},
			{table.String("Cost"), table.Int(50), table.Int(50), table.Int(50), table.Int(50)},
		},
	}
}

func goldenColspanCellAttr() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
				Style: "width:2em",
			}),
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
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithColor(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenColspanDecoration() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithDecoration(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), DecorationBold),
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
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(2, 3)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("r"), table.String("r")},
		},
	}
}

func goldenColspanScope() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Group", "Group", "Value"}),
			WithColspan(ScopeBody, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("A"), table.Int(1)},
			{table.String("B"), table.String("B"), table.Int(2)},
		},
	}
}

func goldenColspanTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
		},
		rows: [][]table.Value{
			{table.String("T"), table.String("raw")},
			{table.String("p"), table.String("q")},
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
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignCenter),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y"), table.Int(1)},
			{table.String("p"), table.String("qq"), table.Int(22)},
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
			{table.String("amp"), table.String("a&b")},
			{table.String("newline"), table.String("line1\nline2")},
			{table.String("tag"), table.String("<div>")},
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

func goldenDecoNil() renderInput {
	return renderInput{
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
}

func goldenDecoRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithDecoration(ScopeBody, Columns(0), DecorationBold),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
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

func goldenDecorationCellAttr() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithDecoration(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), DecorationBold),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
			}),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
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

func goldenFooterCaption() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
			WithCaption("cap", CaptionBottom),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenFooterEmptyBody() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"f1", "f2"}}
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

func goldenFooterPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenFooterRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithFooter(func() [][]string {
				return [][]string{
					{"t", "x"},
					{"t", "y"},
					{"u", "z"},
				}
			}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("x")},
			{table.String("g"), table.String("y")},
			{table.String("h"), table.String("z")},
		},
	}
}

func goldenFooterTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"t", "raw"}}
			}),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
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

func goldenPlaceholderAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithPlaceholder(AllColumns(), "-"),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenPlaceholderCellAttr() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithPlaceholder(AllColumns(), "-"),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenPlaceholderColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithPlaceholder(AllColumns(), "-"),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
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
			WithHeader([]string{"A", "B"}),
			WithPlaceholder(AllColumns(), "-"),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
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
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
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
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(0), AlignRight),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("x"), table.Int(1)},
			{table.String("g"), table.String("y"), table.Int(2)},
			{table.String("h"), table.String("z"), table.Int(3)},
		},
	}
}

func goldenRowspanCellAttr() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Class: "c",
			}),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenRowspanColspanEdge() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1, 2)),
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
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("<x>"), table.Int(1)},
			{table.String("<x>"), table.Int(2)},
			{table.String("&y&"), table.Int(3)},
		},
	}
}

func goldenRowspanMissingKinds() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1)),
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
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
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
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1)),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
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
	indexes := make([]int, n)
	for i := range n {
		header[i] = "c"
		indexes[i] = i
	}
	cols := Columns(indexes...)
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
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, cols),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, cols),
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
			{table.String("backslash"), table.String("\\")},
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

func goldenStyle() renderInput {
	return renderInput{
		opts: []Option{
			WithTableAttr(TableAttr{
				Table: Attr{
					Style: "border-collapse:collapse",
				},
				Caption: Attr{
					Style: "font-style:italic",
				},
				Header: SectionAttr{
					Row: Attr{
						Style: "background:#eee",
					},
					Cell: Attr{
						Style: "font-weight:bold",
					},
				},
				Body: SectionAttr{
					Cell: Attr{
						Style: "padding:4px",
					},
				},
			}),
			WithCaption("Styled", CaptionDefault),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
		},
	}
}

func goldenStyleJoined() renderInput {
	return renderInput{
		opts: []Option{
			WithTableAttr(TableAttr{
				Body: SectionAttr{
					Cell: Attr{
						Style: "padding:4px",
					},
				},
			}),
			WithCellAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), Attr{
				Style: "color:#333",
			}),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignLeft),
			WithHeader([]string{"Name", "Score"}),
			WithFooter(func() [][]string {
				return [][]string{{"total"}}
			}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
		},
	}
}

func goldenTableAttrColor() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "t",
				},
				Body: SectionAttr{
					Cell: Attr{
						Class: "b",
					},
				},
			}),
			WithColor(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenTableAttrColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "t",
				},
				Body: SectionAttr{
					Cell: Attr{
						Class: "b",
					},
				},
			}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenTableAttrDecoration() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "t",
				},
				Body: SectionAttr{
					Cell: Attr{
						Class: "b",
					},
				},
			}),
			WithDecoration(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), DecorationBold),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenTableAttrPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "t",
				},
				Body: SectionAttr{
					Cell: Attr{
						Class: "b",
					},
				},
			}),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenTableAttrRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "t",
				},
				Body: SectionAttr{
					Cell: Attr{
						Class: "b",
					},
				},
			}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenTableAttrTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B"}),
			WithTableAttr(TableAttr{
				Table: Attr{
					Class: "t",
				},
				Body: SectionAttr{
					Cell: Attr{
						Class: "b",
					},
				},
			}),
			WithTransformer(Columns(1), func(v table.Value) (string, *Color, *Decoration) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil, nil
				}
				return "", nil, nil
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("q")},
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
			WithDecoration(ScopeBody, Columns(1), DecorationBold),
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
			WithHeader([]string{"Big", "Neg", "Sci"}),
		},
		rows: [][]table.Value{
			{table.Int64(int64(9223372036854775807)), table.Any(-9223372036854775808), table.Float64(1.7976931348623157e+308)},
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
