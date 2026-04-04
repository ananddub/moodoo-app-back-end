package template

import (
	_ "embed"
	"strings"
)

//go:embed email.html
var EmailOtpTemplate string

func EmailOtpTemplateData(otpCode string) string {
	return strings.ReplaceAll(EmailOtpTemplate, "{{.OtpCode}}", otpCode)
}
