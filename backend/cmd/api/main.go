package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/soinvest/soinvest/backend/internal/adapters/auth"
	"github.com/soinvest/soinvest/backend/internal/adapters/dadata"
	httpapi "github.com/soinvest/soinvest/backend/internal/adapters/http"
	"github.com/soinvest/soinvest/backend/internal/adapters/localfs"
	"github.com/soinvest/soinvest/backend/internal/adapters/postgres"
	"github.com/soinvest/soinvest/backend/internal/platform/config"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_create_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_create_required_document_type"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_create_user"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_delete_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_delete_required_document_type"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_delete_user"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_update_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_update_required_document_type"
	"github.com/soinvest/soinvest/backend/internal/usecase/admin_update_user"
	"github.com/soinvest/soinvest/backend/internal/usecase/approve_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/approve_member"
	"github.com/soinvest/soinvest/backend/internal/usecase/auditrec"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_contribution"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_payout"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_payout_receipt"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_refund"
	"github.com/soinvest/soinvest/backend/internal/usecase/confirm_remainder"
	"github.com/soinvest/soinvest/backend/internal/usecase/create_bank_account"
	"github.com/soinvest/soinvest/backend/internal/usecase/create_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/delete_bank_account"
	"github.com/soinvest/soinvest/backend/internal/usecase/delete_coinvest_document"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_coinvest_document_file"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_profile"
	"github.com/soinvest/soinvest/backend/internal/usecase/get_timeline"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_all_coinvests"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_all_users"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_audit_logs"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_bank_accounts"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_club_lots"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_club_payouts"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_club_queue"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_coinvest_documents"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_contributions"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_investor"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_mine"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_my_contributions"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_my_payouts"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_payouts"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_pending_members"
	"github.com/soinvest/soinvest/backend/internal/usecase/list_required_document_types"
	"github.com/soinvest/soinvest/backend/internal/usecase/login"
	"github.com/soinvest/soinvest/backend/internal/usecase/mark_auction_lost"
	"github.com/soinvest/soinvest/backend/internal/usecase/mark_auction_won"
	"github.com/soinvest/soinvest/backend/internal/usecase/mark_prepared"
	"github.com/soinvest/soinvest/backend/internal/usecase/mark_refund_sent"
	"github.com/soinvest/soinvest/backend/internal/usecase/mark_sold"
	"github.com/soinvest/soinvest/backend/internal/usecase/register"
	"github.com/soinvest/soinvest/backend/internal/usecase/reject_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/reject_contribution"
	"github.com/soinvest/soinvest/backend/internal/usecase/reject_member"
	"github.com/soinvest/soinvest/backend/internal/usecase/request_contribution"
	"github.com/soinvest/soinvest/backend/internal/usecase/submit_for_review"
	"github.com/soinvest/soinvest/backend/internal/usecase/suggest_banks"
	"github.com/soinvest/soinvest/backend/internal/usecase/switch_role"
	"github.com/soinvest/soinvest/backend/internal/usecase/update_bank_account"
	"github.com/soinvest/soinvest/backend/internal/usecase/update_coinvest"
	"github.com/soinvest/soinvest/backend/internal/usecase/upload_coinvest_document"
	"github.com/soinvest/soinvest/backend/internal/usecase/withdraw_coinvest"
	"github.com/soinvest/soinvest/backend/pkg/slogx"
)

func main() {
	log := slogx.New()

	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid configuration", "err", err)
		os.Exit(1)
	}
	dsn, addr, jwtSecret := cfg.DatabaseURL, cfg.HTTPAddr, cfg.JWTSecret
	migrations, dadataKey, uploadDir := cfg.MigrationsPath, cfg.DadataAPIKey, cfg.UploadDir

	if err := postgres.RunMigrations(dsn, migrations); err != nil {
		log.Error("migrations failed", "err", err)
		os.Exit(1)
	}

	db, err := postgres.Open(dsn)
	if err != nil {
		log.Error("db open failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	fileStorage, err := localfs.New(uploadDir)
	if err != nil {
		log.Error("upload storage failed", "err", err)
		os.Exit(1)
	}

	hasher := auth.NewBcryptHasher()
	tokens := auth.NewJWTService(jwtSecret, 72*time.Hour)
	clock := auth.NewClock()
	tx := postgres.NewTxManager(db)

	users := postgres.NewUserRepo(db)
	coinvests := postgres.NewCoinvestRepo(db)
	contributions := postgres.NewContributionRepo(db)
	payouts := postgres.NewPayoutRepo(db)
	bankAccounts := postgres.NewBankAccountRepo(db)
	audits := postgres.NewAuditRepo(db)
	requiredDocTypes := postgres.NewRequiredDocTypeRepo(db)
	coinvestDocs := postgres.NewCoinvestDocumentRepo(db)
	bankSuggest := dadata.New(dadataKey)
	recorder := auditrec.New(audits, clock, log)

	ctx := context.Background()
	if cfg.SeedDemoUsers {
		log.Warn("demo users enabled: use only with an isolated development database")
		if err := postgres.SeedUsers(ctx, db, hasher, log); err != nil {
			log.Error("seed failed", "err", err)
			os.Exit(1)
		}
	}

	h := &httpapi.Handlers{
		Log:                  log,
		Register:             register.New(users, hasher, clock, recorder),
		Login:                login.New(users, hasher, tokens, recorder),
		SwitchRole:           switch_role.New(users, tokens),
		GetProfile:           get_profile.New(users),
		ListPendingMembers:   list_pending_members.New(users),
		ApproveMember:        approve_member.New(users, clock, recorder),
		RejectMember:         reject_member.New(users, clock, recorder),
		CreateCoinvest:       create_coinvest.New(coinvests, bankAccounts, tx, clock),
		UpdateCoinvest:       update_coinvest.New(coinvests, bankAccounts, tx, clock),
		SubmitForReview:      submit_for_review.New(coinvests, requiredDocTypes, coinvestDocs, tx, clock, recorder),
		ApproveCoinvest:      approve_coinvest.New(coinvests, tx, clock, recorder),
		RejectCoinvest:       reject_coinvest.New(coinvests, tx, clock, recorder),
		WithdrawCoinvest:     withdraw_coinvest.New(coinvests, tx, clock, recorder),
		RequestContribution:  request_contribution.New(coinvests, contributions, tx, clock, recorder),
		ConfirmContribution:  confirm_contribution.New(coinvests, contributions, tx, clock, recorder),
		ConfirmRemainder:     confirm_remainder.New(coinvests, contributions, tx, clock, recorder),
		RejectContribution:   reject_contribution.New(coinvests, contributions, tx, clock, recorder),
		MarkAuctionWon:       mark_auction_won.New(coinvests, tx, clock, recorder),
		MarkAuctionLost:      mark_auction_lost.New(coinvests, contributions, tx, clock, recorder),
		MarkPrepared:         mark_prepared.New(coinvests, tx, clock, recorder),
		MarkSold:             mark_sold.New(coinvests, contributions, payouts, users, tx, clock, recorder),
		ConfirmPayout:        confirm_payout.New(coinvests, payouts, clock, recorder),
		ConfirmPayoutReceipt: confirm_payout_receipt.New(coinvests, payouts, clock, recorder),
		ConfirmRefund:        confirm_refund.New(contributions, clock, recorder),
		MarkRefundSent:       mark_refund_sent.New(coinvests, contributions, clock, recorder),
		ListMine:             list_mine.New(coinvests, contributions),
		ListInvestor:         list_investor.New(coinvests),
		ListClubQueue:        list_club_queue.New(coinvests),
		ListClubLots:         list_club_lots.New(coinvests),
		GetCoinvest:          get_coinvest.New(coinvests, contributions),
		GetTimeline:          get_timeline.New(coinvests, contributions),
		ListContributions:    list_contributions.New(coinvests, contributions),
		ListPayouts:          list_payouts.New(coinvests, contributions, payouts),
		ListMyPayouts:        list_my_payouts.New(payouts),
		ListClubPayouts:      list_club_payouts.New(payouts),
		ListMyContributions:  list_my_contributions.New(contributions),
		ListAllUsers:         list_all_users.New(users),
		AdminCreateUser:      admin_create_user.New(users, hasher, clock, recorder),
		AdminUpdateUser:      admin_update_user.New(users, hasher, recorder),
		AdminDeleteUser:      admin_delete_user.New(users, recorder),
		ListAllCoinvests:     list_all_coinvests.New(coinvests),
		AdminCreateCoinvest:  admin_create_coinvest.New(coinvests, bankAccounts, users, tx, clock),
		AdminUpdateCoinvest:  admin_update_coinvest.New(coinvests, bankAccounts, users, tx, clock),
		AdminDeleteCoinvest:  admin_delete_coinvest.New(coinvests, recorder),
		ListAuditLogs:        list_audit_logs.New(audits),
		ListBankAccounts:     list_bank_accounts.New(bankAccounts),
		CreateBankAccount:    create_bank_account.New(bankAccounts, clock),
		UpdateBankAccount:    update_bank_account.New(bankAccounts, clock),
		DeleteBankAccount:    delete_bank_account.New(bankAccounts),
		SuggestBanks:         suggest_banks.New(bankSuggest),

		ListRequiredDocumentTypes:       list_required_document_types.New(requiredDocTypes),
		AdminCreateRequiredDocumentType: admin_create_required_document_type.New(requiredDocTypes, clock),
		AdminUpdateRequiredDocumentType: admin_update_required_document_type.New(requiredDocTypes, clock),
		AdminDeleteRequiredDocumentType: admin_delete_required_document_type.New(requiredDocTypes, coinvestDocs, tx),
		ListCoinvestDocuments:           list_coinvest_documents.New(coinvests, requiredDocTypes, coinvestDocs),
		UploadCoinvestDocument:          upload_coinvest_document.New(coinvests, requiredDocTypes, coinvestDocs, fileStorage, clock),
		DeleteCoinvestDocument:          delete_coinvest_document.New(coinvests, coinvestDocs, fileStorage),
		GetCoinvestDocumentFile:         get_coinvest_document_file.New(coinvests, coinvestDocs, fileStorage),
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewRouter(h, tokens),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("api listening", "addr", addr, "upload_dir", uploadDir)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
