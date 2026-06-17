package enum

type InvoiceStatus int

const (
	StatusDeleted               InvoiceStatus = -1
	StatusSaved                 InvoiceStatus = 0
	StatusSent                  InvoiceStatus = 1
	StatusConfirmed             InvoiceStatus = 2
	StatusCorrectedPrimary      InvoiceStatus = 3
	StatusCorrector             InvoiceStatus = 4
	StatusCorrectorSent         InvoiceStatus = 5
	StatusSentCancelled         InvoiceStatus = 6
	StatusCancellationConfirmed InvoiceStatus = 7
	StatusCorrectionConfirmed   InvoiceStatus = 8
)
