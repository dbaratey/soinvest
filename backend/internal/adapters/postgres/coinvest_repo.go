package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
)

type CoinvestRepo struct {
	db *sql.DB
}

func NewCoinvestRepo(db *sql.DB) *CoinvestRepo {
	return &CoinvestRepo{db: db}
}

const coinvestCols = `
	id, organizer_id, lot_number, lot_type, location, object_name, auction_url, analysis_note,
	purchase_price, expected_sale_price, preparation_cost, min_contribution, expected_sale_at, funding_ends_at, auction_at,
	expected_days, tax_mode, tax_rate_bps, investor_share_bps, organizer_share_bps,
	status, funding_target, funded_confirmed, pledged_confirmed,
	actual_purchase_price, actual_sale_price, actual_preparation_cost,
	purchased_at, prepared_at, sold_at, created_at, updated_at,
	payee_name, payee_inn, payee_kpp, bank_name, bank_bic, bank_account, bank_corr_account,
	payment_account_id, rejection_note, club_fee, deposit_share_bps`

func (r *CoinvestRepo) Create(ctx context.Context, c *coinvest.CoinvestResale) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		INSERT INTO coinvest_resales (
			id, organizer_id, lot_number, lot_type, location, object_name, auction_url, analysis_note,
			purchase_price, expected_sale_price, preparation_cost, min_contribution, expected_sale_at, funding_ends_at, auction_at,
			expected_days, tax_mode, tax_rate_bps, investor_share_bps, organizer_share_bps,
			status, funding_target, funded_confirmed, pledged_confirmed,
			actual_purchase_price, actual_sale_price, actual_preparation_cost,
			purchased_at, prepared_at, sold_at, created_at, updated_at,
			payee_name, payee_inn, payee_kpp, bank_name, bank_bic, bank_account, bank_corr_account,
			payment_account_id, rejection_note, club_fee, deposit_share_bps
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,
			$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41,$42,$43
		)`,
		c.ID, c.OrganizerID, c.LotNumber, c.LotType, c.Location, c.ObjectName, c.AuctionURL, c.AnalysisNote,
		c.PurchasePrice, c.ExpectedSalePrice, c.PreparationCost, c.MinContribution, c.ExpectedSaleAt, c.FundingEndsAt, c.AuctionAt,
		c.ExpectedDays, c.TaxMode, c.TaxMode.RateBps(), c.InvestorShareBps, c.OrganizerShareBps,
		c.Status, c.FundingTarget, c.FundedConfirmed, c.PledgedConfirmed,
		c.ActualPurchasePrice, c.ActualSalePrice, c.ActualPreparationCost,
		c.PurchasedAt, c.PreparedAt, c.SoldAt, c.CreatedAt, c.UpdatedAt,
		c.PayeeName, c.PayeeINN, c.PayeeKPP, c.BankName, c.BankBIC, c.BankAccount, c.BankCorrAccount,
		c.PaymentAccountID, c.RejectionNote, c.ClubFee, c.DepositShareBps,
	)
	return err
}

func (r *CoinvestRepo) Update(ctx context.Context, c *coinvest.CoinvestResale) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		UPDATE coinvest_resales SET
			organizer_id=$2, lot_type=$3,
			location=$4, object_name=$5, auction_url=$6, analysis_note=$7,
			purchase_price=$8, expected_sale_price=$9, preparation_cost=$10, min_contribution=$11,
			expected_sale_at=$12, funding_ends_at=$13, auction_at=$14, expected_days=$15,
			tax_mode=$16, tax_rate_bps=$17, investor_share_bps=$18, organizer_share_bps=$19,
			status=$20, funding_target=$21, funded_confirmed=$22, pledged_confirmed=$23,
			actual_purchase_price=$24, actual_sale_price=$25, actual_preparation_cost=$26,
			purchased_at=$27, prepared_at=$28, sold_at=$29, updated_at=$30,
			payee_name=$31, payee_inn=$32, payee_kpp=$33, bank_name=$34, bank_bic=$35,
			bank_account=$36, bank_corr_account=$37, payment_account_id=$38, rejection_note=$39, club_fee=$40, deposit_share_bps=$41
		WHERE id=$1`,
		c.ID, c.OrganizerID, c.LotType, c.Location, c.ObjectName, c.AuctionURL, c.AnalysisNote,
		c.PurchasePrice, c.ExpectedSalePrice, c.PreparationCost, c.MinContribution,
		c.ExpectedSaleAt, c.FundingEndsAt, c.AuctionAt, c.ExpectedDays,
		c.TaxMode, c.TaxMode.RateBps(), c.InvestorShareBps, c.OrganizerShareBps,
		c.Status, c.FundingTarget, c.FundedConfirmed, c.PledgedConfirmed,
		c.ActualPurchasePrice, c.ActualSalePrice, c.ActualPreparationCost,
		c.PurchasedAt, c.PreparedAt, c.SoldAt, c.UpdatedAt,
		c.PayeeName, c.PayeeINN, c.PayeeKPP, c.BankName, c.BankBIC, c.BankAccount, c.BankCorrAccount,
		c.PaymentAccountID, c.RejectionNote, c.ClubFee, c.DepositShareBps,
	)
	return err
}

func (r *CoinvestRepo) FindByID(ctx context.Context, id uuid.UUID) (*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	row := q.QueryRowContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales WHERE id=$1`, id)
	return scanCoinvest(row)
}

func (r *CoinvestRepo) FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*coinvest.CoinvestResale, error) {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	if !ok {
		return nil, errors.New("lot lock requires a transaction")
	}
	return scanCoinvest(tx.QueryRowContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales WHERE id=$1 FOR UPDATE`, id))
}

func (r *CoinvestRepo) Delete(ctx context.Context, id uuid.UUID) error {
	q := Querier(ctx, r.db)
	res, err := q.ExecContext(ctx, `DELETE FROM coinvest_resales WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CoinvestRepo) ListAll(ctx context.Context) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) ListByOrganizer(ctx context.Context, organizerID uuid.UUID, archived bool) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	var rows *sql.Rows
	var err error
	if archived {
		rows, err = q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
			WHERE organizer_id=$1 AND status IN ('object_sold','auction_lost','withdrawn')
			ORDER BY updated_at DESC`, organizerID)
	} else {
		rows, err = q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
			WHERE organizer_id=$1 AND status NOT IN ('object_sold','auction_lost','withdrawn')
			ORDER BY updated_at DESC`, organizerID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) ListVisibleToInvestors(ctx context.Context) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
		WHERE (status = 'funding' AND funding_ends_at >= (CURRENT_TIMESTAMP AT TIME ZONE 'UTC')::date)
		   OR status = 'remaining_funding'
		ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) ListByStatus(ctx context.Context, status coinvest.Status) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales WHERE status=$1 ORDER BY created_at ASC`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) ListForClub(ctx context.Context, archived bool) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	var rows *sql.Rows
	var err error
	if archived {
		rows, err = q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
			WHERE status IN ('object_sold','auction_lost','withdrawn')
			ORDER BY updated_at DESC`)
	} else {
		rows, err = q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
			WHERE status IN ('funding','deposit_collected','remaining_funding','money_collected','object_purchased','object_prepared')
			ORDER BY
				CASE status
					WHEN 'funding' THEN 1
					WHEN 'deposit_collected' THEN 2
					WHEN 'remaining_funding' THEN 3
					WHEN 'money_collected' THEN 4
					WHEN 'object_purchased' THEN 5
					WHEN 'object_prepared' THEN 6
					ELSE 7
				END,
				expected_sale_at ASC,
				updated_at DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) ListSoldByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
		WHERE organizer_id=$1 AND status='object_sold' ORDER BY sold_at DESC`, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) ListWithActualsByOrganizer(ctx context.Context, organizerID uuid.UUID) ([]*coinvest.CoinvestResale, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `SELECT `+coinvestCols+` FROM coinvest_resales
		WHERE organizer_id=$1 AND (
			actual_purchase_price IS NOT NULL
			OR actual_preparation_cost IS NOT NULL
			OR actual_sale_price IS NOT NULL
		)
		ORDER BY updated_at DESC`, organizerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCoinvestRows(rows)
}

func (r *CoinvestRepo) AddStatusHistory(ctx context.Context, entry *coinvest.StatusHistoryEntry) error {
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		INSERT INTO coinvest_status_history (id, coinvest_id, status, note, created_at)
		VALUES ($1,$2,$3,$4,$5)`,
		entry.ID, entry.CoinvestID, entry.Status, entry.Note, entry.CreatedAt,
	)
	return err
}

func (r *CoinvestRepo) ListStatusHistory(ctx context.Context, coinvestID uuid.UUID) ([]*coinvest.StatusHistoryEntry, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT id, coinvest_id, status, note, created_at
		FROM coinvest_status_history WHERE coinvest_id=$1 ORDER BY created_at ASC`, coinvestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*coinvest.StatusHistoryEntry
	for rows.Next() {
		var e coinvest.StatusHistoryEntry
		if err := rows.Scan(&e.ID, &e.CoinvestID, &e.Status, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

func scanCoinvest(row *sql.Row) (*coinvest.CoinvestResale, error) {
	c, err := scanCoinvestVals(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return c, err
}

func scanCoinvestRows(rows *sql.Rows) ([]*coinvest.CoinvestResale, error) {
	var out []*coinvest.CoinvestResale
	for rows.Next() {
		c, err := scanCoinvestVals(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type scannerFunc func(dest ...any) error

func scanCoinvestVals(scan scannerFunc) (*coinvest.CoinvestResale, error) {
	var c coinvest.CoinvestResale
	var actualPurchase, actualSale, actualPrep sql.NullInt64
	var purchasedAt, preparedAt, soldAt sql.NullTime
	var expectedSaleAt, fundingEndsAt, auctionAt time.Time
	var taxMode string
	var taxRateBps int
	var paymentAccountID uuid.NullUUID
	err := scan(
		&c.ID, &c.OrganizerID, &c.LotNumber, &c.LotType, &c.Location, &c.ObjectName, &c.AuctionURL, &c.AnalysisNote,
		&c.PurchasePrice, &c.ExpectedSalePrice, &c.PreparationCost, &c.MinContribution, &expectedSaleAt, &fundingEndsAt, &auctionAt,
		&c.ExpectedDays, &taxMode, &taxRateBps, &c.InvestorShareBps, &c.OrganizerShareBps,
		&c.Status, &c.FundingTarget, &c.FundedConfirmed, &c.PledgedConfirmed,
		&actualPurchase, &actualSale, &actualPrep,
		&purchasedAt, &preparedAt, &soldAt, &c.CreatedAt, &c.UpdatedAt,
		&c.PayeeName, &c.PayeeINN, &c.PayeeKPP, &c.BankName, &c.BankBIC, &c.BankAccount, &c.BankCorrAccount,
		&paymentAccountID, &c.RejectionNote, &c.ClubFee, &c.DepositShareBps,
	)
	if err != nil {
		return nil, err
	}
	c.TaxMode = coinvest.TaxMode(taxMode)
	_ = taxRateBps
	c.ExpectedSaleAt = expectedSaleAt
	c.FundingEndsAt = fundingEndsAt
	c.AuctionAt = auctionAt
	if paymentAccountID.Valid {
		id := paymentAccountID.UUID
		c.PaymentAccountID = &id
	}
	if actualPurchase.Valid {
		v := actualPurchase.Int64
		c.ActualPurchasePrice = &v
	}
	if actualSale.Valid {
		v := actualSale.Int64
		c.ActualSalePrice = &v
	}
	if actualPrep.Valid {
		v := actualPrep.Int64
		c.ActualPreparationCost = &v
	}
	if purchasedAt.Valid {
		t := purchasedAt.Time
		c.PurchasedAt = &t
	}
	if preparedAt.Valid {
		t := preparedAt.Time
		c.PreparedAt = &t
	}
	if soldAt.Valid {
		t := soldAt.Time
		c.SoldAt = &t
	}
	return &c, nil
}
