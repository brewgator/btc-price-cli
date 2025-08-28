# Bitcoin Price Fetcher

## Setup

1. Clone the repository
2. Run setup to create environment file:

   ```bash
   make setup
   ```

3. Edit `.env` file and add your CoinGecko API key:

   ```bash
   COINGECKO_API_KEY=your-actual-api-key-here
   ```

## Usage

```bash
# Build and run
make build
./bin/bitcoin-price

# Or run directly
make run

# Different currency
make run-eur
# or
./bin/bitcoin-price -currency=gbp
```

## Environment Variables

- `COINGECKO_API_KEY`: Your CoinGecko API key (required)

## Development

The `.env` file is ignored by git. Use `.env.example` as a template.
