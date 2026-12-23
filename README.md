<p align="center">
  <img src="static/logo.png" alt="Zion English" width="120">
</p>

# Zion English Admin

Admin portal for Zion English teachers and administrators. Manage students, classes, schedules, and payroll in one place.

## Setup

**Requirements:** Go 1.26+, [ffmpeg](https://ffmpeg.org/) (intro video duration checks and upload compression), [Tesseract OCR](https://github.com/tesseract-ocr/tesseract) (Reports payroll wizard parent payment image scan; on Ubuntu: `tesseract-ocr` and `tesseract-ocr-kor` for Korean legal names), [Node.js](https://nodejs.org/) 20+ (Learning Library book covers via [knigopis-pereplet](https://github.com/gurov/pereplet))

1. Clone the repository and enter the project directory.
2. Copy the environment file and fill in the required values:

   ```bash
   cp .env.sample .env
   ```

   Set `SECRET`, `SUPERUSER_USERNAME`, and `SUPERUSER_PASSWORD` in `.env`.

3. Install optional host tools (ffmpeg, Tesseract, Node/npm for pereplet covers):

   ```bash
   chmod +x run.sh
   ./run.sh deps
   ```

   `./run.sh deps` installs ffmpeg and Tesseract on supported OSes and runs `npm ci` in `tools/pereplet-cover/` (not committed; uses `package-lock.json`).

4. Start the dev server:

   ```bash
   ./run.sh serve
   ```

   This generates SQL and templ code, runs database migrations, and starts the app.

5. Open [http://localhost:8080/zion-english-admin](http://localhost:8080/zion-english-admin).

### Learning Library covers (production / remote server)

Cover SVGs are generated on the server with a small Node script (`tools/pereplet-cover/generate.mjs`). Font files ship in `static/pereplet/`; no npm step is needed for those.

After each deploy or `git pull` on the host that runs the admin app:

```bash
cd /path/to/zion-english/tools/pereplet-cover
npm ci
```

`node` must be on `PATH` for the same user or service that starts the web server (systemd, `scripts/linode-start.sh`, etc.). Quick check from the repo root:

```bash
node tools/pereplet-cover/generate.mjs "Test title" "Test author" | head -c 80
```

If Node or `node_modules` is missing, materials can still be saved but cards show the placeholder until covers generate successfully.

### Cloudflare R2 (optional)

Set `R2_ACCOUNT_ID`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, and `R2_SECRET_ACCESS_KEY` in `.env` to store uploads in R2 instead of local `data/` and `tmp/`. Use a separate bucket per environment.

To upload existing local files to R2:

```bash
go run . storage migrate
```

Teacher documents are stored under type subfolders (`teacher-documents/document/`, `teacher-documents/resume/`). To move legacy flat files into those folders:

```bash
go run . storage reorganize-teacher-documents
```

## Features

- **Student management:** Register students, assign teachers, and track status and contact details
- **Scheduling & classes:** View schedules, record class outcomes, and track weekly totals
- **Sheet processing:** Import class data from Google Drive spreadsheets and export payroll-ready files
- **Role-based access:** Teachers manage their students and classes; superusers manage the full organization
- **Announcements:** Broadcast info, warning, and critical banners to all or selected teachers
- **Guides:** Step-by-step help for everyday admin tasks
- **Audit logs:** System and processing logs for accountability

## LLM use

Disclaimers:

- This repo started without any use of LLM because it was so simple and basic for that time.
- I now use LLM extensively to further improve the system, but with utmost care for code review. LLM use started in [9e438bc](https://github.com/flamendless/zion-english-admin/commit/9e438bcb49bfaa29ddfc41c18589aae1b4f74bdb) (2026-06-17, "UI and auth fixes"), when Cursor rules and agent skills were first added to the repository.

## License

MIT. See [LICENSE](LICENSE).
