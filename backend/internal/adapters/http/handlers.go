package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/audit"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/contribution"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/domain/payout"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
)

type Handlers struct {
	Log                  *slog.Logger
	Register             in.Register
	Login                in.Login
	SwitchRole           in.SwitchRole
	GetProfile           in.GetProfile
	ListPendingMembers   in.ListPendingMembers
	ApproveMember        in.ApproveMember
	RejectMember         in.RejectMember
	CreateCoinvest       in.CreateCoinvest
	UpdateCoinvest       in.UpdateCoinvest
	SubmitForReview      in.SubmitForReview
	ApproveCoinvest      in.ApproveCoinvest
	RejectCoinvest       in.RejectCoinvest
	WithdrawCoinvest     in.WithdrawCoinvest
	RequestContribution  in.RequestContribution
	ConfirmContribution  in.ConfirmContribution
	ConfirmRemainder     in.ConfirmRemainder
	RejectContribution   in.RejectContribution
	MarkAuctionWon       in.MarkAuctionWon
	MarkAuctionLost      in.MarkAuctionLost
	MarkPrepared         in.MarkPrepared
	MarkSold             in.MarkSold
	ConfirmPayout        in.ConfirmPayout
	ConfirmPayoutReceipt in.ConfirmPayoutReceipt
	ConfirmRefund        in.ConfirmRefund
	MarkRefundSent       in.MarkRefundSent
	ListMine             in.ListMineCoinvests
	ListInvestor         in.ListInvestorCoinvests
	ListClubQueue        in.ListClubQueue
	ListClubLots         in.ListClubLots
	GetCoinvest          in.GetCoinvest
	GetTimeline          in.GetTimeline
	ListContributions    in.ListContributions
	ListPayouts          in.ListPayouts
	ListMyPayouts        in.ListMyPayouts
	ListClubPayouts      in.ListClubPayouts
	ListMyContributions  in.ListMyContributions
	ListAllUsers         in.ListAllUsers
	AdminCreateUser      in.AdminCreateUser
	AdminUpdateUser      in.AdminUpdateUser
	AdminDeleteUser      in.AdminDeleteUser
	ListAllCoinvests     in.ListAllCoinvests
	AdminCreateCoinvest  in.AdminCreateCoinvest
	AdminUpdateCoinvest  in.AdminUpdateCoinvest
	AdminDeleteCoinvest  in.AdminDeleteCoinvest
	ListAuditLogs        in.ListAuditLogs
	ListBankAccounts     in.ListBankAccounts
	CreateBankAccount    in.CreateBankAccount
	UpdateBankAccount    in.UpdateBankAccount
	DeleteBankAccount    in.DeleteBankAccount
	SuggestBanks         in.SuggestBanks

	ListRequiredDocumentTypes       in.ListRequiredDocumentTypes
	AdminCreateRequiredDocumentType in.AdminCreateRequiredDocumentType
	AdminUpdateRequiredDocumentType in.AdminUpdateRequiredDocumentType
	AdminDeleteRequiredDocumentType in.AdminDeleteRequiredDocumentType
	ListCoinvestDocuments           in.ListCoinvestDocuments
	UploadCoinvestDocument          in.UploadCoinvestDocument
	DeleteCoinvestDocument          in.DeleteCoinvestDocument
	GetCoinvestDocumentFile         in.GetCoinvestDocumentFile
}

func (h *Handlers) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email       string    `json:"email"`
		Password    string    `json:"password"`
		Name        string    `json:"name"`
		Role        user.Role `json:"role"`
		Phone       string    `json:"phone"`
		Telegram    string    `json:"telegram"`
		BirthDate   string    `json:"birth_date"`
		CompanyName string    `json:"company_name"`
		About       string    `json:"about"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	res, err := h.Register.Execute(r.Context(), in.RegisterInput{
		Email: body.Email, Password: body.Password, Name: body.Name, Role: body.Role,
		Phone: body.Phone, Telegram: body.Telegram, BirthDate: body.BirthDate,
		CompanyName: body.CompanyName, About: body.About,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, authResponse{User: toUserDTO(res.User), Message: res.Message})
}

func (h *Handlers) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	res, err := h.Login.Execute(r.Context(), in.LoginInput{Email: body.Email, Password: body.Password})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse{Token: res.Token, User: toUserDTO(res.User)})
}

func (h *Handlers) SwitchRoleHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Role string `json:"role"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	res, err := h.SwitchRole.Execute(r.Context(), UserIDFromCtx(r.Context()), user.Role(body.Role))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse{Token: res.Token, User: toUserDTO(res.User)})
}

func (h *Handlers) MeHandler(w http.ResponseWriter, r *http.Request) {
	u, err := h.GetProfile.Execute(r.Context(), UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (h *Handlers) ListPendingMembersHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListPendingMembers.Execute(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserList(items))
}

func (h *Handlers) ApproveMemberHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	u, err := h.ApproveMember.Execute(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (h *Handlers) RejectMemberHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	_ = decodeJSON(r, &body)
	u, err := h.RejectMember.Execute(r.Context(), id, body.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (h *Handlers) CreateCoinvestHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LotType           string              `json:"lot_type"`
		Location          string              `json:"location"`
		ObjectName        string              `json:"object_name"`
		AuctionURL        string              `json:"auction_url"`
		AnalysisNote      string              `json:"analysis_note"`
		PurchasePrice     int64               `json:"purchase_price"`
		ExpectedSalePrice int64               `json:"expected_sale_price"`
		PreparationCost   int64               `json:"preparation_cost"`
		MinContribution   int64               `json:"min_contribution"`
		ExpectedSaleAt    string              `json:"expected_sale_at"`
		FundingEndsAt     string              `json:"funding_ends_at"`
		AuctionAt         string              `json:"auction_at"`
		PaymentAccountID  string              `json:"payment_account_id"`
		NewPaymentAccount *paymentAccountBody `json:"payment_account"`
		TaxMode           string              `json:"tax_mode"`
		InvestorShareBps  int                 `json:"investor_share_bps"`
		OrganizerShareBps int                 `json:"organizer_share_bps"`
		DepositShareBps   int                 `json:"deposit_share_bps"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	accID, err := optionalUUID(body.PaymentAccountID)
	if err != nil {
		writeError(w, domain.Invalid("Некорректный payment_account_id"))
		return
	}
	c, err := h.CreateCoinvest.Execute(r.Context(), in.CreateCoinvestInput{
		OrganizerID: UserIDFromCtx(r.Context()),
		LotType:     body.LotType,
		Location:    body.Location, ObjectName: body.ObjectName, AuctionURL: body.AuctionURL, AnalysisNote: body.AnalysisNote,
		PurchasePrice: body.PurchasePrice, ExpectedSalePrice: body.ExpectedSalePrice, PreparationCost: body.PreparationCost,
		MinContribution: body.MinContribution,
		ExpectedSaleAt:  body.ExpectedSaleAt, FundingEndsAt: body.FundingEndsAt, AuctionAt: body.AuctionAt,
		PaymentAccountID: accID, NewPaymentAccount: body.NewPaymentAccount.toInput(),
		TaxMode:          body.TaxMode,
		InvestorShareBps: body.InvestorShareBps, OrganizerShareBps: body.OrganizerShareBps,
		DepositShareBps: body.DepositShareBps,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toCoinvestDTO(c))
}

func (h *Handlers) UpdateCoinvestHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		LotType           string              `json:"lot_type"`
		Location          string              `json:"location"`
		ObjectName        string              `json:"object_name"`
		AuctionURL        string              `json:"auction_url"`
		AnalysisNote      string              `json:"analysis_note"`
		PurchasePrice     int64               `json:"purchase_price"`
		ExpectedSalePrice int64               `json:"expected_sale_price"`
		PreparationCost   int64               `json:"preparation_cost"`
		MinContribution   int64               `json:"min_contribution"`
		ExpectedSaleAt    string              `json:"expected_sale_at"`
		FundingEndsAt     string              `json:"funding_ends_at"`
		AuctionAt         string              `json:"auction_at"`
		PaymentAccountID  string              `json:"payment_account_id"`
		NewPaymentAccount *paymentAccountBody `json:"payment_account"`
		TaxMode           string              `json:"tax_mode"`
		InvestorShareBps  int                 `json:"investor_share_bps"`
		OrganizerShareBps int                 `json:"organizer_share_bps"`
		DepositShareBps   int                 `json:"deposit_share_bps"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	accID, err := optionalUUID(body.PaymentAccountID)
	if err != nil {
		writeError(w, domain.Invalid("Некорректный payment_account_id"))
		return
	}
	c, err := h.UpdateCoinvest.Execute(r.Context(), in.UpdateCoinvestInput{
		CoinvestID:  id,
		OrganizerID: UserIDFromCtx(r.Context()),
		LotType:     body.LotType,
		Location:    body.Location, ObjectName: body.ObjectName, AuctionURL: body.AuctionURL, AnalysisNote: body.AnalysisNote,
		PurchasePrice: body.PurchasePrice, ExpectedSalePrice: body.ExpectedSalePrice, PreparationCost: body.PreparationCost,
		MinContribution: body.MinContribution,
		ExpectedSaleAt:  body.ExpectedSaleAt, FundingEndsAt: body.FundingEndsAt, AuctionAt: body.AuctionAt,
		PaymentAccountID: accID, NewPaymentAccount: body.NewPaymentAccount.toInput(),
		TaxMode:          body.TaxMode,
		InvestorShareBps: body.InvestorShareBps, OrganizerShareBps: body.OrganizerShareBps,
		DepositShareBps: body.DepositShareBps,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) ListMineHandler(w http.ResponseWriter, r *http.Request) {
	archived := r.URL.Query().Get("archived") == "1"
	items, err := h.ListMine.Execute(r.Context(), UserIDFromCtx(r.Context()), archived)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]coinvestDTO, 0, len(items))
	for _, row := range items {
		dto := toCoinvestDTO(row.Coinvest)
		dto.PendingContributionsCount = row.PendingContributionCount
		dto.PendingContributionsAmount = row.PendingContributionAmount
		dto.RefundPendingCount = row.RefundPendingCount
		dto.RefundPendingAmount = row.RefundPendingAmount
		out = append(out, dto)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handlers) ListInvestorHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListInvestor.Execute(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichCoinvestList(r, items))
}

func (h *Handlers) ListClubQueueHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListClubQueue.Execute(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichCoinvestList(r, items))
}

func (h *Handlers) ListClubLotsHandler(w http.ResponseWriter, r *http.Request) {
	archived := r.URL.Query().Get("archived") == "1"
	items, err := h.ListClubLots.Execute(r.Context(), archived)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichCoinvestList(r, items))
}

func (h *Handlers) GetCoinvestHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	details, err := h.GetCoinvest.Execute(r.Context(), id, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	dto := h.enrichCoinvest(r, details.Coinvest)
	dto.AvailableToApply = details.AvailableToApply
	writeJSON(w, http.StatusOK, dto)
}

func (h *Handlers) enrichCoinvest(r *http.Request, c *coinvest.CoinvestResale) coinvestDTO {
	org, err := h.GetProfile.Execute(r.Context(), c.OrganizerID)
	if err != nil {
		return toCoinvestDTO(c)
	}
	return toCoinvestDTOWithOrganizer(c, org)
}

func (h *Handlers) enrichCoinvestList(r *http.Request, items []*coinvest.CoinvestResale) []coinvestDTO {
	out := make([]coinvestDTO, 0, len(items))
	cache := map[string]*user.User{}
	for _, c := range items {
		key := c.OrganizerID.String()
		org, ok := cache[key]
		if !ok {
			org, _ = h.GetProfile.Execute(r.Context(), c.OrganizerID)
			cache[key] = org
		}
		out = append(out, toCoinvestDTOWithOrganizer(c, org))
	}
	return out
}

func (h *Handlers) GetOrganizerPublicHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	u, err := h.GetProfile.Execute(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	if !u.HasRole(user.RoleOrganizer) {
		writeError(w, domain.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, toOrganizerBrief(u))
}

func (h *Handlers) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	u, err := h.GetProfile.Execute(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	// investors only see public organizer fields
	if RoleFromCtx(r.Context()) == user.RoleInvestor {
		if !u.HasRole(user.RoleOrganizer) {
			writeError(w, domain.ErrForbidden)
			return
		}
		writeJSON(w, http.StatusOK, toOrganizerBrief(u))
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (h *Handlers) SubmitHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.SubmitForReview.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) WithdrawHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.WithdrawCoinvest.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) ApproveHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.ApproveCoinvest.Execute(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) RejectHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	_ = decodeJSON(r, &body)
	c, err := h.RejectCoinvest.Execute(r.Context(), id, body.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) RequestContributionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		Amount int64 `json:"amount"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	c, err := h.RequestContribution.Execute(r.Context(), in.RequestContributionInput{
		CoinvestID: id, InvestorID: UserIDFromCtx(r.Context()), Amount: body.Amount,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toContributionDTO(c))
}

func (h *Handlers) ConfirmContributionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.ConfirmContribution.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContributionDTO(c))
}

func (h *Handlers) ConfirmRemainderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.ConfirmRemainder.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContributionDTO(c))
}

func (h *Handlers) RejectContributionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.RejectContribution.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContributionDTO(c))
}

func (h *Handlers) ConfirmRefundHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.ConfirmRefund.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContributionDTO(c))
}

func (h *Handlers) MarkRefundSentHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.MarkRefundSent.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContributionDTO(c))
}

func (h *Handlers) AuctionWonHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		ActualPurchase int64 `json:"actual_purchase_price"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	c, err := h.MarkAuctionWon.Execute(r.Context(), in.MarkAuctionWonInput{
		CoinvestID: id, OrganizerID: UserIDFromCtx(r.Context()), ActualPurchase: body.ActualPurchase,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) AuctionLostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	c, err := h.MarkAuctionLost.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) PreparedHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		ActualPrep int64 `json:"actual_preparation_cost"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	c, err := h.MarkPrepared.Execute(r.Context(), in.MarkPreparedInput{
		CoinvestID: id, OrganizerID: UserIDFromCtx(r.Context()), ActualPrep: body.ActualPrep,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) SoldHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		ActualSale int64 `json:"actual_sale_price"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	c, err := h.MarkSold.Execute(r.Context(), in.MarkSoldInput{
		CoinvestID: id, OrganizerID: UserIDFromCtx(r.Context()), ActualSale: body.ActualSale,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCoinvestDTO(c))
}

func (h *Handlers) ConfirmPayoutHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	p, err := h.ConfirmPayout.Execute(r.Context(), id, UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPayoutDTO(p))
}

func (h *Handlers) ConfirmPayoutReceiptHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	p, err := h.ConfirmPayoutReceipt.Execute(r.Context(), id, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPayoutDTO(p))
}

func (h *Handlers) TimelineHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	items, err := h.GetTimeline.Execute(r.Context(), id, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toTimeline(items))
}

func (h *Handlers) ListContributionsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	items, err := h.ListContributions.Execute(r.Context(), id, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichContributionList(r, items))
}

func (h *Handlers) enrichContributionList(r *http.Request, items []*contribution.Contribution) []contributionDTO {
	out := make([]contributionDTO, 0, len(items))
	cache := map[string]*user.User{}
	for _, c := range items {
		key := c.InvestorID.String()
		inv, ok := cache[key]
		if !ok {
			inv, _ = h.GetProfile.Execute(r.Context(), c.InvestorID)
			cache[key] = inv
		}
		out = append(out, toContributionDTOWithInvestor(c, inv))
	}
	return out
}

func (h *Handlers) ListPayoutsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	items, err := h.ListPayouts.Execute(r.Context(), id, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichPayoutList(r, items))
}

func (h *Handlers) ListMyPayoutsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListMyPayouts.Execute(r.Context(), UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichPayoutList(r, items))
}

func (h *Handlers) ListClubPayoutsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListClubPayouts.Execute(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichPayoutList(r, items))
}

func (h *Handlers) enrichPayoutList(r *http.Request, items []*payout.Payout) []payoutDTO {
	out := make([]payoutDTO, 0, len(items))
	cache := map[string]*user.User{}
	for _, p := range items {
		key := p.UserID.String()
		u, ok := cache[key]
		if !ok {
			u, _ = h.GetProfile.Execute(r.Context(), p.UserID)
			cache[key] = u
		}
		out = append(out, toPayoutDTOWithUser(p, u))
	}
	return out
}

func (h *Handlers) ListMyContributionsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListMyContributions.Execute(r.Context(), UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toContributionList(items))
}

func (h *Handlers) AdminListUsersHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListAllUsers.Execute(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]userDTO, 0, len(items))
	for _, u := range items {
		out = append(out, toUserDTO(u))
	}
	writeJSON(w, http.StatusOK, out)
}

func parseRolesBody(roles []string, role string) ([]user.Role, user.Role) {
	out := make([]user.Role, 0, len(roles))
	for _, r := range roles {
		out = append(out, user.Role(strings.TrimSpace(r)))
	}
	return out, user.Role(strings.TrimSpace(role))
}

func (h *Handlers) AdminCreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email          string   `json:"email"`
		Password       string   `json:"password"`
		Name           string   `json:"name"`
		Role           string   `json:"role"`
		Roles          []string `json:"roles"`
		Phone          string   `json:"phone"`
		Telegram       string   `json:"telegram"`
		BirthDate      string   `json:"birth_date"`
		CompanyName    string   `json:"company_name"`
		About          string   `json:"about"`
		ApprovalStatus string   `json:"approval_status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	roles, active := parseRolesBody(body.Roles, body.Role)
	u, err := h.AdminCreateUser.Execute(r.Context(), in.AdminCreateUserInput{
		Email: body.Email, Password: body.Password, Name: body.Name, Role: active, Roles: roles,
		Phone: body.Phone, Telegram: body.Telegram, BirthDate: body.BirthDate,
		CompanyName: body.CompanyName, About: body.About,
		ApprovalStatus: user.ApprovalStatus(body.ApprovalStatus),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserDTO(u))
}

func (h *Handlers) AdminUpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		Email          string   `json:"email"`
		Password       string   `json:"password"`
		Name           string   `json:"name"`
		Role           string   `json:"role"`
		Roles          []string `json:"roles"`
		Phone          string   `json:"phone"`
		Telegram       string   `json:"telegram"`
		BirthDate      string   `json:"birth_date"`
		CompanyName    string   `json:"company_name"`
		About          string   `json:"about"`
		ApprovalStatus string   `json:"approval_status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	roles, active := parseRolesBody(body.Roles, body.Role)
	u, err := h.AdminUpdateUser.Execute(r.Context(), in.AdminUpdateUserInput{
		UserID: id, Email: body.Email, Password: body.Password, Name: body.Name, Role: active, Roles: roles,
		Phone: body.Phone, Telegram: body.Telegram, BirthDate: body.BirthDate,
		CompanyName: body.CompanyName, About: body.About,
		ApprovalStatus: user.ApprovalStatus(body.ApprovalStatus),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(u))
}

func (h *Handlers) AdminDeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	if err := h.AdminDeleteUser.Execute(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) AdminListAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	limit := 100
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = n
		}
	}
	items, err := h.ListAuditLogs.Execute(r.Context(), audit.ListFilter{
		Action:     strings.TrimSpace(r.URL.Query().Get("action")),
		EntityType: strings.TrimSpace(r.URL.Query().Get("entity_type")),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]auditLogDTO, 0, len(items))
	for _, e := range items {
		out = append(out, toAuditLogDTO(e))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handlers) AdminListCoinvestsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListAllCoinvests.Execute(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichCoinvestList(r, items))
}

func decodeAdminCoinvestBody(r *http.Request) (struct {
	OrganizerID       string              `json:"organizer_id"`
	LotType           string              `json:"lot_type"`
	Location          string              `json:"location"`
	ObjectName        string              `json:"object_name"`
	AuctionURL        string              `json:"auction_url"`
	AnalysisNote      string              `json:"analysis_note"`
	PurchasePrice     int64               `json:"purchase_price"`
	ExpectedSalePrice int64               `json:"expected_sale_price"`
	PreparationCost   int64               `json:"preparation_cost"`
	MinContribution   int64               `json:"min_contribution"`
	ExpectedSaleAt    string              `json:"expected_sale_at"`
	FundingEndsAt     string              `json:"funding_ends_at"`
	AuctionAt         string              `json:"auction_at"`
	PaymentAccountID  string              `json:"payment_account_id"`
	NewPaymentAccount *paymentAccountBody `json:"payment_account"`
	TaxMode           string              `json:"tax_mode"`
	InvestorShareBps  int                 `json:"investor_share_bps"`
	OrganizerShareBps int                 `json:"organizer_share_bps"`
	DepositShareBps   int                 `json:"deposit_share_bps"`
}, error) {
	var body struct {
		OrganizerID       string              `json:"organizer_id"`
		LotType           string              `json:"lot_type"`
		Location          string              `json:"location"`
		ObjectName        string              `json:"object_name"`
		AuctionURL        string              `json:"auction_url"`
		AnalysisNote      string              `json:"analysis_note"`
		PurchasePrice     int64               `json:"purchase_price"`
		ExpectedSalePrice int64               `json:"expected_sale_price"`
		PreparationCost   int64               `json:"preparation_cost"`
		MinContribution   int64               `json:"min_contribution"`
		ExpectedSaleAt    string              `json:"expected_sale_at"`
		FundingEndsAt     string              `json:"funding_ends_at"`
		AuctionAt         string              `json:"auction_at"`
		PaymentAccountID  string              `json:"payment_account_id"`
		NewPaymentAccount *paymentAccountBody `json:"payment_account"`
		TaxMode           string              `json:"tax_mode"`
		InvestorShareBps  int                 `json:"investor_share_bps"`
		OrganizerShareBps int                 `json:"organizer_share_bps"`
		DepositShareBps   int                 `json:"deposit_share_bps"`
	}
	err := decodeJSON(r, &body)
	return body, err
}

func (h *Handlers) AdminCreateCoinvestHandler(w http.ResponseWriter, r *http.Request) {
	body, err := decodeAdminCoinvestBody(r)
	if err != nil {
		writeError(w, err)
		return
	}
	orgID, err := mustUUID(body.OrganizerID)
	if err != nil {
		writeError(w, domain.Invalid("Укажите организатора лота"))
		return
	}
	accID, err := optionalUUID(body.PaymentAccountID)
	if err != nil {
		writeError(w, domain.Invalid("Некорректный payment_account_id"))
		return
	}
	c, err := h.AdminCreateCoinvest.Execute(r.Context(), in.AdminCreateCoinvestInput{
		OrganizerID: orgID, LotType: body.LotType,
		Location: body.Location, ObjectName: body.ObjectName, AuctionURL: body.AuctionURL, AnalysisNote: body.AnalysisNote,
		PurchasePrice: body.PurchasePrice, ExpectedSalePrice: body.ExpectedSalePrice, PreparationCost: body.PreparationCost,
		MinContribution: body.MinContribution, ExpectedSaleAt: body.ExpectedSaleAt, FundingEndsAt: body.FundingEndsAt, AuctionAt: body.AuctionAt,
		PaymentAccountID: accID, NewPaymentAccount: body.NewPaymentAccount.toInput(),
		TaxMode: body.TaxMode, InvestorShareBps: body.InvestorShareBps, OrganizerShareBps: body.OrganizerShareBps,
		DepositShareBps: body.DepositShareBps,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, h.enrichCoinvest(r, c))
}

func (h *Handlers) AdminUpdateCoinvestHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	body, err := decodeAdminCoinvestBody(r)
	if err != nil {
		writeError(w, err)
		return
	}
	orgID, err := mustUUID(body.OrganizerID)
	if err != nil {
		writeError(w, domain.Invalid("Укажите организатора лота"))
		return
	}
	accID, err := optionalUUID(body.PaymentAccountID)
	if err != nil {
		writeError(w, domain.Invalid("Некорректный payment_account_id"))
		return
	}
	c, err := h.AdminUpdateCoinvest.Execute(r.Context(), in.AdminUpdateCoinvestInput{
		CoinvestID: id, OrganizerID: orgID, LotType: body.LotType,
		Location: body.Location, ObjectName: body.ObjectName, AuctionURL: body.AuctionURL, AnalysisNote: body.AnalysisNote,
		PurchasePrice: body.PurchasePrice, ExpectedSalePrice: body.ExpectedSalePrice, PreparationCost: body.PreparationCost,
		MinContribution: body.MinContribution, ExpectedSaleAt: body.ExpectedSaleAt, FundingEndsAt: body.FundingEndsAt, AuctionAt: body.AuctionAt,
		PaymentAccountID: accID, NewPaymentAccount: body.NewPaymentAccount.toInput(),
		TaxMode: body.TaxMode, InvestorShareBps: body.InvestorShareBps, OrganizerShareBps: body.OrganizerShareBps,
		DepositShareBps: body.DepositShareBps,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.enrichCoinvest(r, c))
}

func (h *Handlers) AdminDeleteCoinvestHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	if err := h.AdminDeleteCoinvest.Execute(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type paymentAccountBody struct {
	Label           string `json:"label"`
	PayeeName       string `json:"payee_name"`
	PayeeINN        string `json:"payee_inn"`
	PayeeKPP        string `json:"payee_kpp"`
	BankName        string `json:"bank_name"`
	BankBIC         string `json:"bank_bic"`
	BankAccount     string `json:"bank_account"`
	BankCorrAccount string `json:"bank_corr_account"`
}

func (b *paymentAccountBody) toInput() *in.PaymentAccountInput {
	if b == nil {
		return nil
	}
	return &in.PaymentAccountInput{
		Label: b.Label, PayeeName: b.PayeeName, PayeeINN: b.PayeeINN, PayeeKPP: b.PayeeKPP,
		BankName: b.BankName, BankBIC: b.BankBIC, BankAccount: b.BankAccount, BankCorrAccount: b.BankCorrAccount,
	}
}

func (h *Handlers) ListMyBankAccountsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.ListBankAccounts.Execute(r.Context(), UserIDFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBankAccountList(items))
}

func (h *Handlers) CreateMyBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	var body paymentAccountBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	a, err := h.CreateBankAccount.Execute(r.Context(), in.CreateBankAccountInput{
		OrganizerID: UserIDFromCtx(r.Context()),
		Label:       body.Label, PayeeName: body.PayeeName, PayeeINN: body.PayeeINN, PayeeKPP: body.PayeeKPP,
		BankName: body.BankName, BankBIC: body.BankBIC, BankAccount: body.BankAccount, BankCorrAccount: body.BankCorrAccount,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBankAccountDTO(a))
}

func (h *Handlers) UpdateMyBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body paymentAccountBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	a, err := h.UpdateBankAccount.Execute(r.Context(), in.UpdateBankAccountInput{
		AccountID: id, OrganizerID: UserIDFromCtx(r.Context()), AsAdmin: false,
		Label: body.Label, PayeeName: body.PayeeName, PayeeINN: body.PayeeINN, PayeeKPP: body.PayeeKPP,
		BankName: body.BankName, BankBIC: body.BankBIC, BankAccount: body.BankAccount, BankCorrAccount: body.BankCorrAccount,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBankAccountDTO(a))
}

func (h *Handlers) DeleteMyBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	if err := h.DeleteBankAccount.Execute(r.Context(), id, UserIDFromCtx(r.Context()), false); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) AdminListBankAccountsHandler(w http.ResponseWriter, r *http.Request) {
	orgID, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	items, err := h.ListBankAccounts.Execute(r.Context(), orgID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBankAccountList(items))
}

func (h *Handlers) AdminCreateBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	orgID, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body paymentAccountBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	a, err := h.CreateBankAccount.Execute(r.Context(), in.CreateBankAccountInput{
		OrganizerID: orgID,
		Label:       body.Label, PayeeName: body.PayeeName, PayeeINN: body.PayeeINN, PayeeKPP: body.PayeeKPP,
		BankName: body.BankName, BankBIC: body.BankBIC, BankAccount: body.BankAccount, BankCorrAccount: body.BankCorrAccount,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBankAccountDTO(a))
}

func (h *Handlers) SuggestBanksHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	items, err := h.SuggestBanks.Execute(r.Context(), q)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]map[string]string, 0, len(items))
	for _, s := range items {
		out = append(out, map[string]string{
			"bic":                   s.BIC,
			"name":                  s.Name,
			"correspondent_account": s.CorrespondentAccount,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handlers) ListRequiredDocumentTypesHandler(w http.ResponseWriter, r *http.Request) {
	lotType := r.URL.Query().Get("lot_type")
	items, err := h.ListRequiredDocumentTypes.Execute(r.Context(), lotType, true)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toRequiredDocTypeList(items))
}

func (h *Handlers) AdminListRequiredDocumentTypesHandler(w http.ResponseWriter, r *http.Request) {
	lotType := r.URL.Query().Get("lot_type")
	activeOnly := r.URL.Query().Get("active_only") == "1"
	items, err := h.ListRequiredDocumentTypes.Execute(r.Context(), lotType, activeOnly)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toRequiredDocTypeList(items))
}

func (h *Handlers) AdminCreateRequiredDocumentTypeHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		LotType   string `json:"lot_type"`
		Code      string `json:"code"`
		Title     string `json:"title"`
		SortOrder int    `json:"sort_order"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	t, err := h.AdminCreateRequiredDocumentType.Execute(r.Context(), in.AdminCreateRequiredDocumentTypeInput{
		LotType: body.LotType, Code: body.Code, Title: body.Title, SortOrder: body.SortOrder,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toRequiredDocTypeDTO(t))
}

func (h *Handlers) AdminUpdateRequiredDocumentTypeHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	var body struct {
		Title     string `json:"title"`
		SortOrder int    `json:"sort_order"`
		Active    bool   `json:"active"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	t, err := h.AdminUpdateRequiredDocumentType.Execute(r.Context(), in.AdminUpdateRequiredDocumentTypeInput{
		ID: id, Title: body.Title, SortOrder: body.SortOrder, Active: body.Active,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toRequiredDocTypeDTO(t))
}

func (h *Handlers) AdminDeleteRequiredDocumentTypeHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	if err := h.AdminDeleteRequiredDocumentType.Execute(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ListCoinvestDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	cl, err := h.ListCoinvestDocuments.Execute(r.Context(), id, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentChecklist(cl))
}

// Matches nginx's request limit and leaves 4 MiB for multipart overhead.
const maxDocumentUploadRequestBytes = 64 << 20

func (h *Handlers) UploadCoinvestDocumentHandler(w http.ResponseWriter, r *http.Request) {
	coinvestID, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	if r.ContentLength > maxDocumentUploadRequestBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Размер запроса не должен превышать 64 МБ"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentUploadRequestBytes)
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Размер запроса не должен превышать 64 МБ"})
			return
		}
		writeError(w, domain.Invalid("Некорректный multipart-запрос"))
		return
	}

	var typeID *uuid.UUID
	if raw := strings.TrimSpace(r.FormValue("required_document_type_id")); raw != "" {
		id, err := mustUUID(raw)
		if err != nil {
			writeError(w, domain.Invalid("Некорректный required_document_type_id"))
			return
		}
		typeID = &id
	}
	description := strings.TrimSpace(r.FormValue("description"))

	headers := r.MultipartForm.File["file"]
	if len(headers) == 0 {
		headers = r.MultipartForm.File["files"]
	}
	if len(headers) == 0 {
		writeError(w, domain.Invalid("Прикрепите файл (поле file или files)"))
		return
	}
	// Validate size limits for the whole batch before saving its first file.
	var totalBytes int64
	for _, header := range headers {
		if header.Size > document.MaxFileBytes {
			writeError(w, domain.Invalid("Размер файла не должен превышать 15 МБ"))
			return
		}
		totalBytes += header.Size
	}
	if totalBytes > document.MaxBatchBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Общий размер файлов не должен превышать 60 МБ"})
		return
	}

	created := make([]coinvestDocumentDTO, 0, len(headers))
	for _, header := range headers {
		file, err := header.Open()
		if err != nil {
			writeError(w, domain.Invalid("Не удалось прочитать файл"))
			return
		}
		f, err := h.UploadCoinvestDocument.Execute(r.Context(), in.UploadCoinvestDocumentInput{
			CoinvestID:             coinvestID,
			OrganizerID:            UserIDFromCtx(r.Context()),
			RequiredDocumentTypeID: typeID,
			Description:            description,
			Filename:               filepath.Base(header.Filename),
			ContentType:            header.Header.Get("Content-Type"),
			Reader:                 file,
			SizeHint:               header.Size,
		})
		file.Close()
		if err != nil {
			writeError(w, err)
			return
		}
		created = append(created, toCoinvestDocumentDTO(f))
	}
	if len(created) == 1 {
		writeJSON(w, http.StatusCreated, created[0])
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"documents": created})
}

func (h *Handlers) DeleteCoinvestDocumentHandler(w http.ResponseWriter, r *http.Request) {
	coinvestID, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	docID, err := mustUUID(chi.URLParam(r, "docID"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	if err := h.DeleteCoinvestDocument.Execute(r.Context(), coinvestID, docID, UserIDFromCtx(r.Context())); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) DownloadCoinvestDocumentHandler(w http.ResponseWriter, r *http.Request) {
	coinvestID, err := mustUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	docID, err := mustUUID(chi.URLParam(r, "docID"))
	if err != nil {
		writeError(w, domain.ErrInvalidInput)
		return
	}
	res, err := h.GetCoinvestDocumentFile.Execute(r.Context(), coinvestID, docID, UserIDFromCtx(r.Context()), RoleFromCtx(r.Context()))
	if err != nil {
		writeError(w, err)
		return
	}
	defer res.Reader.Close()

	ct := res.File.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(res.File.OriginalFilename, `"`, ``)+`"`)
	if res.File.SizeBytes > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(res.File.SizeBytes, 10))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, res.Reader)
}
