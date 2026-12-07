package reservation

import (
	"archive/zip"
	"bytes"
	"citramascoweb-backend/internal/dto"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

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
		return "____________________"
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

func valOrLine(v string) string {
	if strings.TrimSpace(v) == "" {
		return "____________________"
	}
	return v
}

func docxCell(text string, gridSpan int, bold bool, bgHex string, textHex string) string {
	spanXml := ""
	if gridSpan > 1 {
		spanXml = fmt.Sprintf(`<w:gridSpan w:val="%d"/>`, gridSpan)
	}
	shdXml := ""
	if bgHex != "" {
		shdXml = fmt.Sprintf(`<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, bgHex)
	}
	boldXml := ""
	if bold {
		boldXml = `<w:b/>`
	}
	colorXml := ""
	if textHex != "" {
		colorXml = fmt.Sprintf(`<w:color w:val="%s"/>`, textHex)
	}
	return fmt.Sprintf(`<w:tc><w:tcPr>%s%s<w:tcBorders><w:top w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:left w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:bottom w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:right w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/></w:tcBorders><w:tcMar><w:top w:w="70" w:type="dxa"/><w:bottom w:w="70" w:type="dxa"/><w:left w:w="100" w:type="dxa"/><w:right w:w="100" w:type="dxa"/></w:tcMar></w:tcPr><w:p><w:pPr><w:spacing w:before="0" w:after="0"/></w:pPr><w:r><w:rPr>%s%s<w:sz w:val="18"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p></w:tc>`, spanXml, shdXml, boldXml, colorXml, xmlEscape(text))
}

func docxSectionBanner(title string) string {
	return fmt.Sprintf(`<w:tbl><w:tblPr><w:tblW w:w="9500" w:type="dxa"/></w:tblPr><w:tblGrid><w:gridCol w:w="9500"/></w:tblGrid><w:tr>%s</w:tr></w:tbl>`,
		docxCell(title, 1, true, "1E3A5F", "FFFFFF"))
}

func docxTwoColRow(left, right string) string {
	return fmt.Sprintf(`<w:tr>%s%s</w:tr>`,
		docxCell(left, 1, false, "", "0F172A"),
		docxCell(right, 1, false, "", "0F172A"))
}

func docxFullRow(text string) string {
	return fmt.Sprintf(`<w:tr>%s</w:tr>`,
		docxCell(text, 2, false, "", "0F172A"))
}

func docxTable(rows ...string) string {
	return `<w:tbl><w:tblPr><w:tblW w:w="9500" w:type="dxa"/></w:tblPr><w:tblGrid><w:gridCol w:w="4750"/><w:gridCol w:w="4750"/></w:tblGrid>` + strings.Join(rows, "") + `</w:tbl>`
}

func docxPara(text string, sizeHalfPt int, bold bool, align string, colorHex string) string {
	alignXml := ""
	if align != "" {
		alignXml = fmt.Sprintf(`<w:jc w:val="%s"/>`, align)
	}
	boldXml := ""
	if bold {
		boldXml = `<w:b/>`
	}
	colorXml := ""
	if colorHex != "" {
		colorXml = fmt.Sprintf(`<w:color w:val="%s"/>`, colorHex)
	}
	return fmt.Sprintf(`<w:p><w:pPr>%s<w:spacing w:before="40" w:after="40"/></w:pPr><w:r><w:rPr>%s%s<w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
		alignXml, boldXml, colorXml, sizeHalfPt, xmlEscape(text))
}

func buildCheckInDocxBytes(f *dto.CheckInRegistrationForm) ([]byte, error) {
	// Title & Header
	var body strings.Builder
	body.WriteString(docxPara("CM LIVING", 28, true, "center", "1E3A5F"))
	body.WriteString(docxPara("FORMULIR CHECK-IN TAMU", 26, true, "center", "1E3A5F"))
	body.WriteString(docxPara("GUEST REGISTRATION FORM | FRONT OFFICE", 18, false, "center", "475569"))
	body.WriteString(docxPara("", 12, false, "", ""))

	// Section A: Guest Information
	titleLine := "Sapaan / Title: " +
		chk(strings.EqualFold(f.Title, "Mr") || strings.EqualFold(f.Title, "Mr."), "Mr.") + "  " +
		chk(strings.EqualFold(f.Title, "Mrs") || strings.EqualFold(f.Title, "Mrs."), "Mrs.") + "  " +
		chk(strings.EqualFold(f.Title, "Ms") || strings.EqualFold(f.Title, "Ms."), "Ms.") + "  " +
		chk(strings.EqualFold(f.Title, "Other"), "Other")

	idTypeLine := "Jenis identitas / ID type: " +
		chk(containsFold(f.IdentityTypeName, "KTP"), "KTP") + "  " +
		chk(containsFold(f.IdentityTypeName, "Paspor") || containsFold(f.IdentityTypeName, "Passport"), "Paspor") + "  " +
		chk(containsFold(f.IdentityTypeName, "SIM"), "SIM") + "  " +
		chk(f.IdentityTypeOther != "", "Lainnya: "+valOrLine(f.IdentityTypeOther))

	purposeLine := "Tujuan menginap / Purpose: " +
		chk(strings.EqualFold(f.PurposeOfStay, "Bisnis") || strings.EqualFold(f.PurposeOfStay, "Business"), "Bisnis") + "  " +
		chk(strings.EqualFold(f.PurposeOfStay, "Liburan") || strings.EqualFold(f.PurposeOfStay, "Leisure"), "Liburan") + "  " +
		chk(f.PurposeOfStay != "" && !strings.EqualFold(f.PurposeOfStay, "Bisnis") && !strings.EqualFold(f.PurposeOfStay, "Liburan"), "Lainnya")

	cityCountry := strings.Trim(strings.TrimSpace(f.City)+" / "+strings.TrimSpace(f.Country), " /")
	body.WriteString(docxSectionBanner("A. IDENTITAS TAMU / GUEST INFORMATION"))
	body.WriteString(docxTable(
		docxTwoColRow("Nama lengkap sesuai identitas / Full name: "+valOrLine(f.FullName), titleLine),
		docxTwoColRow(idTypeLine, "Nomor identitas / ID number: "+valOrLine(f.IdentityNumber)),
		docxTwoColRow("Kewarganegaraan / Nationality: "+valOrLine(f.Nationality), "Tanggal lahir / Date of birth: "+valOrLine(f.DateOfBirth)),
		docxTwoColRow("Alamat lengkap / Home address: "+valOrLine(f.Address), "Kota & negara / City & country: "+valOrLine(cityCountry)),
		docxTwoColRow("Telepon / Mobile: "+valOrLine(f.Phone), "Email: "+valOrLine(f.Email)),
		docxTwoColRow("Perusahaan / Company (jika ada): "+valOrLine(f.Organization), purposeLine),
	))
	body.WriteString(docxPara("", 12, false, "", ""))

	// Section B: Reservation Details
	srcLine := "Sumber reservasi: " +
		chk(containsFold(f.BookingSource, "Traveloka"), "Traveloka") + "  " +
		chk(containsFold(f.BookingSource, "Website") || containsFold(f.BookingSource, "Direct"), "Website") + "  " +
		chk(containsFold(f.BookingSource, "Agoda"), "Agoda") + "  " +
		chk(containsFold(f.BookingSource, "Corporate"), "Corporate") + "  " +
		chk(containsFold(f.BookingSource, "Agent"), "Agent")

	body.WriteString(docxSectionBanner("B. DETAIL RESERVASI & AKOMODASI / RESERVATION DETAILS"))
	body.WriteString(docxTable(
		docxTwoColRow("Nomor reservasi / Reservation no.: "+valOrLine(f.ReservationCode), "Tanggal & waktu check-in: "+valOrLine(f.CheckInDateTime)),
		docxTwoColRow("Tanggal check-out: "+valOrLine(f.CheckOutDate), "Estimasi waktu check-out: "+valOrLine(f.EstimatedCheckoutTime)),
		docxTwoColRow("Tipe kamar / Room type: "+valOrLine(f.RoomType), "Nomor kamar / Room no.: "+valOrLine(f.RoomNumber)),
		docxTwoColRow(fmt.Sprintf("Jumlah dewasa / Adults: %d   Anak / Children: %d", f.Adults, f.Children), fmt.Sprintf("Jumlah malam / Nights: %d", f.Nights)),
		docxTwoColRow("Nama pemesan / Booked by (jika berbeda): "+valOrLine(f.BookedBy), srcLine),
	))
	body.WriteString(docxPara("", 12, false, "", ""))

	// Section D: Payment & Deposit
	payMethodLine := "Metode pembayaran: " +
		chk(containsFold(f.PaymentMethod, "cash") || containsFold(f.PaymentMethod, "tunai"), "Tunai") + "  " +
		chk(containsFold(f.PaymentMethod, "card") || containsFold(f.PaymentMethod, "kartu") || containsFold(f.PaymentMethod, "visa") || containsFold(f.PaymentMethod, "master"), "Kartu") + "  " +
		chk(containsFold(f.PaymentMethod, "transfer") || containsFold(f.PaymentMethod, "bank"), "Transfer") + "  " +
		chk(containsFold(f.PaymentMethod, "va") || containsFold(f.PaymentMethod, "virtual"), "Virtual account")

	payStatusLine := "Status: " +
		chk(strings.EqualFold(f.PaymentStatus, "paid") || strings.EqualFold(f.PaymentStatus, "lunas"), "Lunas") + "  " +
		chk(strings.EqualFold(f.PaymentStatus, "down_payment") || strings.EqualFold(f.PaymentStatus, "deposit"), "Deposit") + "  " +
		chk(strings.EqualFold(f.PaymentStatus, "billed_to_company"), "Ditagihkan ke perusahaan")

	body.WriteString(docxSectionBanner("D. PEMBAYARAN, DEPOSIT & PENANGGUNG BIAYA / PAYMENT"))
	body.WriteString(docxTable(
		docxTwoColRow(payMethodLine, payStatusLine),
		docxTwoColRow("Jumlah pembayaran / Amount: Rp "+formatIDR(f.Amount), "Deposit / Pre-authorization: Rp "+formatIDR(float64(f.Deposit))),
		docxTwoColRow("Sisa tagihan / Balance: Rp "+formatIDR(f.BalanceDue), "Kartu Pembayaran: hanya 4 digit terakhir: "+valOrLine(f.CardLast4)),
	))
	body.WriteString(docxPara("", 12, false, "", ""))

	// Section E: Guest Requests
	prefsLine := chk(hasPref(f.RoomPreferences, "Connecting room"), "Connecting room") + "  " +
		chk(hasPref(f.RoomPreferences, "High floor"), "High floor") + "  " +
		chk(hasPref(f.RoomPreferences, "Twin bed"), "Twin bed") + "  " +
		chk(hasPref(f.RoomPreferences, "Queen bed"), "Queen bed")

	body.WriteString(docxSectionBanner("E. PERMINTAAN KHUSUS & PREFERENSI TAMU / GUEST REQUESTS"))
	body.WriteString(docxTable(
		docxFullRow(prefsLine),
		docxFullRow("Permintaan khusus lainnya: "+valOrLine(f.SpecialRequests)),
	))
	body.WriteString(docxPara("", 12, false, "", ""))

	// Section F: Guest Acknowledgement
	body.WriteString(docxSectionBanner("F. PERNYATAAN TAMU & PERSETUJUAN / GUEST ACKNOWLEDGEMENT"))
	body.WriteString(docxPara("Saya menyatakan bahwa seluruh informasi yang diberikan adalah benar. Saya telah menerima penjelasan mengenai tarif kamar, fasilitas, waktu check-out, kebijakan pembayaran/deposit, serta ketentuan hotel. Saya bersedia mematuhi peraturan hotel, menjaga ketertiban dan fasilitas, serta bertanggung jawab atas biaya tambahan, kehilangan, atau kerusakan yang disebabkan oleh saya maupun tamu yang terdaftar bersama saya. Saya memahami bahwa data pribadi digunakan untuk administrasi reservasi, pelayanan, keamanan, dan pemenuhan kewajiban hukum sesuai kebijakan privasi hotel dan peraturan yang berlaku.", 16, false, "both", "1E293B"))
	body.WriteString(docxPara(chk(f.NoSmokingAgreed, "Saya menyetujui bahwa apabila merokok di dalam kamar, saya bersedia dikenakan denda sebesar Rp1.000.000 / I agree that smoking inside the room will result in a penalty of IDR 1,000,000."), 16, false, "left", "0F172A"))
	body.WriteString(docxPara("", 12, false, "", ""))

	sigStatus := ""
	if f.GuestSignature != "" {
		sigStatus = "[Signed]"
	}
	body.WriteString(docxTable(
		docxTwoColRow("Front Desk: "+valOrLine(f.FrontDeskName), "Tanggal & Waktu / Date & Time: "+valOrLine(f.SignedAt)+"\nTanda Tangan Tamu / Guest Signature: "+sigStatus),
		docxTwoColRow("Check-Out by: "+valOrLine(f.CheckedOutBy), "Tanda Tangan / Signature: ____________________"),
	))

	documentXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>` + body.String() + `
    <w:sectPr>
      <w:pgSz w:w="11906" w:h="16838"/>
      <w:pgMar w:top="720" w:right="720" w:bottom="720" w:left="720"/>
    </w:sectPr>
  </w:body>
</w:document>`

	contentTypesXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

	relsXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"[Content_Types].xml": contentTypesXML,
		"_rels/.rels":         relsXML,
		"word/document.xml":   documentXML,
	}
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(content)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
