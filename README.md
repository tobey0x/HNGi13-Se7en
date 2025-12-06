# Se7en - Backend Service

A Go-based backend service implementing Google Sign-In authentication and Paystack payment integration. This project demonstrates secure API endpoint development, OAuth 2.0 flow, and payment processing with webhook handling.

## Features

- **Google Sign-In**: Server-side OAuth 2.0 flow to authenticate users and store their details.
- **Paystack Integration**:
  - Initiate payments and generate authorization URLs.
  - Verify transaction status.
  - Webhook handling for real-time payment status updates.
- **Database**: SQLite integration for persisting user and transaction data.

## Prerequisites

- Go 1.21+
- Git

## Setup & Installation

1.  **Clone the repository**
    ```bash
    git clone git@github.com:tobey0x/HNGi13-Se7en.git
    cd se7en
    ```

2.  **Install Dependencies**
    ```bash
    go mod download
    ```

3.  **Environment Configuration**
    Create a `.env` file in the root directory with the following variables:
    ```env
    PORT=8080
    DB_PATH=se7en.db
    
    # Google OAuth Credentials
    GOOGLE_CLIENT_ID=your_google_client_id
    GOOGLE_CLIENT_SECRET=your_google_client_secret
    GOOGLE_REDIRECT_URL=http://localhost:8080/auth/google/callback

    # Paystack Credentials
    PAYSTACK_SECRET_KEY=your_paystack_secret_key
    ```

## Running the Application

```bash
go run main.go
```
The server will start on port `8080`.

## API Documentation

### Authentication

#### 1. Initiate Google Login
*   **Endpoint**: `GET /auth/google`
*   **Description**: Redirects the user to Google's OAuth consent page.
*   **Query Params**: `?json=true` (optional) to get the URL in JSON format instead of a redirect.

#### 2. Google Callback
*   **Endpoint**: `GET /auth/google/callback`
*   **Description**: Handles the code exchange, fetches user profile, and creates/updates the user in the database.

### Payments

#### 1. Initiate Payment
*   **Endpoint**: `POST /payments/paystack/initiate`
*   **Body**:
    ```json
    {
      "email": "user@example.com",
      "amount": 5000
    }
    ```
    *(Note: Amount is in Kobo)*
*   **Response**: Returns an authorization URL and reference.

#### 2. Check Payment Status
*   **Endpoint**: `GET /payments/{reference}/status`
*   **Query Params**: `?refresh=true` (optional) to force a check against Paystack API.
*   **Response**: Returns the current status of the transaction.

#### 3. Webhook
*   **Endpoint**: `POST /payments/paystack/webhook`
*   **Description**: Receives events from Paystack (e.g., `charge.success`) to update transaction status automatically. Use your `PAYSTACK_SECRET_KEY` to verify signatures.
