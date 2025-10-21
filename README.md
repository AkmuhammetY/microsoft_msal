# MSAL Test Application

Simple test app to understand Microsoft Authentication (MSAL).

## Setup

1. Clone the repository
```bash
git clone 
cd msal_test
```


2. Copy `.env.example` to `.env` and fill in your Azure credentials
```bash
cp .env.example .env
```

3. Install dependencies
```bash
go mod tidy
```

4. Run the application
```bash
go run cmd/api/main.go
```

5. Visit `http://localhost:8080`

1. Go to [Azure Portal](https://portal.azure.com)
2. Create an App Registration
3. Copy Client ID, Client Secret, and Tenant ID
4. Add redirect URI: `http://localhost:8080/callback`
5. Set to Multitenant (Accounts in any organizational directory)

## Environment Variables

See `.env.example` for required environment variables.
