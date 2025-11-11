# Trading Service

Go + PostgreSQL service for player-to-player trading and marketplace in the RABBIT game.

## Features

- **Direct Trading**: Player-to-player trade offers
- **Marketplace**: Public item listings
- **Trade History**: Track all completed trades
- **Event Integration**: NATS events for trade notifications

## Technology

- **Go** - HTTP server and business logic
- **PostgreSQL** - Persistent trade records
- **NATS** - Event streaming

## API Endpoints

- `GET /api/v1/trades?player_id=<id>` - List player's trades
- `POST /api/v1/trades/create` - Create new trade
- `GET /api/v1/trades/:trade_id` - Get trade details
- `POST /api/v1/trades/:trade_id/accept` - Accept trade
- `POST /api/v1/trades/:trade_id/cancel` - Cancel trade
- `GET /api/v1/marketplace` - Get marketplace listings
- `POST /api/v1/marketplace/list` - List item for sale

## Setup

```bash
psql -U postgres -f schema.sql
go run cmd/server/main.go
```

## Environment Variables

- `PORT=8008`
- `DATABASE_URL=postgres://postgres:postgres@localhost:5432/rabbit_trading`
- `NATS_URL=nats://localhost:4222`

## License

Proprietary - RABBIT Game
