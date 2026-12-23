package coinvest

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
)

// PaymentDetails — реквизиты счёта для сбора ДС (ГОСТ Р 56042 / ST00012).
type PaymentDetails struct {
	PayeeName       string
	PayeeINN        string
	PayeeKPP        string
	BankName        string
	BankBIC         string
	BankAccount     string
	BankCorrAccount string
}

var (
	reDigits20 = regexp.MustCompile(`^\d{20}$`)
	reDigits9  = regexp.MustCompile(`^\d{9}$`)
	reINN      = regexp.MustCompile(`^\d{10}(\d{2})?$`)
)

func ParsePaymentDetails(
	payeeName, payeeINN, payeeKPP, bankName, bankBIC, bankAccount, bankCorrAccount string,
	required bool,
) (PaymentDetails, error) {
	d := PaymentDetails{
		PayeeName:       strings.TrimSpace(payeeName),
		PayeeINN:        strings.TrimSpace(payeeINN),
		PayeeKPP:        strings.TrimSpace(payeeKPP),
		BankName:        strings.TrimSpace(bankName),
		BankBIC:         strings.TrimSpace(bankBIC),
		BankAccount:     strings.TrimSpace(bankAccount),
		BankCorrAccount: strings.TrimSpace(bankCorrAccount),
	}
	empty := d.PayeeName == "" && d.PayeeINN == "" && d.BankName == "" &&
		d.BankBIC == "" && d.BankAccount == "" && d.BankCorrAccount == ""
	if empty && !required {
		return d, nil
	}
	if d.PayeeName == "" {
		return PaymentDetails{}, domain.Invalid("Укажите получателя платежа (Name)")
	}
	if !reINN.MatchString(d.PayeeINN) {
		return PaymentDetails{}, domain.Invalid("ИНН получателя: 10 или 12 цифр")
	}
	if d.PayeeKPP != "" && !reDigits9.MatchString(d.PayeeKPP) {
		return PaymentDetails{}, domain.Invalid("КПП: 9 цифр или пусто")
	}
	if d.BankName == "" {
		return PaymentDetails{}, domain.Invalid("Укажите банк получателя")
	}
	if !reDigits9.MatchString(d.BankBIC) {
		return PaymentDetails{}, domain.Invalid("БИК: 9 цифр")
	}
	if !reDigits20.MatchString(d.BankAccount) {
		return PaymentDetails{}, domain.Invalid("Расчётный счёт: 20 цифр")
	}
	if !reDigits20.MatchString(d.BankCorrAccount) {
		return PaymentDetails{}, domain.Invalid("Корр. счёт: 20 цифр")
	}
	return d, nil
}

func (c *CoinvestResale) HasPaymentDetails() bool {
	return c.PayeeName != "" && c.BankAccount != "" && c.BankBIC != "" &&
		c.BankCorrAccount != "" && c.BankName != "" && c.PayeeINN != ""
}

func (c *CoinvestResale) applyPayment(d PaymentDetails) {
	c.PayeeName = d.PayeeName
	c.PayeeINN = d.PayeeINN
	c.PayeeKPP = d.PayeeKPP
	c.BankName = d.BankName
	c.BankBIC = d.BankBIC
	c.BankAccount = d.BankAccount
	c.BankCorrAccount = d.BankCorrAccount
}

// ApplyPaymentFromAccount copies account requisites onto the lot (snapshot) and stores account id.
func (c *CoinvestResale) ApplyPaymentFromAccount(accountID uuid.UUID, d PaymentDetails) error {
	pay, err := ParsePaymentDetails(d.PayeeName, d.PayeeINN, d.PayeeKPP, d.BankName, d.BankBIC, d.BankAccount, d.BankCorrAccount, true)
	if err != nil {
		return err
	}
	if accountID == uuid.Nil {
		return domain.Invalid("Укажите счёт для сбора средств")
	}
	id := accountID
	c.PaymentAccountID = &id
	c.applyPayment(pay)
	return nil
}

// PaymentPurpose — текст назначения платежа в реквизитах и QR.
const PaymentPurpose = "Предоставление беспроцентного займа. БЕЗ НДС"

func qrVal(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "=", "-")
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 210 {
		r := []rune(s)
		s = string(r[:210])
	}
	return s
}

// PaymentQRPayload строит payload QR по ГОСТ Р 56042-2014 (ST00012, UTF-8).
// amountRub — сумма в рублях; в QR уходит в копейках (Sum).
func (c *CoinvestResale) PaymentQRPayload(amountRub int64) (string, error) {
	if !c.HasPaymentDetails() {
		return "", domain.Invalid("Реквизиты счёта для лота не заполнены")
	}
	if amountRub <= 0 {
		return "", domain.Invalid("Сумма для QR должна быть больше 0")
	}
	parts := []string{
		"ST00012",
		"Name=" + qrVal(c.PayeeName),
		"PersonalAcc=" + c.BankAccount,
		"BankName=" + qrVal(c.BankName),
		"BIC=" + c.BankBIC,
		"CorrespAcc=" + c.BankCorrAccount,
		"PayeeINN=" + c.PayeeINN,
	}
	if c.PayeeKPP != "" {
		parts = append(parts, "KPP="+c.PayeeKPP)
	}
	parts = append(parts,
		fmt.Sprintf("Sum=%d", amountRub*100),
		"Purpose="+qrVal(PaymentPurpose),
	)
	return strings.Join(parts, "|"), nil
}
