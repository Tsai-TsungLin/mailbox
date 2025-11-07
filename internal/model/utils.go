package model

// GetAll 取得所有 model
func GetAll() []any {
	return []any{
		&Mailbox{},
		&MailboxRecipient{},
		&MailboxCondition{},
		&MailboxStats{},
		&MailboxLog{},
	}
}
