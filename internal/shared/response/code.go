package response

type Code string

const (
	// Success
	CodeSuccess Code = "00"

	// General errors (01–10)
	CodeInvalidRequest Code = "01"
	CodeBadRequest     Code = "02"
	CodeUnauthorized   Code = "03"

	// Specific module (11–90)
	CodeProductNotFound Code = "11"
	CodeProductInvalid  Code = "12"

	// System / Go errors (91–99)
	CodeInternalError Code = "91"
	CodeUnknownError  Code = "99"
)

var Registry = map[Code]Message{
	CodeSuccess: {
		EN: "Success",
		ID: "Berhasil",
	},

	CodeInvalidRequest: {
		EN: "Invalid request body",
		ID: "Body request tidak valid",
	},

	CodeProductNotFound: {
		EN: "Product not found",
		ID: "Produk tidak ditemukan",
	},

	CodeInternalError: {
		EN: "Internal server error",
		ID: "Terjadi kesalahan sistem",
	},
}
