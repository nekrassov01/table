package text

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/nekrassov01/table"
	"github.com/nekrassov01/table/internal/param"
	"github.com/nekrassov01/table/internal/testutil"
)

func TestGolden_TableAlignAttrPaddingTransformerTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_align_attr_padding_transformer_truncate", goldenAlignAttrPaddingTransformerTruncate(t).renderTable(t))
}

func TestGolden_StreamAlignAttrPaddingTransformerTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_align_attr_padding_transformer_truncate", goldenAlignAttrPaddingTransformerTruncate(t).renderStream(t))
}

func TestGolden_TableAlignAttrPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_align_attr_placeholder", goldenAlignAttrPlaceholder(t).renderTable(t))
}

func TestGolden_StreamAlignAttrPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_align_attr_placeholder", goldenAlignAttrPlaceholder(t).renderStream(t))
}

func TestGolden_TableAlignMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_align_multiline", goldenAlignMultiline().renderTable(t))
}

func TestGolden_StreamAlignMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_align_multiline", goldenAlignMultiline().renderStream(t))
}

func TestGolden_TableAlignRow(t *testing.T) {
	testutil.AssertGolden(t, "table_align_row", goldenAlignRow().renderTable(t))
}

func TestGolden_StreamAlignRow(t *testing.T) {
	testutil.AssertGolden(t, "stream_align_row", goldenAlignRow().renderStream(t))
}

func TestGolden_TableAlignScope(t *testing.T) {
	testutil.AssertGolden(t, "common_align_scope", goldenAlignScope().renderTable(t))
}

func TestGolden_StreamAlignScope(t *testing.T) {
	testutil.AssertGolden(t, "common_align_scope", goldenAlignScope().renderStream(t))
}

func TestGolden_TableAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_all_placeholder", goldenAllPlaceholder().renderTable(t))
}

func TestGolden_StreamAllPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_all_placeholder", goldenAllPlaceholder().renderStream(t))
}

func TestGolden_TableAttr(t *testing.T) {
	testutil.AssertGolden(t, "table_attr", goldenAttr(t).renderTable(t))
}

func TestGolden_StreamAttr(t *testing.T) {
	testutil.AssertGolden(t, "stream_attr", goldenAttr(t).renderStream(t))
}

func TestGolden_TableAttrBandPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "table_attr_band_placeholder", goldenAttrBandPlaceholder(t).renderTable(t))
}

func TestGolden_StreamAttrBandPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "stream_attr_band_placeholder", goldenAttrBandPlaceholder(t).renderStream(t))
}

func TestGolden_TableAttrPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_attr_placeholder", goldenAttrPlaceholder(t).renderTable(t))
}

func TestGolden_StreamAttrPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_attr_placeholder", goldenAttrPlaceholder(t).renderStream(t))
}

func TestGolden_TableAttrScope(t *testing.T) {
	testutil.AssertGolden(t, "table_attr_scope", goldenAttrScope(t).renderTable(t))
}

func TestGolden_StreamAttrScope(t *testing.T) {
	testutil.AssertGolden(t, "stream_attr_scope", goldenAttrScope(t).renderStream(t))
}

func TestGolden_TableAutoFitAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_align", goldenAutoFitAlign(t).renderTable(t))
}

func TestGolden_StreamAutoFitAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_align", goldenAutoFitAlign(t).renderStream(t))
}

func TestGolden_TableAutoFitAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_attr", goldenAutoFitAttr(t).renderTable(t))
}

func TestGolden_StreamAutoFitAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_attr", goldenAutoFitAttr(t).renderStream(t))
}

func TestGolden_TableAutoFitCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_caption", goldenAutoFitCaption(t).renderTable(t))
}

func TestGolden_StreamAutoFitCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_caption", goldenAutoFitCaption(t).renderStream(t))
}

func TestGolden_TableAutoFitFits(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_fits", goldenAutoFitFits(t).renderTable(t))
}

func TestGolden_StreamAutoFitFits(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_fits", goldenAutoFitFits(t).renderStream(t))
}

func TestGolden_TableAutoFitPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_padding", goldenAutoFitPadding(t).renderTable(t))
}

func TestGolden_StreamAutoFitPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_padding", goldenAutoFitPadding(t).renderStream(t))
}

func TestGolden_TableAutoFitPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_placeholder", goldenAutoFitPlaceholder(t).renderTable(t))
}

func TestGolden_StreamAutoFitPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_placeholder", goldenAutoFitPlaceholder(t).renderStream(t))
}

func TestGolden_TableAutoFitRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_rowspan", goldenAutoFitRowspan(t).renderTable(t))
}

func TestGolden_StreamAutoFitRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_rowspan", goldenAutoFitRowspan(t).renderStream(t))
}

func TestGolden_TableAutoFitTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_transformer", goldenAutoFitTransformer(t).renderTable(t))
}

func TestGolden_StreamAutoFitTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_transformer", goldenAutoFitTransformer(t).renderStream(t))
}

func TestGolden_TableAutoFitTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_truncate", goldenAutoFitTruncate(t).renderTable(t))
}

func TestGolden_StreamAutoFitTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_truncate", goldenAutoFitTruncate(t).renderStream(t))
}

func TestGolden_TableAutoFitWithWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_with_width", goldenAutoFitWithWidth(t).renderTable(t))
}

func TestGolden_StreamAutoFitWithWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_autofit_with_width", goldenAutoFitWithWidth(t).renderStream(t))
}

func TestGolden_TableBandRowspanColspanBoundary(t *testing.T) {
	testutil.AssertGolden(t, "common_band_rowspan_colspan_boundary", goldenBandRowspanColspanBoundary().renderTable(t))
}

func TestGolden_StreamBandRowspanColspanBoundary(t *testing.T) {
	testutil.AssertGolden(t, "common_band_rowspan_colspan_boundary", goldenBandRowspanColspanBoundary().renderStream(t))
}

func TestGolden_TableBasic(t *testing.T) {
	testutil.AssertGolden(t, "common_basic", goldenBasic().renderTable(t))
}

func TestGolden_StreamBasic(t *testing.T) {
	testutil.AssertGolden(t, "common_basic", goldenBasic().renderStream(t))
}

func TestGolden_TableCJK(t *testing.T) {
	testutil.AssertGolden(t, "table_cjk", goldenCJK().renderTable(t))
}

func TestGolden_StreamCJK(t *testing.T) {
	testutil.AssertGolden(t, "stream_cjk", goldenCJK().renderStream(t))
}

func TestGolden_TableCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_caption", goldenCaption().renderTable(t))
}

func TestGolden_StreamCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_caption", goldenCaption().renderStream(t))
}

func TestGolden_TableCaptionTop(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_top", goldenCaptionTop().renderTable(t))
}

func TestGolden_StreamCaptionTop(t *testing.T) {
	testutil.AssertGolden(t, "common_caption_top", goldenCaptionTop().renderStream(t))
}

func TestGolden_TableColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan", goldenColspan().renderTable(t))
}

func TestGolden_StreamColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan", goldenColspan().renderStream(t))
}

func TestGolden_TableColspanAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_align", goldenColspanAlign().renderTable(t))
}

func TestGolden_StreamColspanAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_align", goldenColspanAlign().renderStream(t))
}

func TestGolden_TableColspanAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_attr", goldenColspanAttr(t).renderTable(t))
}

func TestGolden_StreamColspanAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_attr", goldenColspanAttr(t).renderStream(t))
}

func TestGolden_TableColspanAutoFit(t *testing.T) {
	testutil.AssertGolden(t, "table_colspan_autofit", goldenColspanAutoFit(t).renderTable(t))
}

func TestGolden_StreamColspanAutoFit(t *testing.T) {
	testutil.AssertGolden(t, "stream_colspan_autofit", goldenColspanAutoFit(t).renderStream(t))
}

func TestGolden_TableColspanCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_caption", goldenColspanCaption().renderTable(t))
}

func TestGolden_StreamColspanCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_caption", goldenColspanCaption().renderStream(t))
}

func TestGolden_TableColspanEdges(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_edges", goldenColspanEdges().renderTable(t))
}

func TestGolden_StreamColspanEdges(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_edges", goldenColspanEdges().renderStream(t))
}

func TestGolden_TableColspanPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_padding", goldenColspanPadding().renderTable(t))
}

func TestGolden_StreamColspanPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_padding", goldenColspanPadding().renderStream(t))
}

func TestGolden_TableColspanPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_placeholder", goldenColspanPlaceholder().renderTable(t))
}

func TestGolden_StreamColspanPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_placeholder", goldenColspanPlaceholder().renderStream(t))
}

func TestGolden_TableColspanScope(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_scope", goldenColspanScope().renderTable(t))
}

func TestGolden_StreamColspanScope(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_scope", goldenColspanScope().renderStream(t))
}

func TestGolden_TableColspanTransformerAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_transformer_attr", goldenColspanTransformerAttr(t).renderTable(t))
}

func TestGolden_StreamColspanTransformerAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_transformer_attr", goldenColspanTransformerAttr(t).renderStream(t))
}

func TestGolden_TableColspanTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_truncate", goldenColspanTruncate().renderTable(t))
}

func TestGolden_StreamColspanTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_colspan_truncate", goldenColspanTruncate().renderStream(t))
}

func TestGolden_TableCompact(t *testing.T) {
	testutil.AssertGolden(t, "common_compact", goldenCompact().renderTable(t))
}

func TestGolden_StreamCompact(t *testing.T) {
	testutil.AssertGolden(t, "common_compact", goldenCompact().renderStream(t))
}

func TestGolden_TableCompactAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_align", goldenCompactAlign().renderTable(t))
}

func TestGolden_StreamCompactAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_align", goldenCompactAlign().renderStream(t))
}

func TestGolden_TableCompactAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_attr", goldenCompactAttr(t).renderTable(t))
}

func TestGolden_StreamCompactAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_attr", goldenCompactAttr(t).renderStream(t))
}

func TestGolden_TableCompactAutoFit(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_autofit", goldenCompactAutoFit(t).renderTable(t))
}

func TestGolden_StreamCompactAutoFit(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_autofit", goldenCompactAutoFit(t).renderStream(t))
}

func TestGolden_TableCompactCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_caption", goldenCompactCaption().renderTable(t))
}

func TestGolden_StreamCompactCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_caption", goldenCompactCaption().renderStream(t))
}

func TestGolden_TableCompactColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_colspan", goldenCompactColspan().renderTable(t))
}

func TestGolden_StreamCompactColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_colspan", goldenCompactColspan().renderStream(t))
}

func TestGolden_TableCompactFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_footer", goldenCompactFooter().renderTable(t))
}

func TestGolden_StreamCompactFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_footer", goldenCompactFooter().renderStream(t))
}

func TestGolden_TableCompactMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_multiline", goldenCompactMultiline().renderTable(t))
}

func TestGolden_StreamCompactMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_multiline", goldenCompactMultiline().renderStream(t))
}

func TestGolden_TableCompactPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_padding", goldenCompactPadding().renderTable(t))
}

func TestGolden_StreamCompactPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_padding", goldenCompactPadding().renderStream(t))
}

func TestGolden_TableCompactPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_placeholder", goldenCompactPlaceholder().renderTable(t))
}

func TestGolden_StreamCompactPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_placeholder", goldenCompactPlaceholder().renderStream(t))
}

func TestGolden_TableCompactRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_rowspan", goldenCompactRowspan().renderTable(t))
}

func TestGolden_StreamCompactRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_rowspan", goldenCompactRowspan().renderStream(t))
}

func TestGolden_TableCompactTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_transformer", goldenCompactTransformer().renderTable(t))
}

func TestGolden_StreamCompactTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_transformer", goldenCompactTransformer().renderStream(t))
}

func TestGolden_TableCompactTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_truncate", goldenCompactTruncate().renderTable(t))
}

func TestGolden_StreamCompactTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_truncate", goldenCompactTruncate().renderStream(t))
}

func TestGolden_TableCompactWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_width", goldenCompactWidth().renderTable(t))
}

func TestGolden_StreamCompactWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_compact_width", goldenCompactWidth().renderStream(t))
}

func TestGolden_TableControlChars(t *testing.T) {
	testutil.AssertGolden(t, "common_control_chars", goldenControlChars().renderTable(t))
}

func TestGolden_StreamControlChars(t *testing.T) {
	testutil.AssertGolden(t, "common_control_chars", goldenControlChars().renderStream(t))
}

func TestGolden_TableEmoji(t *testing.T) {
	testutil.AssertGolden(t, "common_emoji", goldenEmoji().renderTable(t))
}

func TestGolden_StreamEmoji(t *testing.T) {
	testutil.AssertGolden(t, "common_emoji", goldenEmoji().renderStream(t))
}

func TestGolden_TableEmpty(t *testing.T) {
	testutil.AssertGolden(t, "common_empty", goldenEmpty().renderTable(t))
}

func TestGolden_StreamEmpty(t *testing.T) {
	testutil.AssertGolden(t, "common_empty", goldenEmpty().renderStream(t))
}

func TestGolden_TableEmptyHeaderLabel(t *testing.T) {
	testutil.AssertGolden(t, "common_empty_header_label", goldenEmptyHeaderLabel().renderTable(t))
}

func TestGolden_StreamEmptyHeaderLabel(t *testing.T) {
	testutil.AssertGolden(t, "common_empty_header_label", goldenEmptyHeaderLabel().renderStream(t))
}

func TestGolden_TableEmptyVsNil(t *testing.T) {
	testutil.AssertGolden(t, "table_empty_vs_nil", goldenEmptyVsNil().renderTable(t))
}

func TestGolden_StreamEmptyVsNil(t *testing.T) {
	testutil.AssertGolden(t, "stream_empty_vs_nil", goldenEmptyVsNil().renderStream(t))
}

func TestGolden_TableFlagWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_flag_width", goldenFlagWidth().renderTable(t))
}

func TestGolden_StreamFlagWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_flag_width", goldenFlagWidth().renderStream(t))
}

func TestGolden_TableFooter(t *testing.T) {
	testutil.AssertGolden(t, "table_footer", goldenFooter().renderTable(t))
}

func TestGolden_StreamFooter(t *testing.T) {
	testutil.AssertGolden(t, "stream_footer", goldenFooter().renderStream(t))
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

func TestGolden_TableFooterPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_padding", goldenFooterPadding().renderTable(t))
}

func TestGolden_StreamFooterPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_padding", goldenFooterPadding().renderStream(t))
}

func TestGolden_TableFooterPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_placeholder", goldenFooterPlaceholder().renderTable(t))
}

func TestGolden_StreamFooterPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_placeholder", goldenFooterPlaceholder().renderStream(t))
}

func TestGolden_TableFooterTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_truncate", goldenFooterTruncate().renderTable(t))
}

func TestGolden_StreamFooterTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_footer_truncate", goldenFooterTruncate().renderStream(t))
}

func TestGolden_TableHeaderOnly(t *testing.T) {
	testutil.AssertGolden(t, "common_header_only", goldenHeaderOnly().renderTable(t))
}

func TestGolden_StreamHeaderOnly(t *testing.T) {
	testutil.AssertGolden(t, "common_header_only", goldenHeaderOnly().renderStream(t))
}

func TestGolden_TableHeaderRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_header_rowspan", goldenHeaderRowspan().renderTable(t))
}

func TestGolden_StreamHeaderRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_header_rowspan", goldenHeaderRowspan().renderStream(t))
}

func TestGolden_TableHeaderRowspanColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_header_rowspan_colspan", goldenHeaderRowspanColspan().renderTable(t))
}

func TestGolden_StreamHeaderRowspanColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_header_rowspan_colspan", goldenHeaderRowspanColspan().renderStream(t))
}

func TestGolden_TableHeaderWiderThanRows(t *testing.T) {
	testutil.AssertGolden(t, "common_header_wider_than_rows", goldenHeaderWiderThanRows().renderTable(t))
}

func TestGolden_StreamHeaderWiderThanRows(t *testing.T) {
	testutil.AssertGolden(t, "common_header_wider_than_rows", goldenHeaderWiderThanRows().renderStream(t))
}

func TestGolden_TableHeaderlessColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_headerless_colspan", goldenHeaderlessColspan().renderTable(t))
}

func TestGolden_StreamHeaderlessColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_headerless_colspan", goldenHeaderlessColspan().renderStream(t))
}

func TestGolden_TableInvalidUtf8(t *testing.T) {
	testutil.AssertGolden(t, "common_invalid_utf8", goldenInvalidUtf8().renderTable(t))
}

func TestGolden_StreamInvalidUtf8(t *testing.T) {
	testutil.AssertGolden(t, "common_invalid_utf8", goldenInvalidUtf8().renderStream(t))
}

func TestGolden_TableLongValue(t *testing.T) {
	testutil.AssertGolden(t, "table_long_value", goldenLongValue().renderTable(t))
}

func TestGolden_StreamLongValue(t *testing.T) {
	testutil.AssertGolden(t, "stream_long_value", goldenLongValue().renderStream(t))
}

func TestGolden_TableMaxWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width", goldenMaxWidth().renderTable(t))
}

func TestGolden_StreamMaxWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width", goldenMaxWidth().renderStream(t))
}

func TestGolden_TableMaxWidthCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width_cjk", goldenMaxWidthCJK().renderTable(t))
}

func TestGolden_StreamMaxWidthCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width_cjk", goldenMaxWidthCJK().renderStream(t))
}

func TestGolden_TableMaxWidthHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width_header", goldenMaxWidthHeader().renderTable(t))
}

func TestGolden_StreamMaxWidthHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width_header", goldenMaxWidthHeader().renderStream(t))
}

func TestGolden_TableMaxWidthMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width_multiline", goldenMaxWidthMultiline().renderTable(t))
}

func TestGolden_StreamMaxWidthMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_max_width_multiline", goldenMaxWidthMultiline().renderStream(t))
}

func TestGolden_TableMultilineCRLF(t *testing.T) {
	testutil.AssertGolden(t, "common_multiline_crlf", goldenMultilineCRLF().renderTable(t))
}

func TestGolden_StreamMultilineCRLF(t *testing.T) {
	testutil.AssertGolden(t, "common_multiline_crlf", goldenMultilineCRLF().renderStream(t))
}

func TestGolden_TableMultilineCell(t *testing.T) {
	testutil.AssertGolden(t, "common_multiline_cell", goldenMultilineCell().renderTable(t))
}

func TestGolden_StreamMultilineCell(t *testing.T) {
	testutil.AssertGolden(t, "common_multiline_cell", goldenMultilineCell().renderStream(t))
}

func TestGolden_TableMultilineHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_multiline_header", goldenMultilineHeader().renderTable(t))
}

func TestGolden_StreamMultilineHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_multiline_header", goldenMultilineHeader().renderStream(t))
}

func TestGolden_TableNilInNumeric(t *testing.T) {
	testutil.AssertGolden(t, "common_nil_in_numeric", goldenNilInNumeric().renderTable(t))
}

func TestGolden_StreamNilInNumeric(t *testing.T) {
	testutil.AssertGolden(t, "common_nil_in_numeric", goldenNilInNumeric().renderStream(t))
}

func TestGolden_TablePadding(t *testing.T) {
	testutil.AssertGolden(t, "common_padding", goldenPadding().renderTable(t))
}

func TestGolden_StreamPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_padding", goldenPadding().renderStream(t))
}

func TestGolden_TablePaddingMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_padding_multiline", goldenPaddingMultiline().renderTable(t))
}

func TestGolden_StreamPaddingMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_padding_multiline", goldenPaddingMultiline().renderStream(t))
}

func TestGolden_TablePaddingZero(t *testing.T) {
	testutil.AssertGolden(t, "common_padding_zero", goldenPaddingZero().renderTable(t))
}

func TestGolden_StreamPaddingZero(t *testing.T) {
	testutil.AssertGolden(t, "common_padding_zero", goldenPaddingZero().renderStream(t))
}

func TestGolden_TablePlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder", goldenPlaceholder().renderTable(t))
}

func TestGolden_StreamPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder", goldenPlaceholder().renderStream(t))
}

func TestGolden_TablePlaceholderFixedWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_fixed_width", goldenPlaceholderFixedWidth().renderTable(t))
}

func TestGolden_StreamPlaceholderFixedWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_fixed_width", goldenPlaceholderFixedWidth().renderStream(t))
}

func TestGolden_TablePlaceholderTransformerTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_transformer_truncate", goldenPlaceholderTransformerTruncate().renderTable(t))
}

func TestGolden_StreamPlaceholderTransformerTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_transformer_truncate", goldenPlaceholderTransformerTruncate().renderStream(t))
}

func TestGolden_TablePlaceholderWideBytes(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_wide_bytes", goldenPlaceholderWideBytes().renderTable(t))
}

func TestGolden_StreamPlaceholderWideBytes(t *testing.T) {
	testutil.AssertGolden(t, "common_placeholder_wide_bytes", goldenPlaceholderWideBytes().renderStream(t))
}

func TestGolden_TableRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "common_ragged_rows", goldenRaggedRows().renderTable(t))
}

func TestGolden_StreamRaggedRows(t *testing.T) {
	testutil.AssertGolden(t, "common_ragged_rows", goldenRaggedRows().renderStream(t))
}

func TestGolden_TableRowsOnly(t *testing.T) {
	testutil.AssertGolden(t, "common_rows_only", goldenRowsOnly().renderTable(t))
}

func TestGolden_StreamRowsOnly(t *testing.T) {
	testutil.AssertGolden(t, "common_rows_only", goldenRowsOnly().renderStream(t))
}

func TestGolden_TableRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan", goldenRowspan().renderTable(t))
}

func TestGolden_StreamRowspan(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan", goldenRowspan().renderStream(t))
}

func TestGolden_TableRowspanAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_align", goldenRowspanAlign().renderTable(t))
}

func TestGolden_StreamRowspanAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_align", goldenRowspanAlign().renderStream(t))
}

func TestGolden_TableRowspanAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_attr", goldenRowspanAttr(t).renderTable(t))
}

func TestGolden_StreamRowspanAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_attr", goldenRowspanAttr(t).renderStream(t))
}

func TestGolden_TableRowspanAutoFit(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_autofit", goldenRowspanAutoFit(t).renderTable(t))
}

func TestGolden_StreamRowspanAutoFit(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_autofit", goldenRowspanAutoFit(t).renderStream(t))
}

func TestGolden_TableRowspanCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_caption", goldenRowspanCaption().renderTable(t))
}

func TestGolden_StreamRowspanCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_caption", goldenRowspanCaption().renderStream(t))
}

func TestGolden_TableRowspanColspanBoundary(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_colspan_boundary", goldenRowspanColspanBoundary().renderTable(t))
}

func TestGolden_StreamRowspanColspanBoundary(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_colspan_boundary", goldenRowspanColspanBoundary().renderStream(t))
}

func TestGolden_TableRowspanColspanEdge(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_colspan_edge", goldenRowspanColspanEdge().renderTable(t))
}

func TestGolden_StreamRowspanColspanEdge(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_colspan_edge", goldenRowspanColspanEdge().renderStream(t))
}

func TestGolden_TableRowspanMissingKinds(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_missing_kinds", goldenRowspanMissingKinds().renderTable(t))
}

func TestGolden_StreamRowspanMissingKinds(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_missing_kinds", goldenRowspanMissingKinds().renderStream(t))
}

func TestGolden_TableRowspanPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_padding", goldenRowspanPadding().renderTable(t))
}

func TestGolden_StreamRowspanPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_padding", goldenRowspanPadding().renderStream(t))
}

func TestGolden_TableRowspanPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_placeholder", goldenRowspanPlaceholder().renderTable(t))
}

func TestGolden_StreamRowspanPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_placeholder", goldenRowspanPlaceholder().renderStream(t))
}

func TestGolden_TableRowspanScope(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_scope", goldenRowspanScope().renderTable(t))
}

func TestGolden_StreamRowspanScope(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_scope", goldenRowspanScope().renderStream(t))
}

func TestGolden_TableRowspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_transformer", goldenRowspanTransformer().renderTable(t))
}

func TestGolden_StreamRowspanTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_transformer", goldenRowspanTransformer().renderStream(t))
}

func TestGolden_TableRowspanTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_truncate", goldenRowspanTruncate().renderTable(t))
}

func TestGolden_StreamRowspanTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_truncate", goldenRowspanTruncate().renderStream(t))
}

func TestGolden_TableRowspanWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_width", goldenRowspanWidth().renderTable(t))
}

func TestGolden_StreamRowspanWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_rowspan_width", goldenRowspanWidth().renderStream(t))
}

func TestGolden_TableSingleCell(t *testing.T) {
	testutil.AssertGolden(t, "common_single_cell", goldenSingleCell().renderTable(t))
}

func TestGolden_StreamSingleCell(t *testing.T) {
	testutil.AssertGolden(t, "common_single_cell", goldenSingleCell().renderStream(t))
}

func TestGolden_TableSingleColumn(t *testing.T) {
	testutil.AssertGolden(t, "table_single_column", goldenSingleColumn().renderTable(t))
}

func TestGolden_StreamSingleColumn(t *testing.T) {
	testutil.AssertGolden(t, "stream_single_column", goldenSingleColumn().renderStream(t))
}

func TestGolden_TableSpanLimit(t *testing.T) {
	testutil.AssertGolden(t, "common_span_limit", goldenSpanLimit().renderTable(t))
}

func TestGolden_StreamSpanLimit(t *testing.T) {
	testutil.AssertGolden(t, "common_span_limit", goldenSpanLimit().renderStream(t))
}

func TestGolden_TableSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "table_special_chars", goldenSpecialChars().renderTable(t))
}

func TestGolden_StreamSpecialChars(t *testing.T) {
	testutil.AssertGolden(t, "stream_special_chars", goldenSpecialChars().renderStream(t))
}

func TestGolden_TableStackedHeader(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header", goldenStackedHeader().renderTable(t))
}

func TestGolden_StreamStackedHeaderStack(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header", goldenStackedHeader().renderStream(t))
}

func TestGolden_TableStackedHeaderNested(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header_nested", goldenStackedHeaderNested().renderTable(t))
}

func TestGolden_StreamStackedHeaderNested(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header_nested", goldenStackedHeaderNested().renderStream(t))
}

func TestGolden_TableStackedHeaderWideLabel(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header_wide_label", goldenStackedHeaderWideLabel().renderTable(t))
}

func TestGolden_StreamStackedHeaderWideLabel(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header_wide_label", goldenStackedHeaderWideLabel().renderStream(t))
}

func TestGolden_TableStackedHeaderWideLabelFixed(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header_wide_label_fixed", goldenStackedHeaderWideLabelFixed().renderTable(t))
}

func TestGolden_StreamStackedHeaderWideLabelFixed(t *testing.T) {
	testutil.AssertGolden(t, "common_stacked_header_wide_label_fixed", goldenStackedHeaderWideLabelFixed().renderStream(t))
}

func TestGolden_TableStyleASCII(t *testing.T) {
	testutil.AssertGolden(t, "table_style_ascii", goldenStyleASCII().renderTable(t))
}

func TestGolden_StreamStyleASCII(t *testing.T) {
	testutil.AssertGolden(t, "stream_style_ascii", goldenStyleASCII().renderStream(t))
}

func TestGolden_TableStyleBorderless(t *testing.T) {
	testutil.AssertGolden(t, "table_style_borderless", goldenStyleBorderless().renderTable(t))
}

func TestGolden_StreamStyleBorderless(t *testing.T) {
	testutil.AssertGolden(t, "stream_style_borderless", goldenStyleBorderless().renderStream(t))
}

func TestGolden_TableStyleColored(t *testing.T) {
	testutil.AssertGolden(t, "table_style_colored", goldenStyleColored(t).renderTable(t))
}

func TestGolden_StreamStyleColored(t *testing.T) {
	testutil.AssertGolden(t, "stream_style_colored", goldenStyleColored(t).renderStream(t))
}

func TestGolden_TableStyleDouble(t *testing.T) {
	testutil.AssertGolden(t, "common_style_double", goldenStyleDouble().renderTable(t))
}

func TestGolden_StreamStyleDouble(t *testing.T) {
	testutil.AssertGolden(t, "common_style_double", goldenStyleDouble().renderStream(t))
}

func TestGolden_TableStyleHeavy(t *testing.T) {
	testutil.AssertGolden(t, "common_style_heavy", goldenStyleHeavy().renderTable(t))
}

func TestGolden_StreamStyleHeavy(t *testing.T) {
	testutil.AssertGolden(t, "common_style_heavy", goldenStyleHeavy().renderStream(t))
}

func TestGolden_TableStyleLight(t *testing.T) {
	testutil.AssertGolden(t, "common_style_light", goldenStyleLight().renderTable(t))
}

func TestGolden_StreamStyleLight(t *testing.T) {
	testutil.AssertGolden(t, "common_style_light", goldenStyleLight().renderStream(t))
}

func TestGolden_TableStyleNoBodyHorizon(t *testing.T) {
	testutil.AssertGolden(t, "common_style_no_body_horizon", goldenStyleNoBodyHorizon().renderTable(t))
}

func TestGolden_StreamStyleNoBodyHorizon(t *testing.T) {
	testutil.AssertGolden(t, "common_style_no_body_horizon", goldenStyleNoBodyHorizon().renderStream(t))
}

func TestGolden_TableStyleNoBodyHorizonColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_style_no_body_horizon_colspan", goldenStyleNoBodyHorizonColspan().renderTable(t))
}

func TestGolden_StreamStyleNoBodyHorizonColspan(t *testing.T) {
	testutil.AssertGolden(t, "common_style_no_body_horizon_colspan", goldenStyleNoBodyHorizonColspan().renderStream(t))
}

func TestGolden_TableStyleRounded(t *testing.T) {
	testutil.AssertGolden(t, "common_style_rounded", goldenStyleRounded().renderTable(t))
}

func TestGolden_StreamStyleRounded(t *testing.T) {
	testutil.AssertGolden(t, "common_style_rounded", goldenStyleRounded().renderStream(t))
}

func TestGolden_TableTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer", goldenTransformer().renderTable(t))
}

func TestGolden_StreamTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer", goldenTransformer().renderStream(t))
}

func TestGolden_TableTransformerColumnOverride(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer_column_override", goldenTransformerColumnOverride(t).renderTable(t))
}

func TestGolden_StreamTransformerColumnOverride(t *testing.T) {
	testutil.AssertGolden(t, "common_transformer_column_override", goldenTransformerColumnOverride(t).renderStream(t))
}

func TestGolden_TableTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate", goldenTruncate().renderTable(t))
}

func TestGolden_StreamTruncate(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate", goldenTruncate().renderStream(t))
}

func TestGolden_TableTruncateCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_cjk", goldenTruncateCJK().renderTable(t))
}

func TestGolden_StreamTruncateCJK(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_cjk", goldenTruncateCJK().renderStream(t))
}

func TestGolden_TableTruncateFittingLines(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_fitting_lines", goldenTruncateFittingLines().renderTable(t))
}

func TestGolden_StreamTruncateFittingLines(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_fitting_lines", goldenTruncateFittingLines().renderStream(t))
}

func TestGolden_TableTruncateMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_multiline", goldenTruncateMultiline().renderTable(t))
}

func TestGolden_StreamTruncateMultiline(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_multiline", goldenTruncateMultiline().renderStream(t))
}

func TestGolden_TableTruncateToEllipsis(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_to_ellipsis", goldenTruncateToEllipsis().renderTable(t))
}

func TestGolden_StreamTruncateToEllipsis(t *testing.T) {
	testutil.AssertGolden(t, "common_truncate_to_ellipsis", goldenTruncateToEllipsis().renderStream(t))
}

func TestGolden_TableTypeEmptyNil(t *testing.T) {
	testutil.AssertGolden(t, "common_type_empty_nil", goldenTypeEmptyNil().renderTable(t))
}

func TestGolden_StreamTypeEmptyNil(t *testing.T) {
	testutil.AssertGolden(t, "common_type_empty_nil", goldenTypeEmptyNil().renderStream(t))
}

func TestGolden_TableTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "common_type_float", goldenTypeFloat().renderTable(t))
}

func TestGolden_StreamTypeFloat(t *testing.T) {
	testutil.AssertGolden(t, "common_type_float", goldenTypeFloat().renderStream(t))
}

func TestGolden_TableTypeMixed(t *testing.T) {
	testutil.AssertGolden(t, "table_type_mixed", goldenTypeMixed().renderTable(t))
}

func TestGolden_StreamTypeMixed(t *testing.T) {
	testutil.AssertGolden(t, "stream_type_mixed", goldenTypeMixed().renderStream(t))
}

func TestGolden_TableTypePointer(t *testing.T) {
	testutil.AssertGolden(t, "common_type_pointer", goldenTypePointer().renderTable(t))
}

func TestGolden_StreamTypePointer(t *testing.T) {
	testutil.AssertGolden(t, "common_type_pointer", goldenTypePointer().renderStream(t))
}

func TestGolden_TableTypeSlice(t *testing.T) {
	testutil.AssertGolden(t, "table_type_slice", goldenTypeSlice().renderTable(t))
}

func TestGolden_StreamTypeSlice(t *testing.T) {
	testutil.AssertGolden(t, "stream_type_slice", goldenTypeSlice().renderStream(t))
}

func TestGolden_TableTypeStringerError(t *testing.T) {
	testutil.AssertGolden(t, "common_type_stringer_error", goldenTypeStringerError().renderTable(t))
}

func TestGolden_StreamTypeStringerError(t *testing.T) {
	testutil.AssertGolden(t, "common_type_stringer_error", goldenTypeStringerError().renderStream(t))
}

func TestGolden_TableTypeTypedNil(t *testing.T) {
	testutil.AssertGolden(t, "common_type_typed_nil", goldenTypeTypedNil().renderTable(t))
}

func TestGolden_StreamTypeTypedNil(t *testing.T) {
	testutil.AssertGolden(t, "common_type_typed_nil", goldenTypeTypedNil().renderStream(t))
}

func TestGolden_TableValueEqualsPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_value_equals_placeholder", goldenValueEqualsPlaceholder().renderTable(t))
}

func TestGolden_StreamValueEqualsPlaceholder(t *testing.T) {
	testutil.AssertGolden(t, "common_value_equals_placeholder", goldenValueEqualsPlaceholder().renderStream(t))
}

func TestGolden_TableWideNumber(t *testing.T) {
	testutil.AssertGolden(t, "table_wide_number", goldenWideNumber().renderTable(t))
}

func TestGolden_StreamWideNumber(t *testing.T) {
	testutil.AssertGolden(t, "stream_wide_number", goldenWideNumber().renderStream(t))
}

func TestGolden_TableWidthAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_width_align", goldenWidthAlign().renderTable(t))
}

func TestGolden_StreamWidthAlign(t *testing.T) {
	testutil.AssertGolden(t, "common_width_align", goldenWidthAlign().renderStream(t))
}

func TestGolden_TableWidthAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_width_attr", goldenWidthAttr(t).renderTable(t))
}

func TestGolden_StreamWidthAttr(t *testing.T) {
	testutil.AssertGolden(t, "common_width_attr", goldenWidthAttr(t).renderStream(t))
}

func TestGolden_TableWidthCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_width_caption", goldenWidthCaption().renderTable(t))
}

func TestGolden_StreamWidthCaption(t *testing.T) {
	testutil.AssertGolden(t, "common_width_caption", goldenWidthCaption().renderStream(t))
}

func TestGolden_TableWidthFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_width_footer", goldenWidthFooter().renderTable(t))
}

func TestGolden_StreamWidthFooter(t *testing.T) {
	testutil.AssertGolden(t, "common_width_footer", goldenWidthFooter().renderStream(t))
}

func TestGolden_TableWidthPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_width_padding", goldenWidthPadding().renderTable(t))
}

func TestGolden_StreamWidthPadding(t *testing.T) {
	testutil.AssertGolden(t, "common_width_padding", goldenWidthPadding().renderStream(t))
}

func TestGolden_TableWidthTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_width_transformer", goldenWidthTransformer().renderTable(t))
}

func TestGolden_StreamWidthTransformer(t *testing.T) {
	testutil.AssertGolden(t, "common_width_transformer", goldenWidthTransformer().renderStream(t))
}

func TestGolden_TableZeroWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_zero_width", goldenZeroWidth().renderTable(t))
}

func TestGolden_StreamZeroWidth(t *testing.T) {
	testutil.AssertGolden(t, "common_zero_width", goldenZeroWidth().renderStream(t))
}

func TestGolden_StreamAutoFit(t *testing.T) {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 24 }
	t.Cleanup(func() { terminalWidth = restore })
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAutoFit(),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("xxxxx"), table.Any(strings.Repeat("y", 40))},
			{table.String("z"), table.Any(strings.Repeat("w", 20))},
		},
	}
	testutil.AssertGolden(t, "stream_autofit", input.renderStream(t))
}

func TestGolden_StreamAutoFitNoRows(t *testing.T) {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restore })
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAutoFit(),
			WithHeader([]string{"A very long label", "B very long label"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "0"}}
			}),
		},
	}
	testutil.AssertGolden(t, "stream_autofit_no_rows", input.renderStream(t))
}

func TestGolden_StreamFrozenOverflow(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"a"}),
			WithWidth(Columns(0), 1),
		},
		rows: [][]table.Value{
			{table.Any("x")},
			{table.Any("\u3042")},
			{table.Any("y")},
		},
	}
	testutil.AssertGolden(t, "stream_frozen_overflow", input.renderStream(t))
}

func TestGolden_StreamFrozenZeroWidth(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"", "B"}),
			WithPlaceholder(AllColumns(), ""),
		},
		rows: [][]table.Value{
			{table.String(""), table.String("x")},
			{table.String("wide"), table.String("y")},
		},
	}
	testutil.AssertGolden(t, "stream_frozen_zero_width", input.renderStream(t))
}

func TestGolden_StreamRowspanNumeric(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithHeader([]string{"ID", "Name"}),
		},
		rows: [][]table.Value{
			{table.Int(100), table.String("a")},
			{table.Int(100), table.String("b")},
			{table.Int(200), table.String("c")},
			{table.Int(300), table.String("d")},
		},
	}
	testutil.AssertGolden(t, "stream_rowspan_numeric", input.renderStream(t))
}

func TestGolden_StreamSingleRow(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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
			WithStyle(StyleLight),
			WithHeader([]string{
				"i", "i8", "i16", "i32", "i64",
				"u", "u8", "u16", "u32", "u64",
			}),
		},
		rows: [][]table.Value{
			{
				table.Int(int(-1)), table.Int8(int8(-2)), table.Int16(int16(-3)), table.Int32(int32(-4)), table.Int64(int64(-5)),
				table.Uint(uint(1)), table.Uint8(uint8(2)), table.Uint16(uint16(3)), table.Uint32(uint32(4)), table.Uint64(uint64(5)),
			},
		},
	}
	testutil.AssertGolden(t, "common_type_integer", input.renderStream(t))
}

func TestGolden_TableAutoFit(t *testing.T) {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 24 }
	t.Cleanup(func() { terminalWidth = restore })
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAutoFit(),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("xxxxx"), table.Any(strings.Repeat("y", 40))},
		},
	}
	testutil.AssertGolden(t, "table_autofit", input.renderTable(t))
}

func TestGolden_TableNoHeaderRagged(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Int(1)},
			{table.String("b")},
		},
	}
	testutil.AssertGolden(t, "table_no_header_ragged", input.renderTable(t))
}

func TestGolden_TableTypeInteger(t *testing.T) {
	input := renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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

func goldenAlignAttrPaddingTransformerTruncate(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(1), 5),
			WithPadding(Columns(1), 2, 1),
			WithAlign(ScopeBody, Columns(1), AlignRight),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if v.AsAny() == "raw" {
					return "transformed", nil
				}
				return "", nil
			}),
			WithTruncate(Columns(1)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("y"), table.String("ok")},
		},
	}
}

func goldenAlignAttrPlaceholder(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithPlaceholder(AllColumns(), "N/A"),
			WithAlign(ScopeBody, Columns(1), AlignRight),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenAlignMultiline() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignCenter),
			WithHeader([]string{"ID", "Lines"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.String("short\nlonger-text\nx")},
			{table.Int(2), table.String("only")},
		},
	}
}

func goldenAlignRow() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(0), AlignRight),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignCenter),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(2), AlignLeft),
			WithHeader([]string{"R", "C", "L"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("b"), table.Int(1)},
			{table.String("longer"), table.String("y"), table.Int(22)},
			{table.String("x"), table.String("longest"), table.Int(333)},
		},
	}
}

func goldenAlignScope() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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

func goldenAllPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.Any(nil), table.Any(nil), table.Any(nil)},
			{table.Any(nil), table.Any(nil), table.Any(nil)},
		},
	}
}

func goldenAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	style := StyleLight
	style.Border.Attr = NewAttr(CodeFaint)
	style.Content = ContentStyle{
		Header:  NewAttr(CodeFgCyan, CodeBold),
		Body:    NewAttr(CodeItalic),
		Footer:  NewAttr(CodeFgYellow),
		Caption: NewAttr(CodeUnderline),
	}
	return renderInput{
		opts: []Option{
			WithStyle(style),
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
			WithCaption("caption", CaptionDefault),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
			WithTransformer(Columns(0), func(v table.Value) (string, *Attr) {
				if s, ok := v.AsAny().(string); ok && s == "bar" {
					return "", NewAttr(CodeFgGreen)
				}
				return "", nil
			}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenAttrBandPlaceholder(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Name", "Value"}, []string{"Sub"}),
			WithFooter(func() [][]string {
				return [][]string{{"total"}}
			}),
			WithAttr(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenAttrPlaceholder(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Name", "Value"}),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Any(nil)},
		},
	}
}

func goldenAttrScope(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
			WithAttr(ScopeFooter, Columns(0, 1), ColorFgYellow),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenAutoFitAlign(t *testing.T) renderInput {
	restoreW := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restoreW })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithAutoFit(),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("yy")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenAutoFitAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	restoreW := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restoreW })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithAutoFit(),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("x")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenAutoFitCaption(t *testing.T) renderInput {
	restoreW := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restoreW })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithAutoFit(),
			WithCaption("cap", CaptionBottom),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("x")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenAutoFitFits(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 80 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAutoFit(),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("xxxxx"), table.String("yyyyy")},
		},
	}
}

func goldenAutoFitPadding(t *testing.T) renderInput {
	restoreW := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restoreW })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithAutoFit(),
			WithPadding(Columns(1), 3, 0),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("x")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenAutoFitPlaceholder(t *testing.T) renderInput {
	restoreW := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restoreW })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithAutoFit(),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.Any(nil)},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenAutoFitRowspan(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 30 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithAutoFit(),
		},
		rows: [][]table.Value{
			{table.String("same-and-rather-long-label"), table.Int(1)},
			{table.String("same-and-rather-long-label"), table.Int(2)},
			{table.String("other"), table.Int(3)},
		},
	}
}

func goldenAutoFitTransformer(t *testing.T) renderInput {
	restoreW := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restoreW })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithAutoFit(),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil
				}
				return "", nil
			}),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("raw")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenAutoFitTruncate(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 24 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAutoFit(),
			WithTruncate(Columns(1)),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("xxxxx"), table.Any(strings.Repeat("y", 20))},
		},
	}
}

func goldenAutoFitWithWidth(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 24 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithAutoFit(),
			WithWidth(Columns(0), 3),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("xxxxx"), table.Any(strings.Repeat("y", 20))},
		},
	}
}

func goldenBandRowspanColspanBoundary() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader(
				[]string{"X", "A"},
				[]string{"A", "A"},
			),
			WithFooter(func() [][]string {
				return [][]string{{"A", "A"}, {"X", "A"}}
			}),
			WithRowspan(ScopeHeader|ScopeFooter, Columns(1)),
			WithColspan(ScopeHeader|ScopeFooter, Columns(0, 1)),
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
			WithStyle(StyleLight),
			WithHeader([]string{"日本語", "ASCII"}),
		},
		rows: [][]table.Value{
			{table.String("あいう"), table.String("abc")},
			{table.String("日本"), table.String("longer-text")},
			{table.String("テスト"), table.String("x")},
		},
	}
}

func goldenCaption() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCaption("Table 1", CaptionDefault),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Int(1)},
			{table.String("y"), table.Int(2)},
		},
	}
}

func goldenCaptionTop() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCaption("summary", CaptionTop),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
		},
	}
}

func goldenColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B", "C"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenColspanAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(0), AlignCenter),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenColspanAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenColspanAutoFit(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithAutoFit(),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("a fairly long value")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenColspanCaption() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithCaption("cap", CaptionBottom),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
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

func goldenColspanPadding() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithPadding(Columns(1), 3, 0),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("q"), table.String("q")},
		},
	}
}

func goldenColspanPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenColspanScope() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Group", "Group", "Value"}),
			WithColspan(ScopeBody, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("A"), table.Int(1)},
			{table.String("B"), table.String("B"), table.Int(2)},
		},
	}
}

func goldenColspanTransformerAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1, 2)),
			WithTransformer(Columns(1, 2), func(_ table.Value) (string, *Attr) {
				return "", ColorFgRed
			}),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("x"), table.String("x")},
			{table.String("h"), table.String("y"), table.String("z")},
		},
	}
}

func goldenColspanTruncate() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1)),
			WithWidth(AllColumns(), 5),
			WithTruncate(AllColumns()),
		},
		rows: [][]table.Value{
			{table.String("a longer value"), table.String("a longer value")},
			{table.String("a long value"), table.String("q")},
		},
	}
}

func goldenCompact() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Int(1)},
			{table.String("y"), table.Int(2)},
			{table.String("z"), table.Int(3)},
		},
	}
}

func goldenCompactAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
			{table.String("carol"), table.Int(1)},
		},
	}
}

func goldenCompactAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCompactAutoFit(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithAutoFit(),
		},
		rows: [][]table.Value{
			{table.String("a fairly long value"), table.String("a fairly long value")},
			{table.String("another long one"), table.String("z")},
		},
	}
}

func goldenCompactCaption() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithCaption("cap", CaptionBottom),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCompactColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("p"), table.String("q")},
			{table.String("m"), table.String("n"), table.String("n")},
		},
	}
}

func goldenCompactFooter() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenCompactMultiline() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
			WithHeader([]string{"ID", "Data"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.String("a\nb")},
			{table.Int(2), table.String("c")},
			{table.Int(3), table.String("d\ne\nf")},
		},
	}
}

func goldenCompactPadding() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
			WithPadding(Columns(1), 2, 2),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Int(1)},
			{table.String("y"), table.Int(2)},
			{table.String("z"), table.Int(3)},
		},
	}
}

func goldenCompactPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.Any(nil), table.String("q")},
		},
	}
}

func goldenCompactRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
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

func goldenCompactTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil
				}
				return "", nil
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenCompactTruncate() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithCompact(),
			WithWidth(Columns(1), 5),
			WithTruncate(Columns(1)),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("a long value")},
			{table.String("y"), table.String("short")},
		},
	}
}

func goldenCompactWidth() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithCompact(),
			WithWidth(Columns(1), 5),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("a long value")},
			{table.String("y"), table.String("short")},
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

func goldenEmpty() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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
			WithStyle(StyleLight),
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

func goldenFlagWidth() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"W", "T"}),
			WithWidth(Columns(0), 2),
			WithWidth(Columns(1), 4),
			WithTruncate(Columns(1)),
		},
		rows: [][]table.Value{
			{table.String("🇯🇵🇺🇸"), table.String("🇯🇵🇺🇸x")},
		},
	}
}

func goldenFooter() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
			WithFooter(func() [][]string {
				return [][]string{{"sum", "", "9"}}
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y"), table.Int(1)},
			{table.String("p"), table.String("q"), table.Int(8)},
		},
	}
}

func goldenFooterEmptyBody() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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
			WithStyle(StyleLight),
			WithFooter(func() [][]string {
				return [][]string{{"Total", "300"}}
			}),
		},
	}
}

func goldenFooterPadding() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
			WithPadding(Columns(1), 3, 0),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("y")},
			{table.String("p"), table.String("q")},
		},
	}
}

func goldenFooterPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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

func goldenFooterTruncate() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
			WithWidth(Columns(0), 5),
			WithTruncate(Columns(0)),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("x")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenHeaderOnly() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B", "C"}),
		},
	}
}

func goldenHeaderRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader(
				[]string{"Region", "Env", "Tier"},
				[]string{"Region", "Env", "Kind"},
			),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
		},
		rows: [][]table.Value{
			{table.String("jp"), table.String("prod"), table.String("web")},
			{table.String("jp"), table.String("prod"), table.String("db")},
		},
	}
}

func goldenHeaderRowspanColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader(
				[]string{"Group", "Group", "Val"},
				[]string{"Group", "Group", "Val"},
			),
			WithFooter(func() [][]string {
				return [][]string{{"Sum", "Sum", "3"}, {"Sum", "Sum", "3"}}
			}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("b"), table.Int(1)},
			{table.String("a"), table.String("b"), table.Int(2)},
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

func goldenHeaderlessColspan() renderInput {
	return renderInput{
		opts: []Option{
			WithColspan(ScopeBody, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("A")},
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

func goldenMaxWidth() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 15),
			WithHeader([]string{"Name", "Description"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String("short")},
			{table.String("bob"), table.String("this is a longer description")},
		},
	}
}

func goldenMaxWidthCJK() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 8),
			WithHeader([]string{"Label", "日本語"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("あいうえおかきくけこ")},
		},
	}
}

func goldenMaxWidthHeader() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(0), 5),
			WithWidth(Columns(1), 5),
			WithHeader([]string{"LongHeader", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("ab"), table.String("xy")},
			{table.String("cdef"), table.String("z")},
		},
	}
}

func goldenMaxWidthMultiline() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 10),
			WithHeader([]string{"ID", "Data"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.String("line1\nthis-is-a-long-line2")},
			{table.Int(2), table.String("short")},
		},
	}
}

func goldenMultilineCRLF() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"line"}),
		},
		rows: [][]table.Value{
			{table.String("a\r\nb\nc\rd")},
		},
	}
}

func goldenMultilineCell() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"single", "double", "triple"}),
		},
		rows: [][]table.Value{
			{table.String("one"), table.String("a\nb"), table.String("x\ny\nz")},
			{table.String("two\nlines"), table.String("p"), table.String("q\nr")},
		},
	}
}

func goldenMultilineHeader() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"single", "two\nlines", "three\nlines\nhere"}),
		},
		rows: [][]table.Value{
			{table.String("a"), table.String("b"), table.String("c")},
			{table.String("d"), table.String("e"), table.String("f")},
		},
	}
}

func goldenNilInNumeric() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Any(nil)},
			{table.String("carol"), table.Int(99999)},
		},
	}
}

func goldenPadding() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithPadding(Columns(1), 3, 3),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Int(1)},
			{table.String("y"), table.Int(2)},
		},
	}
}

func goldenPaddingMultiline() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithPadding(Columns(1), 3, 3),
			WithHeader([]string{"ID", "Lines"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.String("a\nb\nc")},
			{table.Int(2), table.String("x")},
		},
	}
}

func goldenPaddingZero() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithPadding(Columns(0), 0, 0),
			WithPadding(Columns(1), 0, 0),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Int(1)},
			{table.String("y"), table.Int(2)},
		},
	}
}

func goldenPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("")},
			{table.Any(nil), table.String("y")},
		},
	}
}

func goldenPlaceholderFixedWidth() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithPlaceholder(AllColumns(), "N/A"),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(1), 2),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("")},
		},
	}
}

func goldenPlaceholderTransformerTruncate() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithPlaceholder(AllColumns(), "missing"),
			WithWidth(Columns(1), 4),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if v.AsAny() == "raw" {
					return "replacement", nil
				}
				return "", nil
			}),
			WithTruncate(Columns(1)),
		},
		rows: [][]table.Value{
			{table.String("empty"), table.String("")},
			{table.String("nil"), table.Any(nil)},
			{table.String("raw"), table.String("raw")},
		},
	}
}

func goldenPlaceholderWideBytes() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithPlaceholder(AllColumns(), "\u2014"),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.Any(nil)},
			{table.String("y"), table.String("z")},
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

func goldenRowsOnly() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
		},
		rows: [][]table.Value{
			{table.String("a"), table.Int(1)},
			{table.String("b"), table.Int(2)},
		},
	}
}

func goldenRowspan() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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
			WithStyle(StyleLight),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
			WithHeader([]string{"Group", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.Int(100)},
			{table.String("A"), table.Int(200)},
			{table.String("B"), table.Int(300)},
		},
	}
}

func goldenRowspanAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenRowspanAutoFit(t *testing.T) renderInput {
	restore := terminalWidth
	terminalWidth = func(io.Writer) int { return 20 }
	t.Cleanup(func() { terminalWidth = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithAutoFit(),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("a fairly long value")},
			{table.String("g"), table.String("another long one")},
		},
	}
}

func goldenRowspanCaption() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithCaption("cap", CaptionBottom),
		},
		rows: [][]table.Value{
			{table.String("s"), table.String("s")},
			{table.String("s"), table.String("s")},
		},
	}
}

func goldenRowspanColspanBoundary() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"c0", "c1", "c2"}),
			WithRowspan(ScopeBody, Columns(1, 2)),
			WithColspan(ScopeBody, Columns(0, 1, 2)),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("A"), table.String("A")},
			{table.String("X"), table.String("A"), table.String("A")},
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

func goldenRowspanPadding() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithPadding(Columns(1), 2, 2),
			WithHeader([]string{"Group", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("A"), table.String("x")},
			{table.String("A"), table.String("y")},
			{table.String("B"), table.String("z")},
		},
	}
}

func goldenRowspanPlaceholder() renderInput {
	return renderInput{
		opts: []Option{
			WithHeader([]string{"A", "B", "C"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithPlaceholder(AllColumns(), "-"),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String(""), table.String("x")},
			{table.String("g"), table.String(""), table.String("y")},
			{table.String(""), table.String(""), table.String("")},
		},
	}
}

func goldenRowspanScope() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Env", "Tier"}, []string{"Env", "Tier"}),
			WithRowspan(ScopeBody, Columns(0)),
		},
		rows: [][]table.Value{
			{table.String("prod"), table.String("web")},
			{table.String("prod"), table.String("db")},
			{table.String("dev"), table.String("web")},
		},
	}
}

func goldenRowspanTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(1)),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil
				}
				return "", nil
			}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("raw")},
			{table.String("p"), table.String("raw")},
			{table.String("q"), table.String("z")},
		},
	}
}

func goldenRowspanTruncate() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithWidth(Columns(1), 5),
			WithTruncate(Columns(1)),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("a long value")},
			{table.String("g"), table.String("short")},
		},
	}
}

func goldenRowspanWidth() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
			WithWidth(Columns(1), 6),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("g"), table.String("a long value")},
			{table.String("g"), table.String("short")},
			{table.String("h"), table.String("x")},
		},
	}
}

func goldenSingleCell() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"only"}),
		},
		rows: [][]table.Value{
			{table.String("v")},
		},
	}
}

func goldenSingleColumn() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"x"}),
		},
		rows: [][]table.Value{
			{table.String("a")},
			{table.String("bb")},
			{table.String("ccc")},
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
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(cols...)),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(cols...)),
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
			{table.String("pipe"), table.String("|")},
			{table.String("backslash"), table.String("\\")},
			{table.String("ampersand"), table.String("&")},
			{table.String("asterisk"), table.String("*")},
			{table.String("underscore"), table.String("_")},
		},
	}
}

func goldenStackedHeader() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader(
				[]string{"Resources", "Resources", "Resources", "Resources", "ID"},
				[]string{"Network", "Network", "Security", "Security", "ID"},
				[]string{"VPC", "Subnet", "SG", "NACL", "ID"},
			),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2, 3)),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(4)),
		},
		rows: [][]table.Value{
			{table.String("vpc-1"), table.String("sub-1"), table.String("sg-1"), table.String("nacl-1"), table.String("i-001")},
			{table.String("vpc-2"), table.String("sub-2"), table.String("sg-2"), table.String("nacl-2"), table.String("i-002")},
		},
	}
}

func goldenStackedHeaderNested() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader(
				[]string{"Very long top label", "Very long top label", "Very long top label", "Very long top label", "ID"},
				[]string{"Mid label", "Mid label", "Other", "Other", "ID"},
				[]string{"a", "b", "c", "d", "ID"},
			),
			WithColspan(ScopeHeader, Columns(0, 1, 2, 3)),
		},
		rows: [][]table.Value{
			{table.Int(1), table.Int(2), table.Int(3), table.Int(4), table.String("x")},
		},
	}
}

func goldenStackedHeaderWideLabel() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader(
				[]string{"Availability zone", "Availability zone", "ID"},
				[]string{"Zone", "Z", "ID"},
			),
			WithColspan(ScopeHeader, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("us-east-1a"), table.String("a"), table.String("1")},
		},
	}
}

func goldenStackedHeaderWideLabelFixed() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader(
				[]string{"Availability zone", "Availability zone", "ID"},
				[]string{"Zone", "Z", "ID"},
			),
			WithColspan(ScopeHeader, Columns(0, 1)),
			WithWidth(Columns(0, 1), 4),
		},
		rows: [][]table.Value{
			{table.String("us-east-1a"), table.String("a"), table.String("1")},
		},
	}
}

func goldenStyleASCII() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleASCII),
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
			WithRowspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0)),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("foo"), table.Int(2)},
			{table.String("bar"), table.Int(3)},
		},
	}
}

func goldenStyleBorderless() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(Style{}),
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenStyleColored(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleColoredLight),
			WithHeader([]string{"Name", "Value"}),
			WithFooter(func() [][]string {
				return [][]string{{"total", "3"}}
			}),
			WithCaption("caption", CaptionDefault),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenStyleDouble() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleDouble),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenStyleHeavy() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleHeavy),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenStyleLight() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenStyleNoBodyHorizon() renderInput {
	style := StyleLight
	style.Border.Body = nil
	return renderInput{
		opts: []Option{
			WithStyle(style),
			WithHeader(
				[]string{"Group", "Group", "ID"},
				[]string{"A", "B", "ID"},
			),
			WithColspan(ScopeHeader, Columns(0, 1)),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1), table.String("x")},
			{table.String("bar"), table.Int(2), table.String("y")},
		},
	}
}

func goldenStyleNoBodyHorizonColspan() renderInput {
	style := StyleLight
	style.Border.Body = nil
	return renderInput{
		opts: []Option{
			WithStyle(style),
			WithColspan(ScopeHeader|ScopeBody|ScopeFooter, Columns(0, 1, 2)),
			WithHeader([]string{"A", "B", "C"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("x"), table.String("y")},
			{table.String("p"), table.String("p"), table.String("q")},
			{table.String("m"), table.String("n"), table.String("n")},
		},
	}
}

func goldenStyleRounded() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleRounded),
			WithHeader([]string{"Name", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("foo"), table.Int(1)},
			{table.String("bar"), table.Int(2)},
		},
	}
}

func goldenTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				n, ok := v.AsAny().(int)
				if !ok {
					return "", nil
				}
				if n >= 100 {
					return "high", ColorFgRed
				}
				return "", nil
			}),
			WithHeader([]string{"Name", "Score"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.Int(100)},
			{table.String("bob"), table.Int(99)},
		},
	}
}

func goldenTransformerColumnOverride(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithHeader([]string{"Level", "Message"}),
			WithAttr(ScopeBody, Columns(1), ColorFgBlue),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if s, ok := v.AsAny().(string); ok && s == "warn" {
					return "", ColorFgYellow
				}
				return "", nil
			}),
		},
		rows: [][]table.Value{
			{table.String("1"), table.String("ok")},
			{table.String("2"), table.String("warn")},
		},
	}
}

func goldenTruncate() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 15),
			WithTruncate(Columns(1)),
			WithHeader([]string{"Name", "Description"}),
		},
		rows: [][]table.Value{
			{table.String("alice"), table.String("short")},
			{table.String("bob"), table.String("this is a longer description")},
		},
	}
}

func goldenTruncateCJK() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 8),
			WithTruncate(Columns(1)),
			WithHeader([]string{"Label", "日本語"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("あいうえおかきくけこ")},
		},
	}
}

func goldenTruncateFittingLines() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 5),
			WithTruncate(Columns(1)),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("ab\ncd")},
		},
	}
}

func goldenTruncateMultiline() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 10),
			WithTruncate(Columns(1)),
			WithHeader([]string{"ID", "Data"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.String("line1\nthis-is-a-long-line2")},
			{table.Int(2), table.String("short")},
		},
	}
}

func goldenTruncateToEllipsis() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithWidth(Columns(1), 1),
			WithTruncate(Columns(1)),
			WithHeader([]string{"A", "B"}),
		},
		rows: [][]table.Value{
			{table.String("x"), table.String("long value")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenTypeEmptyNil() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"a", "b", "c"}),
		},
		rows: [][]table.Value{
			{table.String(""), table.Any(nil), table.String("x")},
			{table.Any(nil), table.String(""), table.String("")},
		},
	}
}

func goldenTypeFloat() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"f32", "f64"}),
		},
		rows: [][]table.Value{
			{table.Float32(float32(3.14)), table.Float64(float64(2.71828))},
		},
	}
}

func goldenTypeMixed() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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
}

func goldenTypePointer() renderInput {
	stringer := testutil.Stringer{
		Value: "y",
	}
	str := "alive"
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"a", "b"}),
		},
		rows: [][]table.Value{
			{table.Any(&str), table.Any(&stringer)},
		},
	}
}

func goldenTypeSlice() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"Type", "Value"}),
		},
		rows: [][]table.Value{
			{table.String("[]int"), table.Any([]int{1, 2, 3})},
			{table.String("[]float64"), table.Any([]float64{1.1, 2.2})},
			{table.String("[]bool"), table.Any([]bool{true, false, true})},
			{table.String("[]byte"), table.Any([]byte("hello"))},
			{table.String("[]byte (raw)"), table.Any([]byte{0x00, 0xff})},
			{table.String("[]string"), table.Any([]string{"a", "b"})},
			{table.String("[]any"), table.Any([]any{"x", 1, nil})},
		},
	}
}

func goldenTypeStringerError() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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

func goldenTypeTypedNil() renderInput {
	var nilStringer *testutil.PtrStringer
	var nilError *testutil.PtrError
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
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
			WithStyle(StyleLight),
			WithHeader([]string{"N", "V"}),
		},
		rows: [][]table.Value{
			{table.Int(1), table.Int(1)},
			{table.Int(2), table.Int(1000000)},
			{table.Int(3), table.Any(-99)},
		},
	}
}

func goldenWidthAlign() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(0), 5),
			WithAlign(ScopeHeader|ScopeBody|ScopeFooter, Columns(1), AlignRight),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("yy")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenWidthAttr(t *testing.T) renderInput {
	restore := isTerminal
	isTerminal = func(io.Writer) bool { return true }
	t.Cleanup(func() { isTerminal = restore })
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(0), 5),
			WithAttr(ScopeBody, Columns(1), ColorFgRed),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("x")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenWidthCaption() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(0), 5),
			WithCaption("cap", CaptionBottom),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("x")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenWidthFooter() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(0), 5),
			WithFooter(func() [][]string {
				return [][]string{{"t", "u"}}
			}),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("x")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenWidthPadding() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(0), 5),
			WithPadding(Columns(1), 3, 0),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("x")},
			{table.String("y"), table.String("z")},
		},
	}
}

func goldenWidthTransformer() renderInput {
	return renderInput{
		opts: []Option{
			WithStyle(StyleLight),
			WithHeader([]string{"A", "B"}),
			WithWidth(Columns(0), 5),
			WithTransformer(Columns(1), func(v table.Value) (string, *Attr) {
				if s, ok := v.AsAny().(string); ok && s == "raw" {
					return "T", nil
				}
				return "", nil
			}),
		},
		rows: [][]table.Value{
			{table.String("a long value"), table.String("raw")},
			{table.String("y"), table.String("q")},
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
