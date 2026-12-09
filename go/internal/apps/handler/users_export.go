package handler

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-pdf/fpdf"
)

// ExportUsersPDF renders the user directory as a downloadable PDF document.
func (handler *Handler) ExportUsersPDF(requestContext *gin.Context) {
	users, err := handler.service.Users(requestContext)
	if err != nil {
		respondError(requestContext, http.StatusInternalServerError, "Could not load users")
		return
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Users", false)
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AliasNbPages("{nb}")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-12)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(156, 163, 175)
		pdf.CellFormat(0, 6, fmt.Sprintf("Users · Page %d/{nb}", pdf.PageNo()), "", 0, "C", false, 0, "")
	})
	pdf.AddPage()

	translate := pdf.UnicodeTranslatorFromDescriptor("")
	widths := []float64{50, 85, 30, 15}
	headers := []string{"Name", "Email", "Role", "Created"}

	writeHeader := func() {
		pdf.SetFont("Helvetica", "B", 9)
		pdf.SetFillColor(243, 244, 246)
		pdf.SetTextColor(55, 65, 81)
		for index, title := range headers {
			pdf.CellFormat(widths[index], 8, title, "B", 0, "L", true, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetTextColor(17, 24, 39)
	pdf.CellFormat(0, 10, "Users", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(107, 114, 128)
	pdf.CellFormat(0, 6, translate(fmt.Sprintf("Exported %s · %d records", time.Now().Format("2006-01-02 15:04"), len(users))), "", 1, "L", false, 0, "")
	pdf.Ln(4)
	writeHeader()

	pdf.SetFont("Helvetica", "", 9)
	for _, user := range users {
		if pdf.GetY()+7 > 282 {
			pdf.AddPage()
			writeHeader()
			pdf.SetFont("Helvetica", "", 9)
		}
		role := user.Role
		if role == "" {
			role = "—"
		}
		created := "—"
		if !user.CreatedAt.IsZero() {
			created = user.CreatedAt.Format("2006-01-02")
		}
		pdf.SetTextColor(17, 24, 39)
		pdf.CellFormat(widths[0], 7, translate(user.Name), "B", 0, "L", false, 0, "")
		pdf.CellFormat(widths[1], 7, translate(user.Email), "B", 0, "L", false, 0, "")
		pdf.CellFormat(widths[2], 7, translate(role), "B", 0, "L", false, 0, "")
		pdf.CellFormat(widths[3], 7, created, "B", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}

	var document bytes.Buffer
	if err := pdf.Output(&document); err != nil {
		respondError(requestContext, http.StatusInternalServerError, "Could not generate the PDF")
		return
	}
	requestContext.Header("Content-Disposition", `attachment; filename="users.pdf"`)
	requestContext.Data(http.StatusOK, "application/pdf", document.Bytes())
}
