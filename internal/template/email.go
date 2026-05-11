package template

import (
	_ "embed"
	"strings"
)

//go:embed email.html
var EmailOtpTemplate string

//go:embed invite_email.html
var EmailInviteTemplate string

func EmailOtpTemplateData(otpCode string) string {
	return strings.ReplaceAll(EmailOtpTemplate, "{{.OtpCode}}", otpCode)
}

func EmailInviteTemplateData(inviterName, workspaceName, appURL string) string {
	r := strings.NewReplacer(
		"{{.InviterName}}", inviterName,
		"{{.WorkspaceName}}", workspaceName,
		"{{.AppURL}}", appURL,
	)
	return r.Replace(EmailInviteTemplate)
}
