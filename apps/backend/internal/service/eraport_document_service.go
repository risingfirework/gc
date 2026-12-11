package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/boombuler/barcode/qr"
	"tka/apps/backend/internal/domain"
)

type EReportDocumentService struct{ repository domain.DocumentRepository }

func NewEReportDocumentService(repository domain.DocumentRepository) *EReportDocumentService {
	return &EReportDocumentService{repository: repository}
}

func (s *EReportDocumentService) IssueReportCard(ctx context.Context, actorID, schoolID, cardID string, input domain.IssueReportDocumentRequest) (*domain.IssuedDocument, error) {
	input.DocumentNumber = strings.TrimSpace(input.DocumentNumber)
	input.Title = strings.TrimSpace(input.Title)
	input.SchoolLevel = strings.ToUpper(strings.TrimSpace(input.SchoolLevel))
	if input.SchoolLevel != "SD" && input.SchoolLevel != "SMP" && input.SchoolLevel != "SMA" && input.SchoolLevel != "SMK" {
		return nil, domain.ErrDocumentAccessDenied
	}
	existing, err := s.repository.FindActiveByCard(ctx, actorID, schoolID, cardID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	payloadFromDatabase, err := s.repository.BuildReportPayload(ctx, schoolID, cardID)
	if err != nil {
		return nil, err
	}
	input.Payload = payloadFromDatabase
	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(tokenBytes)
	payload, err := json.Marshal(input.Payload)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256([]byte("report_card:" + input.SchoolLevel + ":" + cardID + ":" + input.DocumentNumber + ":" + input.Title + ":" + string(payload)))
	input.BarcodeToken = token
	input.ContentHash = hex.EncodeToString(hash[:])
	return s.repository.IssueReportCard(ctx, actorID, schoolID, cardID, input)
}

func (s *EReportDocumentService) Verify(ctx context.Context, token string) (*domain.IssuedDocument, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, domain.ErrDocumentNotFound
	}
	return s.repository.FindByToken(ctx, token)
}

func (s *EReportDocumentService) PDF(ctx context.Context, token string) ([]byte, string, error) {
	item, err := s.Verify(ctx, token)
	if err != nil {
		return nil, "", err
	}
	template, err := domain.DefaultReportTemplate(item.SchoolLevel)
	if err != nil {
		return nil, "", err
	}
	var canvas pdfCanvas
	title := item.Title
	if title == "" {
		title = template.Title
	}
	canvas.text(pdfPadL, pdfPageH-70, title, 20, true, 0.047, 0.11, 0.25)
	canvas.text(pdfPadL, pdfPageH-105, "SIAP SIAP LMS - E-Raport "+item.SchoolLevel, 11, false, 0.35, 0.37, 0.47)
	canvas.line(pdfPadL, pdfPageH-125, pdfPageW-pdfPadR, pdfPageH-125, 1, 0.87, 0.9, 0.95)
	canvas.text(pdfPadL, pdfPageH-170, "Nomor dokumen: "+item.DocumentNumber, 11, false, 0.15, 0.17, 0.24)
	canvas.text(pdfPadL, pdfPageH-195, "Nama siswa: "+item.Payload.StudentName+" | NISN: "+item.Payload.NISN, 10, false, 0.15, 0.17, 0.24)
	canvas.text(pdfPadL, pdfPageH-218, "Kelas: "+item.Payload.ClassName, 10, false, 0.15, 0.17, 0.24)
	canvas.text(pdfPadL, pdfPageH-240, "Kode verifikasi (barcode): "+item.BarcodeToken, 9, false, 0.15, 0.17, 0.24)
	if code, err := qr.Encode(item.BarcodeToken, qr.M, qr.Auto); err == nil {
		bounds := code.Bounds()
		moduleSize := 2.2
		qrX, qrY := pdfPageW-pdfPadR-float64(bounds.Dx())*moduleSize, pdfPageH-365
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, _ := color.RGBAModel.Convert(code.At(x, y)).RGBA()
				if red < 0x8000 && green < 0x8000 && blue < 0x8000 {
					canvas.rect(qrX+float64(x-bounds.Min.X)*moduleSize, qrY-float64(y-bounds.Min.Y+1)*moduleSize, moduleSize, moduleSize, 0, 0, 0)
				}
			}
		}
	}
	canvas.text(pdfPadL, pdfPageH-260, "Hash dokumen: "+item.ContentHash, 9, false, 0.35, 0.37, 0.47)
	y := pdfPageH - 300
	canvas.text(pdfPadL, y, "Nilai", 11, true, 0.15, 0.17, 0.24)
	for _, grade := range item.Payload.Grades {
		y -= 18
		canvas.text(pdfPadL, y, grade.Subject+": "+fmt.Sprintf("%.2f", grade.Score)+" ("+grade.Predicate+")", 9, false, 0.25, 0.27, 0.34)
	}
	y -= 22
	canvas.text(pdfPadL, y, "Kehadiran: "+item.Payload.Attendance, 9, false, 0.35, 0.37, 0.47)
	y -= 18
	canvas.text(pdfPadL, y, "Catatan: "+item.Payload.Notes, 9, false, 0.35, 0.37, 0.47)
	y -= 24
	canvas.text(pdfPadL, y, "Template "+item.SchoolLevel+" memuat: "+strings.Join(template.Sections, ", "), 8, false, 0.35, 0.37, 0.47)
	canvas.text(pdfPadL, 70, "Diterbitkan: "+item.IssuedAt.Format(time.RFC3339), 9, false, 0.42, 0.46, 0.54)
	return buildPDF(canvas.ops), item.DocumentNumber, nil
}
