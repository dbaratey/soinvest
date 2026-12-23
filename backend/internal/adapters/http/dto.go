package httpapi

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/bankaccount"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
)

type userDTO struct {
	ID             string   `json:"id"`
	Email          string   `json:"email"`
	Name           string   `json:"name"`
	Role           string   `json:"role"`
	Roles          []string `json:"roles"`
	Phone          string   `json:"phone,omitempty"`
	Telegram       string   `json:"telegram,omitempty"`
	BirthDate      *string  `json:"birth_date,omitempty"`
	CompanyName    string   `json:"company_name,omitempty"`
	About          string   `json:"about,omitempty"`
	ApprovalStatus string   `json:"approval_status"`
	RejectionNote  string   `json:"rejection_note,omitempty"`
	CreatedAt      string   `json:"created_at,omitempty"`
}

func toUserDTO(u *user.User) userDTO {
	roles := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, string(r))
	}
	if len(roles) == 0 && u.Role != "" {
		roles = []string{string(u.Role)}
	}
	dto := userDTO{
		ID: u.ID.String(), Email: u.Email, Name: u.Name, Role: string(u.Role), Roles: roles,
		Phone: u.Phone, Telegram: u.Telegram,
		CompanyName: u.CompanyName, About: u.About,
		ApprovalStatus: string(u.ApprovalStatus), RejectionNote: u.RejectionNote,
		CreatedAt: fmtTime(u.CreatedAt),
	}
	if u.BirthDate != nil {
		s := u.BirthDate.Format("2006-01-02")
		dto.BirthDate = &s
	}
	return dto
}

func toUserList(items []*user.User) []userDTO {
	out := make([]userDTO, 0, len(items))
	for _, u := range items {
		out = append(out, toUserDTO(u))
	}
	return out
}

type authResponse struct {
	Token   string  `json:"token,omitempty"`
	User    userDTO `json:"user"`
	Message string  `json:"message,omitempty"`
}

type organizerBriefDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	Telegram    string `json:"telegram,omitempty"`
	CompanyName string `json:"company_name,omitempty"`
	About       string `json:"about,omitempty"`
}

type coinvestDTO struct {
	ID                         string             `json:"id"`
	LotNumber                  string             `json:"lot_number"`
	LotType                    string             `json:"lot_type"`
	LotTypeLabel               string             `json:"lot_type_label"`
	OrganizerID                string             `json:"organizer_id"`
	Organizer                  *organizerBriefDTO `json:"organizer,omitempty"`
	Location                   string             `json:"location"`
	ObjectName                 string             `json:"object_name"`
	AuctionURL                 string             `json:"auction_url"`
	AnalysisNote               string             `json:"analysis_note"`
	PurchasePrice              int64              `json:"purchase_price"`
	ExpectedSalePrice          int64              `json:"expected_sale_price"`
	PreparationCost            int64              `json:"preparation_cost"`
	MinContribution            int64              `json:"min_contribution"`
	ExpectedSaleAt             string             `json:"expected_sale_at"`
	FundingEndsAt              string             `json:"funding_ends_at"`
	AuctionAt                  string             `json:"auction_at"`
	PaymentAccountID           *string            `json:"payment_account_id,omitempty"`
	PayeeName                  string             `json:"payee_name"`
	PayeeINN                   string             `json:"payee_inn"`
	PayeeKPP                   string             `json:"payee_kpp"`
	BankName                   string             `json:"bank_name"`
	BankBIC                    string             `json:"bank_bic"`
	BankAccount                string             `json:"bank_account"`
	BankCorrAccount            string             `json:"bank_corr_account"`
	HasPaymentDetails          bool               `json:"has_payment_details"`
	ExpectedDays               int                `json:"expected_days"`
	TaxMode                    string             `json:"tax_mode"`
	TaxModeLabel               string             `json:"tax_mode_label"`
	TaxRateBps                 int                `json:"tax_rate_bps"`
	InvestorShareBps           int                `json:"investor_share_bps"`
	OrganizerShareBps          int                `json:"organizer_share_bps"`
	ClubShareBps               int                `json:"club_share_bps"`
	ClubFee                    int64              `json:"club_fee"`
	DepositShareBps            int                `json:"deposit_share_bps"`
	DepositTarget              int64              `json:"deposit_target"`
	FundingCap                 int64              `json:"funding_cap"`
	ExpectedAnnualYieldPct     float64            `json:"expected_annual_yield_pct"`
	Status                     string             `json:"status"`
	FundingTarget              int64              `json:"funding_target"`
	FundedConfirmed            int64              `json:"funded_confirmed"`
	PledgedConfirmed           int64              `json:"pledged_confirmed"`
	RemainingToFund            int64              `json:"remaining_to_fund"`
	AvailableToApply           int64              `json:"available_to_apply"`
	ActualPurchasePrice        *int64             `json:"actual_purchase_price,omitempty"`
	ActualSalePrice            *int64             `json:"actual_sale_price,omitempty"`
	ActualPreparationCost      *int64             `json:"actual_preparation_cost,omitempty"`
	PurchasedAt                *string            `json:"purchased_at,omitempty"`
	PreparedAt                 *string            `json:"prepared_at,omitempty"`
	SoldAt                     *string            `json:"sold_at,omitempty"`
	CreatedAt                  string             `json:"created_at"`
	UpdatedAt                  string             `json:"updated_at"`
	RejectionNote              string             `json:"rejection_note,omitempty"`
	PendingContributionsCount  int                `json:"pending_contributions_count,omitempty"`
	PendingContributionsAmount int64              `json:"pending_contributions_amount,omitempty"`
	RefundPendingCount         int                `json:"refund_pending_count,omitempty"`
	RefundPendingAmount        int64              `json:"refund_pending_amount,omitempty"`
}

func fmtTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func fmtTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := fmtTime(*t)
	return &s
}

func toOrganizerBrief(u *user.User) *organizerBriefDTO {
	if u == nil {
		return nil
	}
	return &organizerBriefDTO{
		ID: u.ID.String(), Name: u.Name, Email: u.Email, Phone: u.Phone, Telegram: u.Telegram,
		CompanyName: u.CompanyName, About: u.About,
	}
}

func toCoinvestDTO(c *coinvest.CoinvestResale) coinvestDTO {
	return coinvestDTO{
		ID: c.ID.String(), LotNumber: c.LotNumber,
		LotType: string(c.LotType), LotTypeLabel: c.LotType.Label(),
		OrganizerID: c.OrganizerID.String(),
		Location:    c.Location, ObjectName: c.ObjectName, AuctionURL: c.AuctionURL, AnalysisNote: c.AnalysisNote,
		PurchasePrice: c.PurchasePrice, ExpectedSalePrice: c.ExpectedSalePrice, PreparationCost: c.PreparationCost,
		MinContribution:  c.MinContribution,
		ExpectedSaleAt:   c.ExpectedSaleAt.Format("2006-01-02"),
		FundingEndsAt:    c.FundingEndsAt.Format("2006-01-02"),
		AuctionAt:        c.AuctionAt.Format("2006-01-02"),
		PaymentAccountID: uuidPtrString(c.PaymentAccountID),
		PayeeName:        c.PayeeName, PayeeINN: c.PayeeINN, PayeeKPP: c.PayeeKPP,
		BankName: c.BankName, BankBIC: c.BankBIC, BankAccount: c.BankAccount, BankCorrAccount: c.BankCorrAccount,
		HasPaymentDetails: c.HasPaymentDetails(),
		ExpectedDays:      c.ExpectedDays,
		TaxMode:           string(c.TaxMode), TaxModeLabel: c.TaxMode.Label(), TaxRateBps: c.TaxMode.RateBps(),
		InvestorShareBps: c.InvestorShareBps, OrganizerShareBps: c.OrganizerShareBps,
		ClubShareBps: coinvest.ClubShareBps, ClubFee: c.ClubFee,
		DepositShareBps: c.DepositShareBps, DepositTarget: c.DepositTarget(), FundingCap: c.FundingCap(),
		ExpectedAnnualYieldPct: c.ExpectedAnnualYieldPct(),
		Status:                 string(c.Status), FundingTarget: c.FundingTarget, FundedConfirmed: c.FundedConfirmed,
		PledgedConfirmed: c.PledgedConfirmed, RemainingToFund: c.RemainingToFund(),
		ActualPurchasePrice: c.ActualPurchasePrice, ActualSalePrice: c.ActualSalePrice, ActualPreparationCost: c.ActualPreparationCost,
		PurchasedAt: fmtTimePtr(c.PurchasedAt), PreparedAt: fmtTimePtr(c.PreparedAt), SoldAt: fmtTimePtr(c.SoldAt),
		CreatedAt: fmtTime(c.CreatedAt), UpdatedAt: fmtTime(c.UpdatedAt),
		RejectionNote: c.RejectionNote,
	}
}

func toCoinvestDTOWithOrganizer(c *coinvest.CoinvestResale, org *user.User) coinvestDTO {
	dto := toCoinvestDTO(c)
	dto.Organizer = toOrganizerBrief(org)
	return dto
}

func toCoinvestList(items []*coinvest.CoinvestResale) []coinvestDTO {
	out := make([]coinvestDTO, 0, len(items))
	for _, c := range items {
		out = append(out, toCoinvestDTO(c))
	}
	return out
}

type investorBriefDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Telegram string `json:"telegram,omitempty"`
}

func toInvestorBrief(u *user.User) *investorBriefDTO {
	if u == nil {
		return nil
	}
	return &investorBriefDTO{
		ID: u.ID.String(), Name: u.Name, Email: u.Email, Phone: u.Phone, Telegram: u.Telegram,
	}
}

type contributionDTO struct {
	ID            string            `json:"id"`
	CoinvestID    string            `json:"coinvest_id"`
	InvestorID    string            `json:"investor_id"`
	Investor      *investorBriefDTO `json:"investor,omitempty"`
	Amount        int64             `json:"amount"`
	DepositAmount int64             `json:"deposit_amount"`
	RemainderDue  int64             `json:"remainder_due"`
	RemainderPaid bool              `json:"remainder_paid"`
	PaidAmount    int64             `json:"paid_amount"`
	Status        string            `json:"status"`
	CreatedAt     string            `json:"created_at"`
	UpdatedAt     string            `json:"updated_at"`
}

func toContributionDTO(c *contribution.Contribution) contributionDTO {
	return contributionDTO{
		ID: c.ID.String(), CoinvestID: c.CoinvestID.String(), InvestorID: c.InvestorID.String(),
		Amount: c.Amount, DepositAmount: c.DepositAmount, RemainderDue: c.RemainderDue(),
		RemainderPaid: c.RemainderPaid, PaidAmount: c.PaidAmount(), Status: string(c.Status),
		CreatedAt: fmtTime(c.CreatedAt), UpdatedAt: fmtTime(c.UpdatedAt),
	}
}

func toContributionDTOWithInvestor(c *contribution.Contribution, inv *user.User) contributionDTO {
	dto := toContributionDTO(c)
	dto.Investor = toInvestorBrief(inv)
	return dto
}

func toContributionList(items []*contribution.Contribution) []contributionDTO {
	out := make([]contributionDTO, 0, len(items))
	for _, c := range items {
		out = append(out, toContributionDTO(c))
	}
	return out
}

type payoutDTO struct {
	ID          string            `json:"id"`
	CoinvestID  string            `json:"coinvest_id"`
	UserID      string            `json:"user_id"`
	User        *investorBriefDTO `json:"user,omitempty"`
	Role        string            `json:"role"`
	Principal   int64             `json:"principal"`
	ProfitShare int64             `json:"profit_share"`
	Total       int64             `json:"total"`
	Status      string            `json:"status"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
}

func toPayoutDTO(p *payout.Payout) payoutDTO {
	return payoutDTO{
		ID: p.ID.String(), CoinvestID: p.CoinvestID.String(), UserID: p.UserID.String(),
		Role: string(p.Role), Principal: p.Principal, ProfitShare: p.ProfitShare, Total: p.Total,
		Status: string(p.Status), CreatedAt: fmtTime(p.CreatedAt), UpdatedAt: fmtTime(p.UpdatedAt),
	}
}

func toPayoutDTOWithUser(p *payout.Payout, u *user.User) payoutDTO {
	dto := toPayoutDTO(p)
	dto.User = toInvestorBrief(u)
	return dto
}

func toPayoutList(items []*payout.Payout) []payoutDTO {
	out := make([]payoutDTO, 0, len(items))
	for _, p := range items {
		out = append(out, toPayoutDTO(p))
	}
	return out
}

type timelineDTO struct {
	Status    string `json:"status"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

func toTimeline(items []in.TimelineEntry) []timelineDTO {
	out := make([]timelineDTO, 0, len(items))
	for _, e := range items {
		out = append(out, timelineDTO{Status: string(e.Status), Note: e.Note, CreatedAt: fmtTime(e.CreatedAt)})
	}
	return out
}

func mustUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func optionalUUID(s string) (uuid.UUID, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return uuid.Nil, nil
	}
	return uuid.Parse(s)
}

func uuidPtrString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

type bankAccountDTO struct {
	ID              string `json:"id"`
	OrganizerID     string `json:"organizer_id"`
	Label           string `json:"label"`
	PayeeName       string `json:"payee_name"`
	PayeeINN        string `json:"payee_inn"`
	PayeeKPP        string `json:"payee_kpp"`
	BankName        string `json:"bank_name"`
	BankBIC         string `json:"bank_bic"`
	BankAccount     string `json:"bank_account"`
	BankCorrAccount string `json:"bank_corr_account"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

func toBankAccountDTO(a *bankaccount.BankAccount) bankAccountDTO {
	return bankAccountDTO{
		ID: a.ID.String(), OrganizerID: a.OrganizerID.String(), Label: a.Label,
		PayeeName: a.PayeeName, PayeeINN: a.PayeeINN, PayeeKPP: a.PayeeKPP,
		BankName: a.BankName, BankBIC: a.BankBIC, BankAccount: a.BankAccount, BankCorrAccount: a.BankCorrAccount,
		CreatedAt: fmtTime(a.CreatedAt), UpdatedAt: fmtTime(a.UpdatedAt),
	}
}

func toBankAccountList(items []*bankaccount.BankAccount) []bankAccountDTO {
	out := make([]bankAccountDTO, 0, len(items))
	for _, a := range items {
		out = append(out, toBankAccountDTO(a))
	}
	return out
}

type auditLogDTO struct {
	ID         string         `json:"id"`
	OccurredAt string         `json:"occurred_at"`
	ActorID    *string        `json:"actor_id,omitempty"`
	ActorRole  string         `json:"actor_role,omitempty"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   *string        `json:"entity_id,omitempty"`
	Success    bool           `json:"success"`
	Meta       map[string]any `json:"meta"`
}

func toAuditLogDTO(e *audit.Entry) auditLogDTO {
	dto := auditLogDTO{
		ID: e.ID.String(), OccurredAt: fmtTime(e.OccurredAt),
		ActorRole: e.ActorRole, Action: e.Action, EntityType: e.EntityType,
		Success: e.Success, Meta: e.Meta,
	}
	if dto.Meta == nil {
		dto.Meta = map[string]any{}
	}
	dto.ActorID = uuidPtrString(e.ActorID)
	dto.EntityID = uuidPtrString(e.EntityID)
	return dto
}

type requiredDocTypeDTO struct {
	ID           string `json:"id"`
	LotType      string `json:"lot_type"`
	LotTypeLabel string `json:"lot_type_label"`
	Code         string `json:"code"`
	Title        string `json:"title"`
	SortOrder    int    `json:"sort_order"`
	Active       bool   `json:"active"`
	Required     bool   `json:"required"` // то же, что active: обязателен при отправке
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

func toRequiredDocTypeDTO(t *document.RequiredType) requiredDocTypeDTO {
	return requiredDocTypeDTO{
		ID: t.ID.String(), LotType: string(t.LotType), LotTypeLabel: t.LotType.Label(),
		Code: t.Code, Title: t.Title, SortOrder: t.SortOrder, Active: t.Active, Required: t.Active,
		CreatedAt: fmtTime(t.CreatedAt), UpdatedAt: fmtTime(t.UpdatedAt),
	}
}

func toRequiredDocTypeList(items []*document.RequiredType) []requiredDocTypeDTO {
	out := make([]requiredDocTypeDTO, 0, len(items))
	for _, t := range items {
		out = append(out, toRequiredDocTypeDTO(t))
	}
	return out
}

type coinvestDocumentDTO struct {
	ID                     string `json:"id"`
	CoinvestID             string `json:"coinvest_id"`
	RequiredDocumentTypeID string `json:"required_document_type_id,omitempty"`
	Description            string `json:"description,omitempty"`
	OriginalFilename       string `json:"original_filename"`
	ContentType            string `json:"content_type"`
	SizeBytes              int64  `json:"size_bytes"`
	CreatedAt              string `json:"created_at"`
	IsImage                bool   `json:"is_image"`
	IsPDF                  bool   `json:"is_pdf"`
}

func toCoinvestDocumentDTO(f *document.File) coinvestDocumentDTO {
	ct := strings.ToLower(f.ContentType)
	dto := coinvestDocumentDTO{
		ID: f.ID.String(), CoinvestID: f.CoinvestID.String(),
		Description:      f.Description,
		OriginalFilename: f.OriginalFilename,
		ContentType:      f.ContentType,
		SizeBytes:        f.SizeBytes,
		CreatedAt:        fmtTime(f.CreatedAt),
		IsImage:          strings.HasPrefix(ct, "image/"),
		IsPDF:            ct == "application/pdf" || strings.HasSuffix(strings.ToLower(f.OriginalFilename), ".pdf"),
	}
	if f.RequiredDocumentTypeID != nil {
		dto.RequiredDocumentTypeID = f.RequiredDocumentTypeID.String()
	}
	return dto
}

type documentChecklistItemDTO struct {
	Type      requiredDocTypeDTO    `json:"type"`
	Required  bool                  `json:"required"`
	Documents []coinvestDocumentDTO `json:"documents"`
	Uploaded  bool                  `json:"uploaded"`
}

type documentChecklistDTO struct {
	Items []documentChecklistItemDTO `json:"items"`
	Extra []coinvestDocumentDTO      `json:"extra"`
}

func toDocumentChecklist(cl *in.DocumentChecklist) documentChecklistDTO {
	if cl == nil {
		return documentChecklistDTO{Items: []documentChecklistItemDTO{}, Extra: []coinvestDocumentDTO{}}
	}
	out := make([]documentChecklistItemDTO, 0, len(cl.Items))
	for _, it := range cl.Items {
		docs := make([]coinvestDocumentDTO, 0, len(it.Documents))
		for _, f := range it.Documents {
			docs = append(docs, toCoinvestDocumentDTO(f))
		}
		out = append(out, documentChecklistItemDTO{
			Type:      toRequiredDocTypeDTO(it.Type),
			Required:  it.Type.Active,
			Documents: docs,
			Uploaded:  len(docs) > 0,
		})
	}
	extra := make([]coinvestDocumentDTO, 0, len(cl.Extra))
	for _, f := range cl.Extra {
		extra = append(extra, toCoinvestDocumentDTO(f))
	}
	return documentChecklistDTO{Items: out, Extra: extra}
}
