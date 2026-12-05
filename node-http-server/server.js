const http = require("node:http");

function sendJson(response, status, body) {
  response.writeHead(status, { "content-type": "application/json" });
  response.end(JSON.stringify(body));
}

function sendError(response, status, code, message) {
  sendJson(response, status, { error: { code, message } });
}

async function readJson(request) {
  let body = "";
  let size = 0;
  request.setEncoding("utf8");

  for await (const chunk of request) {
    size += Buffer.byteLength(chunk);

    if (size > 1_000_000) {
      const error = new Error("Request body is too large");
      error.code = "PAYLOAD_TOO_LARGE";
      throw error;
    }

    body += chunk;
  }

  const record = JSON.parse(body);
  if (!record || typeof record !== "object" || Array.isArray(record)) {
    const error = new Error("Payload must be a JSON object");
    error.code = "INVALID_PAYLOAD";
    throw error;
  }
  return record;
}

function createServer(database) {
  return http.createServer(async (request, response) => {
    if (request.method === "GET" && request.url === "/health") {
      return sendJson(response, 200, { status: "ok" });
    }

    if (request.method === "POST" && request.url === "/records") {
      let record;
      try {
        record = await readJson(request);
      } catch (error) {
        if (error.code === "PAYLOAD_TOO_LARGE") {
          return sendError(response, 413, error.code, error.message);
        }
        if (error.code === "INVALID_PAYLOAD") {
          return sendError(response, 400, error.code, error.message);
        }
        return sendError(response, 400, "INVALID_JSON", "Request body must be a valid JSON object");
      }

      try {
        const result = await database.query("INSERT INTO records (data) VALUES ($1) RETURNING id, data, created_at", [
          record,
        ]);
        return sendJson(response, 201, result.rows[0]);
      } catch (error) {
        console.error("Database operation failed:", error.message);
        return sendError(response, 503, "DATABASE_ERROR", "Database operation failed");
      }
    }

    return sendError(response, 404, "NOT_FOUND", "Route not found");
  });
}

async function main() {
  process.loadEnvFile();

  const { createPool, initializeDatabase } = require("./database");
  const database = createPool();
  const port = Number(process.env.PORT) || 3000;

  await initializeDatabase(database);

  createServer(database).listen(port, () => {
    console.log(`Listening on port ${port}`);
  });
}

if (require.main === module) {
  main().catch((error) => {
    console.error("Startup failed:", error.message);
    process.exit(1);
  });
}

module.exports = { createServer };
