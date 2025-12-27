# Monolog (v3.1)

Monolog is a minimalist, E Ink-optimized journaling application designed to enforce the "Three-Line Diary" habit. It leverages Google's Gemini AI to remove friction from journaling through voice dictation and provides supportive, automated feedback.

## Features

*   **Voice Magic Fill**: Speak your day, and the AI instantly categorizes your speech into "Bad Thing", "Good Thing", and "Tomorrow's Goal".
*   **AI Partner Feedback**: After submission, an asynchronous background worker analyzes your entry and appends a warm, insightful comment to validate your feelings.
*   **Self-Healing Architecture**: Uses a robust Database State Machine pattern to ensure no AI feedback is lost, even if the server restarts while processing.
*   **E Ink Optimized UI**: High contrast, serif typography, and no animations for perfect readability on E Ink devices.

## Tech Stack

*   **Language**: Go 1.24+
*   **Web Framework**: Standard `net/http` with `htmx` for interactivity.
*   **Templating**: [templ](https://templ.guide/) for type-safe HTML generation.
*   **Database**: SQLite (via GORM and `glebarez/sqlite` pure Go driver).
*   **AI Model**: Google Gemini 1.5 Flash (via `gemini-3-flash-preview`).
*   **Deployment**: Docker / Dokku (CGO disabled).

## Local Development

### Prerequisites

*   Go 1.24 or higher
*   [templ](https://templ.guide/quick-start/installation) CLI tool
*   A Google Gemini API Key

### Setup

1.  **Clone the repository**:
    ```bash
    git clone https://github.com/yourusername/monolog.git
    cd monolog
    ```

2.  **Environment Variables**:
    Copy the example file and add your API key.
    ```bash
    cp .env.example .env
    # Edit .env and set GEMINI_API_KEY
    ```

3.  **Install Dependencies**:
    ```bash
    go mod download
    ```

4.  **Generate Templates**:
    ```bash
    templ generate
    ```

5.  **Run the Server**:
    ```bash
    go run ./cmd/server/main.go
    ```
    Visit `http://localhost:8080` in your browser.

## Deployment (Dokku)

This application is configured for easy deployment on [Dokku](https://dokku.com/).

1.  **Create the App**:
    ```bash
    dokku apps:create monolog
    ```

2.  **Set Environment Variables**:
    ```bash
    dokku config:set monolog GEMINI_API_KEY=your_api_key_here
    ```

3.  **Setup Persistent Storage**:
    **Critical:** Monolog uses a local SQLite database (`monolog.db`). You must mount a volume to persist data across deployments.

    ```bash
    # Create storage directory on the Dokku host
    mkdir -p /var/lib/dokku/data/storage/monolog
    
    # Set permissions (user 100 or root depending on Dockerfile, here we use generic permissions)
    chown -R 1000:1000 /var/lib/dokku/data/storage/monolog

    # Mount the volume to the /app directory in the container
    dokku storage:mount monolog /var/lib/dokku/data/storage/monolog:/app
    ```

4.  **Deploy**:
    ```bash
    git push dokku main
    ```

## Architecture

Monolog uses a **DB State Pattern** for async processing:
1.  User submits entry -> Saved to DB with `status='pending'`.
2.  Go routine is fired to process AI feedback.
3.  If successful, `status='completed'`.
4.  If the server crashes, on the next startup, the `RecoverPendingTasks` function finds all `'pending'` entries and restarts their jobs.

## License

MIT
