package database

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

type Trade struct {
	TradeID     string    `json:"trade_id"`
	SellerID    string    `json:"seller_id"`
	BuyerID     string    `json:"buyer_id"`
	ItemID      string    `json:"item_id"`
	Quantity    int       `json:"quantity"`
	Price       int       `json:"price"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func (db *DB) ListTrades(ctx context.Context, playerID string) ([]Trade, error) {
	query := `SELECT trade_id, seller_id, buyer_id, item_id, quantity, price, status, created_at, completed_at
	          FROM trades WHERE seller_id = $1 OR buyer_id = $1 ORDER BY created_at DESC LIMIT 50`

	rows, err := db.pool.Query(ctx, query, playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []Trade
	for rows.Next() {
		var t Trade
		rows.Scan(&t.TradeID, &t.SellerID, &t.BuyerID, &t.ItemID, &t.Quantity, &t.Price, &t.Status, &t.CreatedAt, &t.CompletedAt)
		trades = append(trades, t)
	}
	return trades, nil
}

func (db *DB) CreateTrade(ctx context.Context, sellerID, buyerID, itemID string, quantity, price int) (*Trade, error) {
	tradeID := uuid.New().String()
	now := time.Now()

	query := `INSERT INTO trades (trade_id, seller_id, buyer_id, item_id, quantity, price, status, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING trade_id, seller_id, buyer_id, item_id, quantity, price, status, created_at`

	var t Trade
	err := db.pool.QueryRow(ctx, query, tradeID, sellerID, buyerID, itemID, quantity, price, "pending", now).Scan(
		&t.TradeID, &t.SellerID, &t.BuyerID, &t.ItemID, &t.Quantity, &t.Price, &t.Status, &t.CreatedAt,
	)
	return &t, err
}

func (db *DB) GetTrade(ctx context.Context, tradeID string) (*Trade, error) {
	query := `SELECT trade_id, seller_id, buyer_id, item_id, quantity, price, status, created_at, completed_at
	          FROM trades WHERE trade_id = $1`

	var t Trade
	err := db.pool.QueryRow(ctx, query, tradeID).Scan(
		&t.TradeID, &t.SellerID, &t.BuyerID, &t.ItemID, &t.Quantity, &t.Price, &t.Status, &t.CreatedAt, &t.CompletedAt,
	)
	return &t, err
}

func (db *DB) UpdateTradeStatus(ctx context.Context, tradeID, status string) error {
	query := `UPDATE trades SET status = $2, completed_at = $3 WHERE trade_id = $1`
	_, err := db.pool.Exec(ctx, query, tradeID, status, time.Now())
	return err
}
