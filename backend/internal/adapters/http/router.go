package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

func NewRouter(h *Handlers, tokens out.TokenService) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))
	r.Use(LoggerMiddleware{Log: h.Log}.Wrap)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.RegisterHandler)
		r.Post("/login", h.LoginHandler)
	})

	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(tokens))
		r.Get("/me", h.MeHandler)
		r.Post("/auth/switch-role", h.SwitchRoleHandler)

		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests", h.CreateCoinvestHandler)
		r.With(RequireRole(user.RoleOrganizer)).Put("/coinvests/{id}", h.UpdateCoinvestHandler)
		r.With(RequireRole(user.RoleOrganizer)).Get("/coinvests/mine", h.ListMineHandler)
		r.With(RequireRole(user.RoleOrganizer)).Get("/organizer/bank-accounts", h.ListMyBankAccountsHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/organizer/bank-accounts", h.CreateMyBankAccountHandler)
		r.With(RequireRole(user.RoleOrganizer)).Put("/organizer/bank-accounts/{id}", h.UpdateMyBankAccountHandler)
		r.With(RequireRole(user.RoleOrganizer)).Delete("/organizer/bank-accounts/{id}", h.DeleteMyBankAccountHandler)
		r.With(RequireRole(user.RoleOrganizer, user.RoleAdmin)).Get("/banks/suggest", h.SuggestBanksHandler)
		r.With(RequireRole(user.RoleOrganizer, user.RoleAdmin)).Get("/required-document-types", h.ListRequiredDocumentTypesHandler)
		r.With(RequireRole(user.RoleOrganizer, user.RoleClub, user.RoleAdmin)).Get("/coinvests/{id}/documents", h.ListCoinvestDocumentsHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/documents", h.UploadCoinvestDocumentHandler)
		r.With(RequireRole(user.RoleOrganizer)).Delete("/coinvests/{id}/documents/{docID}", h.DeleteCoinvestDocumentHandler)
		r.With(RequireRole(user.RoleOrganizer, user.RoleClub, user.RoleAdmin)).Get("/coinvests/{id}/documents/{docID}/file", h.DownloadCoinvestDocumentHandler)
		r.With(RequireRole(user.RoleInvestor, user.RoleClub, user.RoleOrganizer)).Get("/coinvests", h.ListInvestorHandler)
		r.With(RequireRole(user.RoleInvestor, user.RoleOrganizer, user.RoleClub)).Get("/coinvests/{id}", h.GetCoinvestHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/submit", h.SubmitHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/withdraw", h.WithdrawHandler)
		r.With(RequireRole(user.RoleClub)).Post("/coinvests/{id}/approve", h.ApproveHandler)
		r.With(RequireRole(user.RoleClub)).Post("/coinvests/{id}/reject", h.RejectHandler)
		r.With(RequireRole(user.RoleClub)).Get("/club/queue", h.ListClubQueueHandler)
		r.With(RequireRole(user.RoleClub)).Get("/club/coinvests", h.ListClubLotsHandler)
		r.With(RequireRole(user.RoleClub)).Get("/club/members/pending", h.ListPendingMembersHandler)
		r.With(RequireRole(user.RoleClub)).Post("/club/members/{id}/approve", h.ApproveMemberHandler)
		r.With(RequireRole(user.RoleClub)).Post("/club/members/{id}/reject", h.RejectMemberHandler)
		r.With(RequireRole(user.RoleClub, user.RoleInvestor)).Get("/users/{id}", h.GetUserHandler)
		r.With(RequireRole(user.RoleInvestor, user.RoleClub)).Get("/organizers/{id}/public", h.GetOrganizerPublicHandler)

		r.With(RequireRole(user.RoleInvestor)).Post("/coinvests/{id}/contributions", h.RequestContributionHandler)
		r.With(RequireRole(user.RoleInvestor, user.RoleOrganizer, user.RoleClub)).Get("/coinvests/{id}/contributions", h.ListContributionsHandler)
		r.With(RequireRole(user.RoleInvestor)).Get("/contributions/mine", h.ListMyContributionsHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/contributions/{id}/confirm", h.ConfirmContributionHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/contributions/{id}/remainder", h.ConfirmRemainderHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/contributions/{id}/reject", h.RejectContributionHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/contributions/{id}/refund-sent", h.MarkRefundSentHandler)
		r.With(RequireRole(user.RoleInvestor)).Post("/contributions/{id}/refund", h.ConfirmRefundHandler)

		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/auction-won", h.AuctionWonHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/auction-lost", h.AuctionLostHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/prepared", h.PreparedHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/coinvests/{id}/sold", h.SoldHandler)

		r.With(RequireRole(user.RoleInvestor, user.RoleOrganizer, user.RoleClub)).Get("/coinvests/{id}/timeline", h.TimelineHandler)
		r.With(RequireRole(user.RoleInvestor, user.RoleOrganizer, user.RoleClub)).Get("/coinvests/{id}/payouts", h.ListPayoutsHandler)
		r.With(RequireRole(user.RoleInvestor)).Get("/payouts/mine", h.ListMyPayoutsHandler)
		r.With(RequireRole(user.RoleClub)).Get("/payouts/club", h.ListClubPayoutsHandler)
		r.With(RequireRole(user.RoleOrganizer)).Post("/payouts/{id}/confirm", h.ConfirmPayoutHandler)
		r.With(RequireRole(user.RoleInvestor, user.RoleClub)).Post("/payouts/{id}/receipt", h.ConfirmPayoutReceiptHandler)

		r.With(RequireRole(user.RoleAdmin)).Get("/admin/users", h.AdminListUsersHandler)
		r.With(RequireRole(user.RoleAdmin)).Post("/admin/users", h.AdminCreateUserHandler)
		r.With(RequireRole(user.RoleAdmin)).Put("/admin/users/{id}", h.AdminUpdateUserHandler)
		r.With(RequireRole(user.RoleAdmin)).Delete("/admin/users/{id}", h.AdminDeleteUserHandler)
		r.With(RequireRole(user.RoleAdmin)).Get("/admin/coinvests", h.AdminListCoinvestsHandler)
		r.With(RequireRole(user.RoleAdmin)).Post("/admin/coinvests", h.AdminCreateCoinvestHandler)
		r.With(RequireRole(user.RoleAdmin)).Put("/admin/coinvests/{id}", h.AdminUpdateCoinvestHandler)
		r.With(RequireRole(user.RoleAdmin)).Delete("/admin/coinvests/{id}", h.AdminDeleteCoinvestHandler)
		r.With(RequireRole(user.RoleAdmin)).Get("/admin/audit-logs", h.AdminListAuditLogsHandler)
		r.With(RequireRole(user.RoleAdmin)).Get("/admin/organizers/{id}/bank-accounts", h.AdminListBankAccountsHandler)
		r.With(RequireRole(user.RoleAdmin)).Post("/admin/organizers/{id}/bank-accounts", h.AdminCreateBankAccountHandler)
		r.With(RequireRole(user.RoleAdmin)).Get("/admin/required-document-types", h.AdminListRequiredDocumentTypesHandler)
		r.With(RequireRole(user.RoleAdmin)).Post("/admin/required-document-types", h.AdminCreateRequiredDocumentTypeHandler)
		r.With(RequireRole(user.RoleAdmin)).Put("/admin/required-document-types/{id}", h.AdminUpdateRequiredDocumentTypeHandler)
		r.With(RequireRole(user.RoleAdmin)).Delete("/admin/required-document-types/{id}", h.AdminDeleteRequiredDocumentTypeHandler)
	})

	return r
}
