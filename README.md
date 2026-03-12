# Universal Unit Converter

A comprehensive unit conversion application with a Go backend and a Streamlit frontend.

## Prerequisites

- [Go](https://go.dev/dl/) (version 1.25.5 or later)
- [Python 3.x](https://www.python.org/downloads/)
- [Streamlit](https://docs.streamlit.io/library/get-started/installation)

## Running the Application

To run the full application, you need to start both the backend server and the frontend application.

### 1. Start the Backend Server

Open a terminal and navigate to the project root:

```bash
go run backend/cmd/server/main.go
```

The server will start running on `http://localhost:8080`.

### 2. Start the Frontend Application

Open a **separate** terminal window and navigate to the `frontend` directory:

```bash
cd frontend
pip install -r requirements.txt
streamlit run streamlit_app.py
```

The Streamlit app will open in your default browser at `http://localhost:8501`.

## Running Tests

To run the backend unit tests and see coverage:

```bash
go test -v -cover ./backend/...
```
