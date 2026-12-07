package reservation

import (
	"archive/zip"
	"bytes"
	"citramascoweb-backend/internal/dto"
	_ "embed"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

//go:embed assets/logo.png
var cmLivingLogoPNG []byte

func (s *reservationService) GenerateCheckInDocx(id string) ([]byte, string, error) {
	form, err := s.GetCheckInForm(id)
	if err != nil {
		return nil, "", err
	}
	docxBytes, err := buildCheckInDocxBytes(form)
	if err != nil {
		return nil, "", err
	}
	code := form.ReservationCode
	if code == "" {
		code = form.ReservationId
	}
	filename := fmt.Sprintf("Formulir-CheckIn-CM-Living-%s.docx", code)
	return docxBytes, filename, nil
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func chk(selected bool, label string) string {
	if selected {
		return "☑ " + label
	}
	return "☐ " + label
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

func hasPref(prefs []string, target string) bool {
	for _, p := range prefs {
		if strings.EqualFold(strings.TrimSpace(p), target) {
			return true
		}
	}
	return false
}

func formatIDR(v float64) string {
	if v <= 0 {
		return "0"
	}
	n := int64(v)
	s := strconv.FormatInt(n, 10)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	return string(out)
}

const (
	docxFont      = `<w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:cs="Arial"/>`
	bannerBgHex   = "1F4368"
	titleNavyHex  = "1F4368"
	subtitleGray  = "596574"
	borderGrayHex = "94A3B8"
	textDarkHex   = "111827"
)

func docxRun(text string, sizeHalfPt int, bold bool, underline bool, colorHex string) string {
	bXml := ""
	if bold {
		bXml = `<w:b/>`
	}
	uXml := ""
	if underline {
		uXml = `<w:u w:val="single"/>`
	}
	cXml := ""
	if colorHex != "" {
		cXml = fmt.Sprintf(`<w:color w:val="%s"/>`, colorHex)
	}
	return fmt.Sprintf(`<w:r><w:rPr>%s%s%s%s<w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`,
		docxFont, bXml, uXml, cXml, sizeHalfPt, sizeHalfPt, xmlEscape(text))
}

func docxBlankOrVal(val string, minChars int) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return docxRun(strings.Repeat(" ", minChars), 16, false, true, textDarkHex)
	}
	padded := " " + trimmed + " "
	if len(padded) < minChars {
		padded += strings.Repeat(" ", minChars-len(padded))
	}
	return docxRun(padded, 16, false, true, textDarkHex)
}

func docxCellP(runs string, align string) string {
	jc := ""
	if align != "" {
		jc = fmt.Sprintf(`<w:jc w:val="%s"/>`, align)
	}
	return fmt.Sprintf(`<w:p><w:pPr>%s<w:spacing w:before="0" w:after="0" w:line="220" w:lineRule="auto"/></w:pPr>%s</w:p>`, jc, runs)
}

func docxBorderedCell(contentXml string, widthDxa int, gridSpan int, vAlign string) string {
	spanXml := ""
	if gridSpan > 1 {
		spanXml = fmt.Sprintf(`<w:gridSpan w:val="%d"/>`, gridSpan)
	}
	vAlignXml := `<w:vAlign w:val="center"/>`
	if vAlign != "" {
		vAlignXml = fmt.Sprintf(`<w:vAlign w:val="%s"/>`, vAlign)
	}
	return fmt.Sprintf(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>%s%s<w:tcBorders><w:top w:val="single" w:sz="4" w:space="0" w:color="%s"/><w:left w:val="single" w:sz="4" w:space="0" w:color="%s"/><w:bottom w:val="single" w:sz="4" w:space="0" w:color="%s"/><w:right w:val="single" w:sz="4" w:space="0" w:color="%s"/></w:tcBorders><w:tcMar><w:top w:w="55" w:type="dxa"/><w:bottom w:w="55" w:type="dxa"/><w:left w:w="100" w:type="dxa"/><w:right w:w="100" w:type="dxa"/></w:tcMar></w:tcPr>%s</w:tc>`,
		widthDxa, spanXml, vAlignXml, borderGrayHex, borderGrayHex, borderGrayHex, borderGrayHex, contentXml)
}

func docxBorderlessCell(contentXml string, widthDxa int, vAlign string) string {
	vAlignXml := `<w:vAlign w:val="center"/>`
	if vAlign != "" {
		vAlignXml = fmt.Sprintf(`<w:vAlign w:val="%s"/>`, vAlign)
	}
	return fmt.Sprintf(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>%s<w:tcBorders><w:top w:val="none"/><w:left w:val="none"/><w:bottom w:val="none"/><w:right w:val="none"/></w:tcBorders><w:tcMar><w:top w:w="20" w:type="dxa"/><w:bottom w:w="20" w:type="dxa"/><w:left w:w="40" w:type="dxa"/><w:right w:w="40" w:type="dxa"/></w:tcMar></w:tcPr>%s</w:tc>`,
		widthDxa, vAlignXml, contentXml)
}

func docxSectionBanner(title string) string {
	return fmt.Sprintf(`<w:tbl><w:tblPr><w:tblW w:w="10626" w:type="dxa"/><w:tblBorders><w:top w:val="none"/><w:left w:val="none"/><w:bottom w:val="none"/><w:right w:val="none"/><w:insideH w:val="none"/><w:insideV w:val="none"/></w:tblBorders></w:tblPr><w:tblGrid><w:gridCol w:w="10626"/></w:tblGrid><w:tr><w:tc><w:tcPr><w:tcW w:w="10626" w:type="dxa"/><w:shd w:val="clear" w:color="auto" w:fill="%s"/><w:tcMar><w:top w:w="45" w:type="dxa"/><w:bottom w:w="45" w:type="dxa"/><w:left w:w="110" w:type="dxa"/><w:right w:w="110" w:type="dxa"/></w:tcMar></w:tcPr><w:p><w:pPr><w:spacing w:before="0" w:after="0"/></w:pPr>%s</w:p></w:tc></w:tr></w:tbl>`,
		bannerBgHex, docxRun(title, 18, true, false, "FFFFFF"))
}

func docxSpacer(heightHalfPt int) string {
	return fmt.Sprintf(`<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="%d" w:lineRule="exact"/></w:pPr></w:p>`, heightHalfPt*10)
}

func docxTwoColTable(rows ...string) string {
	return `<w:tbl><w:tblPr><w:tblW w:w="10626" w:type="dxa"/><w:tblLayout w:type="fixed"/></w:tblPr><w:tblGrid><w:gridCol w:w="5313"/><w:gridCol w:w="5313"/></w:tblGrid>` + strings.Join(rows, "") + `</w:tbl>`
}

func docxLogoDrawing(relId string) string {
	return fmt.Sprintf(`<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"><wp:extent cx="820000" cy="820000"/><wp:docPr id="1" name="CM Living Logo"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="0" name="logo.png"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="%s" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="820000" cy="820000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`, relId)
}

func buildCheckInDocxBytes(f *dto.CheckInRegistrationForm) ([]byte, error) {
	var body strings.Builder

	// HEADER: Logo (left) + Centered Title Block
	logoCellContent := docxCellP(docxLogoDrawing("rId1"), "center")
	titleCellContent :=
		docxCellP(docxRun("CM LIVING", 30, true, false, titleNavyHex), "center") +
			docxCellP(docxRun("FORMULIR CHECK-IN TAMU", 30, true, false, titleNavyHex), "center") +
			docxCellP(docxRun("GUEST REGISTRATION FORM | FRONT OFFICE", 18, true, false, subtitleGray), "center")
	rightSpacerContent := docxCellP("", "center")

	body.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="10626" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders><w:top w:val="none"/><w:left w:val="none"/><w:bottom w:val="none"/><w:right w:val="none"/><w:insideH w:val="none"/><w:insideV w:val="none"/></w:tblBorders></w:tblPr><w:tblGrid><w:gridCol w:w="2100"/><w:gridCol w:w="6426"/><w:gridCol w:w="2100"/></w:tblGrid><w:tr>`)
	body.WriteString(docxBorderlessCell(logoCellContent, 2100, "center"))
	body.WriteString(docxBorderlessCell(titleCellContent, 6426, "center"))
	body.WriteString(docxBorderlessCell(rightSpacerContent, 2100, "center"))
	body.WriteString(`</w:tr></w:tbl>`)
	body.WriteString(docxSpacer(14))

	// SECTION A: IDENTITAS TAMU / GUEST INFORMATION
	body.WriteString(docxSectionBanner("A. IDENTITAS TAMU / GUEST INFORMATION"))
	body.WriteString(docxSpacer(6))

	titleOpts := "Sapaan / Title: " +
		chk(strings.EqualFold(f.Title, "Mr") || strings.EqualFold(f.Title, "Mr."), "Mr.") + "  " +
		chk(strings.EqualFold(f.Title, "Mrs") || strings.EqualFold(f.Title, "Mrs."), "Mrs.") + "  " +
		chk(strings.EqualFold(f.Title, "Ms") || strings.EqualFold(f.Title, "Ms."), "Ms.") + "  " +
		chk(strings.EqualFold(f.Title, "Other"), "Other")

	idTypeOpts := "Jenis identitas / ID type: " +
		chk(containsFold(f.IdentityTypeName, "KTP"), "KTP") + "  " +
		chk(containsFold(f.IdentityTypeName, "Paspor") || containsFold(f.IdentityTypeName, "Passport"), "Paspor") + "  " +
		chk(containsFold(f.IdentityTypeName, "SIM"), "SIM") + "  " +
		chk(f.IdentityTypeOther != "", "Lainnya:")

	purposeOpts := "Tujuan menginap / Purpose: " +
		chk(strings.EqualFold(f.PurposeOfStay, "Bisnis") || strings.EqualFold(f.PurposeOfStay, "Business"), "Bisnis") + "  " +
		chk(strings.EqualFold(f.PurposeOfStay, "Liburan") || strings.EqualFold(f.PurposeOfStay, "Leisure"), "Liburan") + "  " +
		chk(f.PurposeOfStay != "" && !strings.EqualFold(f.PurposeOfStay, "Bisnis") && !strings.EqualFold(f.PurposeOfStay, "Liburan"), "Lainnya")

	cityCountry := strings.Trim(strings.TrimSpace(f.City)+" / "+strings.TrimSpace(f.Country), " /")
	if strings.TrimSpace(f.City) == "" {
		cityCountry = strings.TrimSpace(f.Country)
	}

	body.WriteString(docxTwoColTable(
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Nama lengkap sesuai identitas / Full name:", 16, false, false, textDarkHex), "left")+
					docxCellP(docxBlankOrVal(f.FullName, 44), "left"),
				5313, 1, "center")+
			docxBorderedCell(docxCellP(docxRun(titleOpts, 16, false, false, textDarkHex), "left"), 5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun(idTypeOpts, 16, false, false, textDarkHex), "left")+
					docxCellP(docxBlankOrVal(f.IdentityTypeOther, 14), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Nomor identitas / ID number: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.IdentityNumber, 28), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Kewarganegaraan / Nationality: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.Nationality, 30), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Tanggal lahir / Date of birth: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.DateOfBirth, 26), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Alamat lengkap / Home address:", 16, false, false, textDarkHex), "left")+
					docxCellP(docxBlankOrVal(f.Address, 52), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Kota & negara / City & country: ", 16, false, false, textDarkHex)+docxBlankOrVal(cityCountry, 24), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Telepon / Mobile: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.Phone, 42), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Email: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.Email, 46), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Perusahaan / Company (jika ada): ", 16, false, false, textDarkHex)+docxBlankOrVal(f.Organization, 28), "left"),
				5313, 1, "center")+
			docxBorderedCell(docxCellP(docxRun(purposeOpts, 16, false, false, textDarkHex), "left"), 5313, 1, "center")+
			`</w:tr>`,
	))
	body.WriteString(docxSpacer(10))

	// SECTION B: DETAIL RESERVASI & AKOMODASI / RESERVATION DETAILS
	body.WriteString(docxSectionBanner("B. DETAIL RESERVASI & AKOMODASI / RESERVATION DETAILS"))
	body.WriteString(docxSpacer(6))

	srcOpts := "Sumber reservasi: " +
		chk(containsFold(f.BookingSource, "Traveloka"), "Traveloka") + " " +
		chk(containsFold(f.BookingSource, "Website") || containsFold(f.BookingSource, "Direct"), "Website") + " " +
		chk(containsFold(f.BookingSource, "Agoda"), "Agoda") + " " +
		chk(containsFold(f.BookingSource, "Corporate"), "Corporate") + " " +
		chk(containsFold(f.BookingSource, "Agent"), "Agent")

	adultsStr := strconv.Itoa(f.Adults)
	childrenStr := strconv.Itoa(f.Children)
	nightsStr := strconv.Itoa(f.Nights)

	body.WriteString(docxTwoColTable(
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Nomor reservasi / Reservation no.: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.ReservationCode, 28), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Tanggal & waktu check-in: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.CheckInDateTime, 30), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Tanggal check-out: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.CheckOutDate, 42), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Estimasi waktu check-out: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.EstimatedCheckoutTime, 30), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Tipe kamar / Room type: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.RoomType, 36), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Nomor kamar / Room no.: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.RoomNumber, 30), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(
					docxRun("Jumlah dewasa / Adults: ", 16, false, false, textDarkHex)+
						docxBlankOrVal(adultsStr, 8)+
						docxRun("  Anak / Children: ", 16, false, false, textDarkHex)+
						docxBlankOrVal(childrenStr, 8),
					"left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Jumlah malam / Nights: ", 16, false, false, textDarkHex)+docxBlankOrVal(nightsStr, 30), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Nama pemesan / Booked by (jika berbeda): ", 16, false, false, textDarkHex)+docxBlankOrVal(f.BookedBy, 20), "left"),
				5313, 1, "center")+
			docxBorderedCell(docxCellP(docxRun(srcOpts, 15, false, false, textDarkHex), "left"), 5313, 1, "center")+
			`</w:tr>`,
	))
	body.WriteString(docxSpacer(10))

	// SECTION D: PEMBAYARAN, DEPOSIT & PENANGGUNG BIAYA / PAYMENT
	body.WriteString(docxSectionBanner("D. PEMBAYARAN, DEPOSIT & PENANGGUNG BIAYA / PAYMENT"))
	body.WriteString(docxSpacer(6))

	payMethodOpts := "Metode pembayaran: " +
		chk(containsFold(f.PaymentMethod, "cash") || containsFold(f.PaymentMethod, "tunai"), "Tunai") + " " +
		chk(f.CardLast4 != "" || containsFold(f.PaymentMethod, "card") || containsFold(f.PaymentMethod, "kartu") || containsFold(f.PaymentMethod, "visa") || containsFold(f.PaymentMethod, "master"), "Kartu") + " " +
		chk(containsFold(f.PaymentMethod, "transfer") || containsFold(f.PaymentMethod, "bank"), "Transfer") + " " +
		chk(containsFold(f.PaymentMethod, "va") || containsFold(f.PaymentMethod, "virtual"), "Virtual account")

	payStatusOpts := "Status: " +
		chk(strings.EqualFold(f.PaymentStatus, "paid") || strings.EqualFold(f.PaymentStatus, "lunas"), "Lunas") + " " +
		chk(strings.EqualFold(f.PaymentStatus, "down_payment") || strings.EqualFold(f.PaymentStatus, "deposit"), "Deposit") + " " +
		chk(strings.EqualFold(f.PaymentStatus, "billed_to_company"), "Ditagihkan ke perusahaan")

	body.WriteString(docxTwoColTable(
		`<w:tr>`+
			docxBorderedCell(docxCellP(docxRun(payMethodOpts, 15, false, false, textDarkHex), "left"), 5313, 1, "center")+
			docxBorderedCell(docxCellP(docxRun(payStatusOpts, 15, false, false, textDarkHex), "left"), 5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Jumlah pembayaran / Amount: Rp ", 16, false, false, textDarkHex)+docxBlankOrVal(formatIDR(f.Amount), 28), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Deposit / Pre-authorization: Rp ", 16, false, false, textDarkHex)+docxBlankOrVal(formatIDR(float64(f.Deposit)), 28), "left"),
				5313, 1, "center")+
			`</w:tr>`,
		`<w:tr>`+
			docxBorderedCell(
				docxCellP(docxRun("Sisa tagihan / Balance: Rp ", 16, false, false, textDarkHex)+docxBlankOrVal(formatIDR(f.BalanceDue), 34), "left"),
				5313, 1, "center")+
			docxBorderedCell(
				docxCellP(docxRun("Kartu Pembayaran: hanya 4 digit terakhir: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.CardLast4, 22), "left"),
				5313, 1, "center")+
			`</w:tr>`,
	))
	body.WriteString(docxSpacer(10))

	// SECTION E: PERMINTAAN KHUSUS & PREFERENSI TAMU / GUEST REQUESTS
	body.WriteString(docxSectionBanner("E. PERMINTAAN KHUSUS & PREFERENSI TAMU / GUEST REQUESTS"))
	body.WriteString(docxSpacer(6))

	prefsOpts := chk(hasPref(f.RoomPreferences, "Connecting room"), "Connecting room") + "  " +
		chk(hasPref(f.RoomPreferences, "High floor"), "High floor") + "  " +
		chk(hasPref(f.RoomPreferences, "Twin bed"), "Twin bed") + "  " +
		chk(hasPref(f.RoomPreferences, "Queen bed"), "Queen bed")

	body.WriteString(docxTwoColTable(
		`<w:tr>`+docxBorderedCell(docxCellP(docxRun(prefsOpts, 16, false, false, textDarkHex), "left"), 10626, 2, "center")+`</w:tr>`,
		`<w:tr>`+docxBorderedCell(docxCellP(docxRun("Permintaan khusus lainnya: ", 16, false, false, textDarkHex)+docxBlankOrVal(f.SpecialRequests, 66), "left"), 10626, 2, "center")+`</w:tr>`,
	))
	body.WriteString(docxSpacer(10))

	// SECTION F: PERNYATAAN TAMU & PERSETUJUAN / GUEST ACKNOWLEDGEMENT
	body.WriteString(docxSectionBanner("F. PERNYATAAN TAMU & PERSETUJUAN / GUEST ACKNOWLEDGEMENT"))
	body.WriteString(docxSpacer(6))

	declText := "Saya menyatakan bahwa seluruh informasi yang diberikan adalah benar. Saya telah menerima penjelasan mengenai tarif kamar, fasilitas, waktu check-out, kebijakan pembayaran/deposit, serta ketentuan hotel. Saya bersedia mematuhi peraturan hotel, menjaga ketertiban dan fasilitas, serta bertanggung jawab atas biaya tambahan, kehilangan, atau kerusakan yang disebabkan oleh saya maupun tamu yang terdaftar bersama saya. Saya memahami bahwa data pribadi digunakan untuk administrasi reservasi, pelayanan, keamanan, dan pemenuhan kewajiban hukum sesuai kebijakan privasi hotel dan peraturan yang berlaku."
	body.WriteString(fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="both"/><w:spacing w:before="20" w:after="80" w:line="240" w:lineRule="auto"/></w:pPr>%s</w:p>`,
		docxRun(declText, 16, false, false, textDarkHex)))

	noSmokeText := chk(f.NoSmokingAgreed, "Saya menyetujui bahwa apabila merokok di dalam kamar, saya bersedia dikenakan denda sebesar Rp1.000.000 / I agree that smoking inside the room will result in a penalty of IDR 1,000,000.")
	body.WriteString(fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="left"/><w:spacing w:before="20" w:after="100" w:line="240" w:lineRule="auto"/></w:pPr>%s</w:p>`,
		docxRun(noSmokeText, 16, false, false, textDarkHex)))

	// Bottom 3-column signature block matching Image 1
	frontDeskCell :=
		docxCellP("", "center") +
			docxCellP("", "center") +
			docxCellP("", "center") +
			docxCellP(docxRun("Front Desk", 18, false, false, textDarkHex), "center") +
			docxCellP("", "center") +
			docxCellP("", "center") +
			docxCellP(docxBlankOrVal(f.FrontDeskName, 22), "center")

	checkOutByCell :=
		docxCellP("", "center") +
			docxCellP("", "center") +
			docxCellP("", "center") +
			docxCellP(docxRun("Check-Out by", 18, false, false, textDarkHex), "center") +
			docxCellP("", "center") +
			docxCellP("", "center") +
			docxCellP(docxBlankOrVal(f.CheckedOutBy, 22), "center")

	sigLineVal := ""
	if f.GuestSignature != "" {
		sigLineVal = f.FullName
	}
	guestSigBox := `<w:tbl><w:tblPr><w:tblW w:w="4226" w:type="dxa"/><w:tblLayout w:type="fixed"/></w:tblPr><w:tblGrid><w:gridCol w:w="4226"/></w:tblGrid>` +
		`<w:tr>` + docxBorderedCell(
		docxCellP(docxRun("Tanggal & Waktu / Date & Time: ", 15, false, false, textDarkHex)+docxBlankOrVal(f.SignedAt, 16), "left"),
		4226, 1, "center") + `</w:tr>` +
		`<w:tr><w:trPr><w:trHeight w:val="1450" w:hRule="atLeast"/></w:trPr>` + docxBorderedCell(
		docxCellP(docxRun("Tanda Tangan Tamu Guest Signature:", 15, false, false, textDarkHex), "left")+
			docxCellP("", "center")+
			docxCellP("", "center")+
			docxCellP("", "center")+
			docxCellP("", "center")+
			docxCellP(docxBlankOrVal(sigLineVal, 26), "center"),
		4226, 1, "top") + `</w:tr></w:tbl>`

	body.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="10626" w:type="dxa"/><w:tblLayout w:type="fixed"/><w:tblBorders><w:top w:val="none"/><w:left w:val="none"/><w:bottom w:val="none"/><w:right w:val="none"/><w:insideH w:val="none"/><w:insideV w:val="none"/></w:tblBorders></w:tblPr><w:tblGrid><w:gridCol w:w="3200"/><w:gridCol w:w="3200"/><w:gridCol w:w="4226"/></w:tblGrid><w:tr>`)
	body.WriteString(docxBorderlessCell(frontDeskCell, 3200, "bottom"))
	body.WriteString(docxBorderlessCell(checkOutByCell, 3200, "bottom"))
	body.WriteString(docxBorderlessCell(guestSigBox, 4226, "top"))
	body.WriteString(`</w:tr></w:tbl>`)

	documentXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <w:body>` + body.String() + `
    <w:sectPr>
      <w:pgSz w:w="11906" w:h="16838"/>
      <w:pgMar w:top="480" w:right="640" w:bottom="480" w:left="640" w:header="360" w:footer="360" w:gutter="0"/>
    </w:sectPr>
  </w:body>
</w:document>`

	contentTypesXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Default Extension="png" ContentType="image/png"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

	relsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

	docRelsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/logo.png"/>
</Relationships>`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	textFiles := map[string]string{
		"[Content_Types].xml":          contentTypesXML,
		"_rels/.rels":                  relsXML,
		"word/_rels/document.xml.rels": docRelsXML,
		"word/document.xml":            documentXML,
	}
	for name, content := range textFiles {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(content)); err != nil {
			return nil, err
		}
	}

	if len(cmLivingLogoPNG) > 0 {
		w, err := zw.Create("word/media/logo.png")
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(cmLivingLogoPNG); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
